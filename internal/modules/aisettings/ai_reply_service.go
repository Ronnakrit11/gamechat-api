package aisettings

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/ronnakrit/chat-api/internal/modules/aiknowledge"
	"github.com/ronnakrit/chat-api/internal/modules/knowledge"
	"github.com/sashabaranov/go-openai"
)

type AIReplyService struct {
	client             *openai.Client
	repo               *Repository
	knowledgeService   *knowledge.Service
	aiKnowledgeService *aiknowledge.Service
}

func NewAIReplyService(apiKey string, repo *Repository, knowledgeService *knowledge.Service, aiKnowledgeService *aiknowledge.Service) *AIReplyService {
	return &AIReplyService{
		client:             openai.NewClient(apiKey),
		repo:               repo,
		knowledgeService:   knowledgeService,
		aiKnowledgeService: aiKnowledgeService,
	}
}

func (s *AIReplyService) GenerateReply(ctx context.Context, tenantID, channelType, channelID, customerMessage string) (string, error) {
	// 1. Get AI settings for this channel
	settings, err := s.repo.GetByChannel(tenantID, channelType, channelID)
	if err != nil {
		log.Printf("[AI Reply] No AI settings for tenant=%s channel=%s/%s: %v", tenantID, channelType, channelID, err)
		return "", nil
	}

	if !settings.Enabled {
		return "", nil
	}

	// 2. Get knowledge base items for this channel (channel-specific + global)
	knowledgeItems, err := s.knowledgeService.ListActiveForChannel(tenantID, channelType, channelID)
	if err != nil {
		log.Printf("[AI Reply] Failed to get knowledge items: %v", err)
		return "", err
	}

	// 3. Build knowledge context (if available)
	var knowledgeContext strings.Builder
	if len(knowledgeItems) == 0 {
		log.Printf("[AI Reply] No knowledge items for tenant=%s channel=%s/%s, using system prompt only", tenantID, channelType, channelID)
	} else {
		for i, item := range knowledgeItems {
			knowledgeContext.WriteString(fmt.Sprintf("%d. หัวข้อ: %s\n", i+1, item.Title))
			if len(item.Keywords) > 0 {
				knowledgeContext.WriteString(fmt.Sprintf("   คำสำคัญ: %s\n", strings.Join(item.Keywords, ", ")))
			}
			if item.AnswerText != "" {
				knowledgeContext.WriteString(fmt.Sprintf("   คำตอบ: %s\n", item.AnswerText))
			}
			knowledgeContext.WriteString("\n")
		}
	}

	// 4. Build system prompt
	systemPrompt := "คุณเป็นผู้ช่วยตอบคำถามลูกค้าอัตโนมัติ ตอบสุภาพ กระชับ เป็นมิตร\n\n"

	if settings.SystemPrompt != "" {
		systemPrompt += settings.SystemPrompt + "\n\n"
	}

	// 3.5 Get AI knowledge files content
	var fileContext strings.Builder
	if s.aiKnowledgeService != nil {
		aiFiles, err := s.aiKnowledgeService.ListActive(tenantID)
		if err != nil {
			log.Printf("[AI Reply] Failed to get AI knowledge files: %v", err)
		} else if len(aiFiles) > 0 {
			for _, f := range aiFiles {
				if f.Content != "" {
					fileContext.WriteString(fmt.Sprintf("--- ไฟล์: %s ---\n", f.FileName))
					// Limit each file to 15000 runes (not bytes) to avoid token overflow
					content := f.Content
					contentRunes := []rune(content)
					if len(contentRunes) > 15000 {
						content = string(contentRunes[:15000]) + "\n...(ตัดเนื้อหาส่วนที่เหลือ)"
					}
					fileContext.WriteString(content)
					fileContext.WriteString("\n\n")
				}
			}
			log.Printf("[AI Reply] Loaded %d AI knowledge files for tenant=%s", len(aiFiles), tenantID)
		}
	}

	if knowledgeContext.Len() > 0 {
		systemPrompt += "ข้อมูลสินค้า/บริการที่คุณต้องใช้ในการตอบ:\n"
		systemPrompt += knowledgeContext.String()
	}

	if fileContext.Len() > 0 {
		systemPrompt += "\nข้อมูลเพิ่มเติมจากไฟล์ความรู้ AI:\n"
		systemPrompt += fileContext.String()
	}
	systemPrompt += "\nกฎสำคัญ:\n"
	systemPrompt += "- ตอบเฉพาะจากข้อมูลที่ให้เท่านั้น ห้ามแต่งเอง\n"
	systemPrompt += "- ถ้าไม่มีข้อมูลเพียงพอที่จะตอบ ให้บอกว่า \"ขอส่งต่อให้แอดมินตอบนะคะ รอสักครู่ค่ะ\"\n"
	systemPrompt += "- ตอบเป็นภาษาไทย ยกเว้นลูกค้าถามเป็นภาษาอื่น\n"
	systemPrompt += "- ห้ามใช้ markdown หรือ formatting พิเศษ ตอบเป็นข้อความธรรมดา\n"

	// 5. Determine model
	model := openai.GPT4oMini
	if settings.Model == "gpt-4o" {
		model = openai.GPT4o
	}

	// 6. Call OpenAI
	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: customerMessage,
				},
			},
			MaxTokens:   500,
			Temperature: 0.3,
		},
	)

	if err != nil {
		log.Printf("[AI Reply] OpenAI error: %v", err)
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", nil
	}

	reply := strings.TrimSpace(resp.Choices[0].Message.Content)
	log.Printf("[AI Reply] Generated reply for tenant=%s channel=%s/%s: %s", tenantID, channelType, channelID, reply)

	return reply, nil
}
