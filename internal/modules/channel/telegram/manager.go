package telegram

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/updates"
	"github.com/gotd/td/tg"
)

type MessageHandler func(ctx context.Context, accountID string, msg *tg.Message, user *tg.User)

type TelegramManager struct {
	clients        map[string]*ManagedClient
	mu             sync.RWMutex
	repo           *Repository
	messageHandler MessageHandler
}

type ManagedClient struct {
	AccountID      string
	Phone          string
	Client         *telegram.Client
	API            *tg.Client
	ctx            context.Context
	cancel         context.CancelFunc
	connected      bool
	sessionStorage *MemorySession
}

func NewTelegramManager(repo *Repository) *TelegramManager {
	return &TelegramManager{
		clients: make(map[string]*ManagedClient),
		repo:    repo,
	}
}

func (tm *TelegramManager) SetMessageHandler(handler MessageHandler) {
	tm.messageHandler = handler
}

func (tm *TelegramManager) StartAllAccounts() error {
	accounts, err := tm.repo.ListAll()
	if err != nil {
		return err
	}

	for _, account := range accounts {
		if account.Status == "active" {
			go func(acc *TelegramAccount) {
				defer func() {
					if r := recover(); r != nil {
						log.Printf("Telegram: recovered panic for account %s: %v", acc.Phone, r)
					}
				}()
				if err := tm.StartAccount(acc); err != nil {
					log.Printf("Telegram: failed to start account %s: %v", acc.Phone, err)
				}
			}(account)
		}
	}

	return nil
}

func (tm *TelegramManager) StartAccount(account *TelegramAccount) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if _, exists := tm.clients[account.ID]; exists {
		return nil
	}

	sessionStorage := &MemorySession{}
	if account.SessionData != nil {
		sessionStorage.SetData(account.SessionData)
	}

	ctx, cancel := context.WithCancel(context.Background())

	appID, appHash := getAppCredentials()
	if appID == 0 || appHash == "" {
		cancel()
		return nil
	}

	dispatcher := tg.NewUpdateDispatcher()
	
	client := telegram.NewClient(appID, appHash, telegram.Options{
		SessionStorage: sessionStorage,
		UpdateHandler:  updates.New(updates.Config{
			Handler: dispatcher,
		}),
	})

	managed := &ManagedClient{
		AccountID:      account.ID,
		Phone:          account.Phone,
		Client:         client,
		ctx:            ctx,
		cancel:         cancel,
		sessionStorage: sessionStorage,
	}

	tm.clients[account.ID] = managed

	dispatcher.OnNewMessage(func(ctx context.Context, e tg.Entities, update *tg.UpdateNewMessage) error {
		msg, ok := update.Message.(*tg.Message)
		if !ok || msg.Out {
			return nil
		}

		var user *tg.User
		var userID int64
		if peerUser, ok := msg.PeerID.(*tg.PeerUser); ok {
			userID = peerUser.UserID
			if u, exists := e.Users[peerUser.UserID]; exists {
				user = u
			}
		}

		// If user not in entities, try to fetch it
		if user == nil && userID != 0 && managed.API != nil {
			users, err := managed.API.UsersGetUsers(ctx, []tg.InputUserClass{
				&tg.InputUser{UserID: userID},
			})
			if err == nil && len(users) > 0 {
				if u, ok := users[0].(*tg.User); ok {
					user = u
				}
			}
		}

		if tm.messageHandler != nil {
			tm.messageHandler(ctx, account.ID, msg, user)
		}

		return nil
	})

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Telegram: recovered panic in run loop for account %s: %v", account.Phone, r)
				managed.connected = false
			}
		}()
		for {
			err := client.Run(ctx, func(ctx context.Context) error {
				managed.API = client.API()
				managed.connected = true
				log.Printf("Telegram: connected account %s (%s)", account.Name, account.Phone)

				status, err := client.Auth().Status(ctx)
				if err != nil {
					return err
				}
				if !status.Authorized {
					log.Printf("Telegram: account %s not authorized", account.Phone)
					return nil
				}

				<-ctx.Done()
				return ctx.Err()
			})

			managed.connected = false

			if ctx.Err() != nil {
				log.Printf("Telegram: account %s disconnected", account.Phone)
				return
			}

			if err != nil {
				log.Printf("Telegram: account %s error: %v, reconnecting in 5s...", account.Phone, err)
				time.Sleep(5 * time.Second)
			}
		}
	}()

	return nil
}

func (tm *TelegramManager) StopAccount(accountID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if managed, exists := tm.clients[accountID]; exists {
		managed.cancel()
		delete(tm.clients, accountID)
		log.Printf("Telegram: stopped account %s", accountID)
	}
}

func (tm *TelegramManager) GetClient(accountID string) *ManagedClient {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.clients[accountID]
}

func (tm *TelegramManager) SendMessage(accountID string, peerID int64, accessHash int64, message string) error {
	tm.mu.RLock()
	managed := tm.clients[accountID]
	tm.mu.RUnlock()

	if managed == nil || !managed.connected || managed.API == nil {
		return nil
	}

	_, err := managed.API.MessagesSendMessage(managed.ctx, &tg.MessagesSendMessageRequest{
		Peer: &tg.InputPeerUser{
			UserID:     peerID,
			AccessHash: accessHash,
		},
		Message:  message,
		RandomID: time.Now().UnixNano(),
	})

	return err
}

func (tm *TelegramManager) StopAll() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	for id, managed := range tm.clients {
		managed.cancel()
		delete(tm.clients, id)
	}
}

func (tm *TelegramManager) DownloadUserPhoto(accountID string, user *tg.User) ([]byte, error) {
	tm.mu.RLock()
	managed := tm.clients[accountID]
	tm.mu.RUnlock()

	if managed == nil || !managed.connected || managed.API == nil {
		return nil, fmt.Errorf("not connected")
	}

	if user == nil || user.Photo == nil {
		return nil, fmt.Errorf("no photo")
	}

	photo, ok := user.Photo.(*tg.UserProfilePhoto)
	if !ok {
		return nil, fmt.Errorf("invalid photo type")
	}

	// Download the photo using the peer photo location
	inputPeer := &tg.InputPeerUser{
		UserID:     user.ID,
		AccessHash: user.AccessHash,
	}

	location := &tg.InputPeerPhotoFileLocation{
		Peer:    inputPeer,
		PhotoID: photo.PhotoID,
		Big:     false,
	}

	// Get file
	result, err := managed.API.UploadGetFile(managed.ctx, &tg.UploadGetFileRequest{
		Location: location,
		Offset:   0,
		Limit:    1024 * 1024, // 1MB max
	})
	if err != nil {
		return nil, err
	}

	switch f := result.(type) {
	case *tg.UploadFile:
		return f.Bytes, nil
	default:
		return nil, fmt.Errorf("unexpected file type: %T", result)
	}
}

func getAppCredentials() (int, string) {
	appID := 0
	appHash := ""
	
	appIDStr := ""
	if v := getEnv("TELEGRAM_APP_ID"); v != "" {
		appIDStr = v
	}
	appHash = getEnv("TELEGRAM_APP_HASH")
	
	if appIDStr != "" {
		var id int
		if _, err := fmt.Sscanf(appIDStr, "%d", &id); err == nil {
			appID = id
		}
	}
	
	return appID, appHash
}

func getEnv(key string) string {
	return os.Getenv(key)
}
