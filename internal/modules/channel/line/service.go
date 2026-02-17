package line

import (
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(userID string) ([]*LineAccount, error) {
	return s.repo.List(userID)
}

func (s *Service) ListByTenantID(tenantID string) ([]*LineAccount, error) {
	return s.repo.ListByTenantID(tenantID)
}

func (s *Service) ListByUserID(userID string) ([]*LineAccount, error) {
	return s.repo.List(userID)
}

// CheckPackageLimit checks if user has reached their package limit for a channel type
// Returns: currentCount, maxAllowed, error
func (s *Service) CheckPackageLimit(userID string, channelType string) (int, int, error) {
	// Get current count of LINE accounts for this user
	accounts, err := s.repo.List(userID)
	if err != nil {
		return 0, 0, err
	}
	currentCount := len(accounts)

	// Get user's package limit
	var maxAllowed int
	query := `
		SELECT COALESCE(p.max_line_accounts, 0)
		FROM users u
		LEFT JOIN packages p ON u.package_id = p.id
		WHERE u.id = $1
	`
	err = s.repo.db.DB.QueryRow(query, userID).Scan(&maxAllowed)
	if err != nil {
		// If no package found, allow unlimited (for owners)
		return currentCount, 0, nil
	}

	return currentCount, maxAllowed, nil
}

func (s *Service) Create(tenantID, userID, name, channelID, channelSecret, accessToken string) (*LineAccount, error) {
	// Check if channel ID already exists globally
	existing, _ := s.repo.GetByChannelIDGlobal(channelID)
	if existing != nil {
		return nil, errors.New("channel ID already registered")
	}

	account := &LineAccount{
		ID:            uuid.New().String(),
		TenantID:      tenantID,
		UserID:        userID,
		Name:          name,
		ChannelID:     channelID,
		ChannelSecret: channelSecret,
		AccessToken:   accessToken,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.Create(account); err != nil {
		return nil, err
	}

	// Don't return sensitive data
	account.ChannelSecret = ""
	account.AccessToken = ""

	return account, nil
}

func (s *Service) GetByID(userID, id string) (*LineAccount, error) {
	account, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	// Don't return sensitive data
	account.ChannelSecret = ""
	account.AccessToken = ""

	return account, nil
}

func (s *Service) GetByIDWithSecret(id string) (*LineAccount, error) {
	return s.repo.GetByIDWithSecret(id)
}

func (s *Service) Update(userID, id, name, channelID, channelSecret, accessToken string) (*LineAccount, error) {
	account, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, errors.New("LINE account not found")
	}

	if name != "" {
		account.Name = name
	}
	if channelID != "" {
		account.ChannelID = channelID
	}
	if channelSecret != "" {
		account.ChannelSecret = channelSecret
	}
	if accessToken != "" {
		account.AccessToken = accessToken
	}
	account.UpdatedAt = time.Now()

	if err := s.repo.Update(account); err != nil {
		return nil, err
	}

	// Don't return sensitive data
	account.ChannelSecret = ""
	account.AccessToken = ""

	return account, nil
}

func (s *Service) Delete(userID, id string) error {
	return s.repo.Delete(userID, id)
}

func (s *Service) GetOrCreateConversation(account *LineAccount, lineUserID string) (*Conversation, error) {
	return s.GetOrCreateConversationWithGroup(account, lineUserID, "", false)
}

func (s *Service) GetOrCreateConversationWithGroup(account *LineAccount, lineUserID, groupID string, isGroup bool) (*Conversation, error) {
	// For group chats, use groupID as the customer_id
	customerID := lineUserID
	if isGroup && groupID != "" {
		customerID = groupID
	}

	// Try to get existing conversation
	conv, err := s.repo.GetConversationByLineUserID(account.ID, customerID)
	if err == nil {
		// Update profile if avatar is missing (only for 1:1 chats)
		if !isGroup && conv.CustomerAvatar == "" {
			client := NewClient(account.AccessToken)
			if profile, err := client.GetProfile(lineUserID); err == nil {
				conv.CustomerName = profile.DisplayName
				conv.CustomerAvatar = profile.PictureURL
				s.repo.UpdateConversationProfile(conv.ID, profile.DisplayName, profile.PictureURL)
			}
		}
		return conv, nil
	}

	// Get user/group profile from LINE API
	userName := "LINE User"
	userAvatar := ""
	client := NewClient(account.AccessToken)

	if isGroup && groupID != "" {
		// Get group summary from LINE API
		groupSummary, groupErr := client.GetGroupSummary(groupID)
		if groupErr == nil {
			userName = groupSummary.GroupName
			userAvatar = groupSummary.PictureURL
			log.Printf("LINE: Got group summary for %s: name=%s, avatar=%s", groupID, userName, userAvatar)
		} else {
			userName = "LINE Group"
			log.Printf("LINE: Failed to get group summary for %s: %v", groupID, groupErr)
		}
	} else {
		// Get user profile
		profile, profileErr := client.GetProfile(lineUserID)
		if profileErr == nil {
			userName = profile.DisplayName
			userAvatar = profile.PictureURL
			log.Printf("LINE: Got profile for user %s: name=%s, avatar=%s", lineUserID, userName, userAvatar)
		} else {
			log.Printf("LINE: Failed to get profile for user %s: %v", lineUserID, profileErr)
		}
	}

	// Create new conversation
	conv = &Conversation{
		ID:              uuid.New().String(),
		TenantID:        account.TenantID,
		LineAccountID:   account.ID,
		LineAccountName: account.Name,
		CustomerID:      customerID,
		CustomerName:    userName,
		CustomerAvatar:  userAvatar,
		Status:          "open",
		UnreadCount:     0,
		IsGroup:         isGroup,
		GroupID:         groupID,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.repo.CreateConversationWithAvatar(conv); err != nil {
		return nil, err
	}

	return conv, nil
}

func (s *Service) SaveIncomingMessage(conversationID, content, replyToken string) (*Message, error) {
	return s.SaveIncomingMessageWithImageAndExternalID(conversationID, content, "", "", replyToken, "")
}

func (s *Service) SaveIncomingMessageWithImage(conversationID, content, imageURL, replyToken string) (*Message, error) {
	return s.SaveIncomingMessageWithImageAndExternalID(conversationID, content, imageURL, "", replyToken, "")
}

func (s *Service) SaveIncomingMessageWithImageAndExternalID(conversationID, content, imageURL, stickerURL, replyToken, externalID string) (*Message, error) {
	return s.SaveIncomingMessageFull(conversationID, content, imageURL, stickerURL, replyToken, externalID, "", "")
}

func (s *Service) SaveIncomingMessageFull(conversationID, content, imageURL, stickerURL, replyToken, externalID, senderName, senderAvatar string) (*Message, error) {
	message := &Message{
		ID:             uuid.New().String(),
		ExternalID:     externalID,
		ConversationID: conversationID,
		Content:        content,
		ImageURL:       imageURL,
		StickerURL:     stickerURL,
		Sender:         "customer",
		SenderName:     senderName,
		SenderAvatar:   senderAvatar,
		Status:         "delivered",
		ReplyToken:     replyToken,
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessageWithImageAndSticker(message); err != nil {
		if err == ErrDuplicateMessage {
			log.Printf("Duplicate message detected via ON CONFLICT, skipping: %s", externalID)
			return nil, nil
		}
		return nil, err
	}

	// Save reply token for later use (Reply API is free, Push API costs quota)
	if replyToken != "" {
		s.repo.SaveReplyToken(conversationID, replyToken)
	}

	// Update conversation
	displayContent := content
	if imageURL != "" && content == "" {
		displayContent = "[Image]"
	}
	s.repo.UpdateConversationLastMessage(conversationID, displayContent)

	return message, nil
}

// SendTypingIndicator shows typing animation to the LINE user
func (s *Service) SendTypingIndicator(conversationID string) error {
	// Get conversation
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return err
	}

	// Get LINE account
	account, err := s.repo.GetByIDWithSecret(conv.LineAccountID)
	if err != nil {
		return err
	}

	// Send typing indicator via LINE API
	client := NewClient(account.AccessToken)
	return client.ShowLoadingAnimation(conv.CustomerID, 5)
}

func (s *Service) SendReply(conversationID, content string) (*Message, error) {
	// Get conversation
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Get LINE accounts
	account, err := s.repo.GetByIDWithSecret(conv.LineAccountID)
	if err != nil {
		return nil, err
	}

	// Get latest reply token from conversation
	replyToken := s.repo.GetLatestReplyToken(conversationID)

	// Send message via LINE API
	client := NewClient(account.AccessToken)

	// Try Reply API first (free), fallback to Push API (costs quota)
	if replyToken != "" {
		err = client.ReplyMessage(replyToken, content)
		if err != nil {
			// Reply token expired, use Push API
			err = client.PushMessage(conv.CustomerID, content)
		}
	} else {
		err = client.PushMessage(conv.CustomerID, content)
	}

	if err != nil {
		return nil, err
	}

	// Clear reply token after use
	s.repo.ClearReplyToken(conversationID)

	// Save message
	message := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        content,
		Sender:         "agent",
		Status:         "sent",
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessage(message); err != nil {
		return nil, err
	}

	// Update conversation
	s.repo.UpdateConversationLastMessage(conversationID, content)

	return message, nil
}

func (s *Service) SendImageReply(conversationID, imageURL string) (*Message, error) {
	// Get conversation
	conv, err := s.repo.GetConversationByID(conversationID)
	if err != nil {
		return nil, err
	}

	// Get LINE account
	account, err := s.repo.GetByIDWithSecret(conv.LineAccountID)
	if err != nil {
		return nil, err
	}

	// Send image via LINE API
	client := NewClient(account.AccessToken)
	err = client.PushImageMessage(conv.CustomerID, imageURL)
	if err != nil {
		return nil, err
	}

	// Save message with image URL
	message := &Message{
		ID:             uuid.New().String(),
		ConversationID: conversationID,
		Content:        "[Image]",
		ImageURL:       imageURL,
		Sender:         "agent",
		Status:         "sent",
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateMessageWithImage(message); err != nil {
		return nil, err
	}

	// Update conversation
	s.repo.UpdateConversationLastMessage(conversationID, "[Image]")

	return message, nil
}

// Quick Reply Service Methods

func (s *Service) ListQuickReplies(lineAccountID string) ([]*QuickReply, error) {
	return s.repo.ListQuickReplies(lineAccountID)
}

func (s *Service) CreateQuickReply(lineAccountID, title, content string, sortOrder int) (*QuickReply, error) {
	qr := &QuickReply{
		ID:            uuid.New().String(),
		LineAccountID: lineAccountID,
		Title:         title,
		Content:       content,
		SortOrder:     sortOrder,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.CreateQuickReply(qr); err != nil {
		return nil, err
	}

	return qr, nil
}

func (s *Service) UpdateQuickReply(id, title, content string, sortOrder int) (*QuickReply, error) {
	qr, err := s.repo.GetQuickReply(id)
	if err != nil {
		return nil, err
	}

	qr.Title = title
	qr.Content = content
	qr.SortOrder = sortOrder

	if err := s.repo.UpdateQuickReply(qr); err != nil {
		return nil, err
	}

	return qr, nil
}

func (s *Service) DeleteQuickReply(id string) error {
	return s.repo.DeleteQuickReply(id)
}

// UpdateMissingAvatars updates avatars for all conversations that don't have one
func (s *Service) UpdateMissingAvatars() (int, error) {
	// Get all conversations without avatar
	conversations, err := s.repo.GetConversationsWithoutAvatar()
	if err != nil {
		return 0, err
	}

	updated := 0
	for _, conv := range conversations {
		// Get LINE account
		account, err := s.repo.GetByIDWithSecret(conv.LineAccountID)
		if err != nil {
			continue
		}

		// Get user profile from LINE API
		client := NewClient(account.AccessToken)
		profile, err := client.GetProfile(conv.CustomerID)
		if err != nil {
			continue
		}

		// Update conversation profile
		if err := s.repo.UpdateConversationProfile(conv.ID, profile.DisplayName, profile.PictureURL); err != nil {
			continue
		}

		updated++
	}

	return updated, nil
}
