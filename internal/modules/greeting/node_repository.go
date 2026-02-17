package greeting

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

// ImagemapData stores imagemap configuration in JSONB
type ImagemapData struct {
	AltText     string           `json:"altText"`
	BaseURL     string           `json:"baseUrl"`
	MessageText string           `json:"messageText,omitempty"`
	BaseSize    ImagemapSize     `json:"baseSize"`
	Actions     []ImagemapAction `json:"actions"`
}

type ImagemapSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type ImagemapAction struct {
	Type       string       `json:"type"`
	Text       string       `json:"text"`
	Label      string       `json:"label,omitempty"`
	GoToNodeID string       `json:"goToNodeId,omitempty"`
	Area       ImagemapArea `json:"area"`
}

type ImagemapArea struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (d ImagemapData) Value() (driver.Value, error) {
	b, err := json.Marshal(d)
	return string(b), err
}

func (d *ImagemapData) Scan(src interface{}) error {
	if src == nil {
		*d = ImagemapData{}
		return nil
	}
	var data []byte
	switch v := src.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		*d = ImagemapData{}
		return nil
	}
	return json.Unmarshal(data, d)
}

// FlowNode represents a single node in a greeting flow tree
type FlowNode struct {
	ID              string       `json:"id"`
	GreetingID      string       `json:"greetingId"`
	ParentNodeID    *string      `json:"parentNodeId"`
	TriggerText     string       `json:"triggerText"`
	GoToNodeID      *string      `json:"goToNodeId,omitempty"`
	CaptureResponse bool         `json:"captureResponse"`
	UseAiReply      bool         `json:"useAiReply"`
	NodeType        string       `json:"nodeType"`
	MessageText     string       `json:"messageText"`
	ImageURL        string       `json:"imageUrl,omitempty"`
	QuickReplies    QuickReplies `json:"quickReplies"`
	ImagemapData    ImagemapData `json:"imagemapData"`
	SortOrder       int          `json:"sortOrder"`
	CreatedAt       time.Time    `json:"createdAt"`
	UpdatedAt       time.Time    `json:"updatedAt"`
}

// FlowSession tracks which node a conversation is currently at
type FlowSession struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	CurrentNodeID  *string   `json:"currentNodeId"`
	GreetingID     string    `json:"greetingId"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type NodeRepository struct {
	db *storage.Postgres
}

func NewNodeRepository(db *storage.Postgres) *NodeRepository {
	// Auto-migrate: add columns if they don't exist
	db.DB.Exec(`ALTER TABLE greeting_flow_nodes ADD COLUMN IF NOT EXISTS go_to_node_id TEXT`)
	db.DB.Exec(`ALTER TABLE greeting_flow_nodes ADD COLUMN IF NOT EXISTS capture_response BOOLEAN DEFAULT false`)
	db.DB.Exec(`ALTER TABLE greeting_flow_nodes ADD COLUMN IF NOT EXISTS use_ai_reply BOOLEAN DEFAULT false`)
	return &NodeRepository{db: db}
}

func (r *NodeRepository) CreateNode(n *FlowNode) error {
	query := `
		INSERT INTO greeting_flow_nodes (id, greeting_id, parent_node_id, trigger_text, go_to_node_id, capture_response, use_ai_reply, node_type, message_text, image_url, quick_replies, imagemap_data, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.DB.Exec(query, n.ID, n.GreetingID, n.ParentNodeID, n.TriggerText, n.GoToNodeID, n.CaptureResponse, n.UseAiReply, n.NodeType, n.MessageText, n.ImageURL, n.QuickReplies, n.ImagemapData, n.SortOrder)
	return err
}

