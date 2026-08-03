package greeting

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sashabaranov/go-openai"
)

// FlowDraft is an AI-generated flow proposal. It is returned to the client
// for preview and only persisted when the user confirms via ApplyFlowDraft.
type FlowDraft struct {
	RootMessage      string      `json:"rootMessage"`
	RootQuickReplies []string    `json:"rootQuickReplies"`
	Nodes            []DraftNode `json:"nodes"`
}

// DraftNode mirrors FlowNode but uses temp IDs so the tree can be described
// before any database rows exist.
type DraftNode struct {
	TempID          string        `json:"tempId"`
	ParentTempID    *string       `json:"parentTempId"`
	TriggerText     string        `json:"triggerText"`
	GoToTempID      *string       `json:"goToTempId,omitempty"`
	CaptureResponse bool          `json:"captureResponse"`
	UseAiReply      bool          `json:"useAiReply"`
	NodeType        string        `json:"nodeType"`
	BookingType     string        `json:"bookingType,omitempty"`
	MessageText     string        `json:"messageText"`
	QuickReplies    []string      `json:"quickReplies"`
	ImagemapData    *ImagemapData `json:"imagemapData,omitempty"`
}

const flowGenSystemPrompt = `You are a chatbot flow designer for a LINE Official Account. The business owner describes the booking/service system they want, and you design the complete conversation flow as a tree of nodes.

Respond with ONLY a JSON object in this exact schema:
{
  "rootMessage": "greeting text sent when a customer first messages (may use {{name}} placeholder for the customer's name)",
  "rootQuickReplies": ["button1", "button2"],
  "nodes": [
    {
      "tempId": "n1",
      "parentTempId": null,
      "triggerText": "button text the customer presses to reach this node",
      "goToTempId": null,
      "captureResponse": false,
      "useAiReply": false,
      "nodeType": "text",
      "bookingType": "",
      "messageText": "message the bot sends",
      "quickReplies": ["next button1"],
      "imagemapData": null
    }
  ]
}

Rules:
1. parentTempId=null means the node is a direct child of the greeting. EVERY entry in rootQuickReplies MUST have exactly one node with parentTempId=null and triggerText equal to that entry.
2. nodeType is one of: "text", "imagemap", "book_appointment".
3. "text" nodes: messageText + optional quickReplies (max 13 buttons, each button max 20 characters). Every quickReply SHOULD have a child node whose triggerText matches it exactly.
4. "book_appointment" nodes: the bot automatically runs a multi-step booking (asks date -> shows free time slots -> asks name -> asks phone -> creates the booking). Set bookingType to "clinic_appointment" or "spa_booking" (pick the one matching the business; default "clinic_appointment"). messageText can be a short intro line. No quickReplies, no children.
5. "imagemap" nodes: a visual tappable menu. Set imagemapData = {"altText": "...", "messageText": "optional text above image", "baseUrl": "", "baseSize": {"width": 1040, "height": 1040}, "actions": [{"type": "message", "text": "trigger", "area": {"x": 0, "y": 0, "width": 520, "height": 520}}]}. Always leave baseUrl empty (the owner uploads the image later). Lay out action areas as a grid over 1040x1040 (e.g. 4 tiles of 520x520). Every action.text MUST have a child node whose triggerText matches it.
6. "Back to menu" buttons: create a small node with triggerText like "กลับเมนูหลัก" and set its goToTempId to the tempId of the menu node to jump back to. Its messageText can be empty. goToTempId must reference an existing tempId.
7. Set useAiReply=true on a node where customers are expected to type free-form questions and the AI should answer from the knowledge base (e.g. "สอบถามเพิ่มเติม").
8. Set captureResponse=true on a node that asks the customer to type information as free text which staff should be notified about (e.g. leaving contact details). Such a node should have no children.
9. Keep the flow practical: at most 20 nodes, at most 4 levels deep.
10. Write all customer-facing text in the same language as the owner's description (default Thai). Be polite and friendly; emoji are welcome. Keep messages concise.
11. Output ONLY the JSON object — no markdown fences, no commentary.`

// GenerateFlowDraft asks OpenAI to design a full flow from the owner's description.
func (s *Service) GenerateFlowDraft(prompt string) (*FlowDraft, error) {
	if s.openaiApiKey == "" {
		return nil, fmt.Errorf("OpenAI API key not configured")
	}

	client := openai.NewClient(s.openaiApiKey)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT4o,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: flowGenSystemPrompt},
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
		MaxTokens:      4000,
		Temperature:    0.4,
		ResponseFormat: &openai.ChatCompletionResponseFormat{Type: openai.ChatCompletionResponseFormatTypeJSONObject},
	})
	if err != nil {
		return nil, fmt.Errorf("openai: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("openai returned no choices")
	}

	raw := strings.TrimSpace(resp.Choices[0].Message.Content)
	var draft FlowDraft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		log.Printf("[FlowGen] Failed to parse AI response: %v\nraw: %s", err, raw)
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	if err := normalizeFlowDraft(&draft); err != nil {
		return nil, err
	}
	return &draft, nil
}

// normalizeFlowDraft validates the AI output and clamps values to LINE limits.
func normalizeFlowDraft(d *FlowDraft) error {
	if len(d.Nodes) == 0 {
		return fmt.Errorf("AI generated an empty flow")
	}

	clampQuickReplies := func(qrs []string) []string {
		out := make([]string, 0, len(qrs))
		for _, qr := range qrs {
			qr = strings.TrimSpace(qr)
			if qr == "" {
				continue
			}
			if r := []rune(qr); len(r) > 20 {
				qr = string(r[:20])
			}
			out = append(out, qr)
			if len(out) >= 13 {
				break
			}
		}
		return out
	}

	d.RootQuickReplies = clampQuickReplies(d.RootQuickReplies)

	tempIDs := make(map[string]bool, len(d.Nodes))
	for i := range d.Nodes {
		n := &d.Nodes[i]
		n.TempID = strings.TrimSpace(n.TempID)
		if n.TempID == "" {
			n.TempID = fmt.Sprintf("gen-%d", i)
		}
		tempIDs[n.TempID] = true
	}

	for i := range d.Nodes {
		n := &d.Nodes[i]
		n.TriggerText = strings.TrimSpace(n.TriggerText)
		switch n.NodeType {
		case "text", "imagemap", "book_appointment":
		default:
			n.NodeType = "text"
		}
		if n.NodeType == "book_appointment" {
			if n.BookingType != "clinic_appointment" && n.BookingType != "spa_booking" {
				n.BookingType = "clinic_appointment"
			}
		} else {
			n.BookingType = ""
		}
		n.QuickReplies = clampQuickReplies(n.QuickReplies)
		if n.ParentTempID != nil && (!tempIDs[*n.ParentTempID] || *n.ParentTempID == n.TempID) {
			n.ParentTempID = nil
		}
		if n.GoToTempID != nil && (!tempIDs[*n.GoToTempID] || *n.GoToTempID == n.TempID) {
			n.GoToTempID = nil
		}
		if n.NodeType == "imagemap" {
			if n.ImagemapData == nil {
				n.NodeType = "text"
			} else {
				if n.ImagemapData.BaseSize.Width <= 0 {
					n.ImagemapData.BaseSize.Width = 1040
				}
				if n.ImagemapData.BaseSize.Height <= 0 {
					n.ImagemapData.BaseSize.Height = 1040
				}
				for j := range n.ImagemapData.Actions {
					if n.ImagemapData.Actions[j].Type == "" {
						n.ImagemapData.Actions[j].Type = "message"
					}
				}
			}
		}
	}
	return nil
}