func (r *NodeRepository) ListNodes(greetingID string) ([]*FlowNode, error) {
	query := `
		SELECT id, greeting_id, parent_node_id, trigger_text, go_to_node_id, COALESCE(capture_response, false), COALESCE(use_ai_reply, false), node_type, message_text, COALESCE(image_url, ''),
		       COALESCE(quick_replies, '[]'), COALESCE(imagemap_data, '{}'), sort_order, created_at, updated_at
		FROM greeting_flow_nodes
		WHERE greeting_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.DB.Query(query, greetingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []*FlowNode
	for rows.Next() {
		n := &FlowNode{}
		if err := rows.Scan(&n.ID, &n.GreetingID, &n.ParentNodeID, &n.TriggerText, &n.GoToNodeID, &n.CaptureResponse, &n.UseAiReply, &n.NodeType, &n.MessageText, &n.ImageURL,
			&n.QuickReplies, &n.ImagemapData, &n.SortOrder, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (r *NodeRepository) GetNode(id string) (*FlowNode, error) {
	query := `
		SELECT id, greeting_id, parent_node_id, trigger_text, go_to_node_id, COALESCE(capture_response, false), COALESCE(use_ai_reply, false), node_type, message_text, COALESCE(image_url, ''),
		       COALESCE(quick_replies, '[]'), COALESCE(imagemap_data, '{}'), sort_order, created_at, updated_at
		FROM greeting_flow_nodes
		WHERE id = $1
	`
	n := &FlowNode{}
	err := r.db.DB.QueryRow(query, id).Scan(&n.ID, &n.GreetingID, &n.ParentNodeID, &n.TriggerText, &n.GoToNodeID, &n.CaptureResponse, &n.UseAiReply, &n.NodeType, &n.MessageText, &n.ImageURL,
		&n.QuickReplies, &n.ImagemapData, &n.SortOrder, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (r *NodeRepository) UpdateNode(n *FlowNode) error {
	query := `
		UPDATE greeting_flow_nodes
		SET parent_node_id = $1, trigger_text = $2, go_to_node_id = $3, capture_response = $4, use_ai_reply = $5, node_type = $6, message_text = $7, image_url = $8,
		    quick_replies = $9, imagemap_data = $10, sort_order = $11, updated_at = NOW()
		WHERE id = $12
	`
	_, err := r.db.DB.Exec(query, n.ParentNodeID, n.TriggerText, n.GoToNodeID, n.CaptureResponse, n.UseAiReply, n.NodeType, n.MessageText, n.ImageURL,
		n.QuickReplies, n.ImagemapData, n.SortOrder, n.ID)
	return err
}

func (r *NodeRepository) DeleteNode(id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM greeting_flow_nodes WHERE id = $1`, id)
	return err
}

// GetChildNodes returns child nodes for a given parent node
func (r *NodeRepository) GetChildNodes(parentNodeID string) ([]*FlowNode, error) {
	query := `
		SELECT id, greeting_id, parent_node_id, trigger_text, go_to_node_id, COALESCE(capture_response, false), COALESCE(use_ai_reply, false), node_type, message_text, COALESCE(image_url, ''),
		       COALESCE(quick_replies, '[]'), COALESCE(imagemap_data, '{}'), sort_order, created_at, updated_at
		FROM greeting_flow_nodes
		WHERE parent_node_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.DB.Query(query, parentNodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []*FlowNode
	for rows.Next() {
		n := &FlowNode{}
		if err := rows.Scan(&n.ID, &n.GreetingID, &n.ParentNodeID, &n.TriggerText, &n.GoToNodeID, &n.CaptureResponse, &n.UseAiReply, &n.NodeType, &n.MessageText, &n.ImageURL,
			&n.QuickReplies, &n.ImagemapData, &n.SortOrder, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// GetRootChildren returns child nodes of the greeting root (parent_node_id IS NULL)
func (r *NodeRepository) GetRootChildren(greetingID string) ([]*FlowNode, error) {
	query := `
		SELECT id, greeting_id, parent_node_id, trigger_text, go_to_node_id, COALESCE(capture_response, false), COALESCE(use_ai_reply, false), node_type, message_text, COALESCE(image_url, ''),
		       COALESCE(quick_replies, '[]'), COALESCE(imagemap_data, '{}'), sort_order, created_at, updated_at
		FROM greeting_flow_nodes
		WHERE greeting_id = $1 AND parent_node_id IS NULL
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.db.DB.Query(query, greetingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []*FlowNode
	for rows.Next() {
		n := &FlowNode{}
		if err := rows.Scan(&n.ID, &n.GreetingID, &n.ParentNodeID, &n.TriggerText, &n.GoToNodeID, &n.CaptureResponse, &n.UseAiReply, &n.NodeType, &n.MessageText, &n.ImageURL,
			&n.QuickReplies, &n.ImagemapData, &n.SortOrder, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// --- Flow Session ---

func (r *NodeRepository) GetSession(conversationID string) (*FlowSession, error) {
	query := `SELECT id, conversation_id, current_node_id, greeting_id, created_at, updated_at FROM greeting_flow_sessions WHERE conversation_id = $1`
	s := &FlowSession{}
	err := r.db.DB.QueryRow(query, conversationID).Scan(&s.ID, &s.ConversationID, &s.CurrentNodeID, &s.GreetingID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *NodeRepository) UpsertSession(s *FlowSession) error {
	query := `
		INSERT INTO greeting_flow_sessions (id, conversation_id, current_node_id, greeting_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (conversation_id)
		DO UPDATE SET current_node_id = $3, greeting_id = $4, updated_at = NOW()
	`
	_, err := r.db.DB.Exec(query, s.ID, s.ConversationID, s.CurrentNodeID, s.GreetingID)
	return err
}

func (r *NodeRepository) DeleteSession(conversationID string) error {
	_, err := r.db.DB.Exec(`DELETE FROM greeting_flow_sessions WHERE conversation_id = $1`, conversationID)
	return err
}