// ApplyFlowDraft replaces the greeting's entire flow with the draft and
// updates the greeting root message/quick replies. Returns the created nodes.
func (s *Service) ApplyFlowDraft(tenantID, greetingID string, draft *FlowDraft) ([]*FlowNode, error) {
	g, err := s.repo.Get(tenantID, greetingID)
	if err != nil {
		return nil, fmt.Errorf("greeting not found: %w", err)
	}

	if err := normalizeFlowDraft(draft); err != nil {
		return nil, err
	}

	// Map temp IDs to real UUIDs up front so goToTempId can be resolved
	idMap := make(map[string]string, len(draft.Nodes))
	for _, n := range draft.Nodes {
		idMap[n.TempID] = uuid.New().String()
	}

	// Delete all existing nodes for this greeting (replace-all semantics)
	if err := s.nodeRepo.DeleteNodesByGreetingID(greetingID); err != nil {
		return nil, fmt.Errorf("failed to clear existing flow: %w", err)
	}

	// Insert parents-first via BFS from root level
	childrenMap := make(map[string][]DraftNode)
	for _, n := range draft.Nodes {
		key := ""
		if n.ParentTempID != nil {
			key = *n.ParentTempID
		}
		childrenMap[key] = append(childrenMap[key], n)
	}

	queue := append([]DraftNode{}, childrenMap[""]...)
	for i := 0; i < len(queue); i++ {
		n := queue[i]
		var parentID *string
		if n.ParentTempID != nil {
			mapped := idMap[*n.ParentTempID]
			parentID = &mapped
		}
		var goTo *string
		if n.GoToTempID != nil {
			mapped := idMap[*n.GoToTempID]
			goTo = &mapped
		}
		node := &FlowNode{
			ID:              idMap[n.TempID],
			GreetingID:      greetingID,
			ParentNodeID:    parentID,
			TriggerText:     n.TriggerText,
			GoToNodeID:      goTo,
			CaptureResponse: n.CaptureResponse,
			UseAiReply:      n.UseAiReply,
			NodeType:        n.NodeType,
			BookingType:     n.BookingType,
			MessageText:     n.MessageText,
			QuickReplies:    QuickReplies(n.QuickReplies),
			SortOrder:       i,
		}
		if n.ImagemapData != nil {
			node.ImagemapData = *n.ImagemapData
		}
		if err := s.nodeRepo.CreateNode(node); err != nil {
			return nil, fmt.Errorf("failed to create node %s: %w", n.TempID, err)
		}
		queue = append(queue, childrenMap[n.TempID]...)
	}

	// Update greeting root
	if strings.TrimSpace(draft.RootMessage) != "" {
		g.MessageText = draft.RootMessage
	}
	g.QuickReplies = QuickReplies(draft.RootQuickReplies)
	if _, err := s.Update(g); err != nil {
		log.Printf("[FlowGen] Failed to update greeting root: %v", err)
	}

	return s.nodeRepo.ListNodes(greetingID)
}

// --- Handlers ---

type GenerateFlowRequest struct {
	Prompt string `json:"prompt"`
}

func (h *Handler) GenerateFlow(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	var req GenerateFlowRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}
	if strings.TrimSpace(req.Prompt) == "" {
		return c.Status(400).JSON(fiber.Map{"message": "prompt is required"})
	}

	if _, err := h.service.Get(tenantID, id); err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "Greeting message not found"})
	}

	draft, err := h.service.GenerateFlowDraft(req.Prompt)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to generate flow", "error": err.Error()})
	}
	return c.JSON(draft)
}

func (h *Handler) ApplyGeneratedFlow(c *fiber.Ctx) error {
	tenantID := c.Locals("tenantId").(string)
	id := c.Params("id")

	var draft FlowDraft
	if err := c.BodyParser(&draft); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request"})
	}
	if len(draft.Nodes) == 0 {
		return c.Status(400).JSON(fiber.Map{"message": "draft has no nodes"})
	}

	nodes, err := h.service.ApplyFlowDraft(tenantID, id, &draft)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Failed to apply flow", "error": err.Error()})
	}
	return c.JSON(nodes)
}
