package telegram

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
)

type MTProtoClient struct {
	client    *telegram.Client
	api       *tg.Client
	ctx       context.Context
	cancel    context.CancelFunc
	connected bool
	mu        sync.RWMutex
	
	appID     int
	appHash   string
	phone     string
	sessionStorage *MemorySession
}

type MemorySession struct {
	data []byte
	mu   sync.RWMutex
}

func (m *MemorySession) LoadSession(_ context.Context) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.data == nil {
		return nil, session.ErrNotFound
	}
	return m.data, nil
}

func (m *MemorySession) StoreSession(_ context.Context, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make([]byte, len(data))
	copy(m.data, data)
	return nil
}

func (m *MemorySession) GetData() []byte {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.data == nil {
		return nil
	}
	result := make([]byte, len(m.data))
	copy(result, m.data)
	return result
}

func (m *MemorySession) SetData(data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if data == nil {
		m.data = nil
		return
	}
	m.data = make([]byte, len(data))
	copy(m.data, data)
}

func NewMTProtoClient(phone string, sessionData []byte) (*MTProtoClient, error) {
	appID := 0
	appHash := os.Getenv("TELEGRAM_APP_HASH")
	appIDStr := os.Getenv("TELEGRAM_APP_ID")
	
	if appIDStr != "" {
		fmt.Sscanf(appIDStr, "%d", &appID)
	}
	
	if appID == 0 || appHash == "" {
		return nil, fmt.Errorf("TELEGRAM_APP_ID and TELEGRAM_APP_HASH environment variables are required")
	}

	sessionStorage := &MemorySession{}
	if sessionData != nil {
		sessionStorage.SetData(sessionData)
	}

	ctx, cancel := context.WithCancel(context.Background())

	client := telegram.NewClient(appID, appHash, telegram.Options{
		SessionStorage: sessionStorage,
	})

	return &MTProtoClient{
		client:         client,
		ctx:            ctx,
		cancel:         cancel,
		appID:          appID,
		appHash:        appHash,
		phone:          phone,
		sessionStorage: sessionStorage,
	}, nil
}

func (m *MTProtoClient) Connect() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.connected {
		return nil
	}

	go func() {
		err := m.client.Run(m.ctx, func(ctx context.Context) error {
			m.api = m.client.API()
			m.connected = true
			log.Printf("MTProto: Connected for phone %s", m.phone)
			
			<-ctx.Done()
			return ctx.Err()
		})
		if err != nil && err != context.Canceled {
			log.Printf("MTProto: Client error for phone %s: %v", m.phone, err)
		}
		m.connected = false
	}()

	return nil
}

func (m *MTProtoClient) Disconnect() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if m.cancel != nil {
		m.cancel()
	}
	m.connected = false
}

func (m *MTProtoClient) IsConnected() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.connected
}

func (m *MTProtoClient) GetSessionData() []byte {
	return m.sessionStorage.GetData()
}

func (m *MTProtoClient) SendCode(ctx context.Context, phone string) (string, error) {
	var codeHash string
	errChan := make(chan error, 1)
	
	go func() {
		err := m.client.Run(ctx, func(ctx context.Context) error {
			m.api = m.client.API()
			m.connected = true
			
			sentCode, err := m.api.AuthSendCode(ctx, &tg.AuthSendCodeRequest{
				PhoneNumber: phone,
				APIID:       m.appID,
				APIHash:     m.appHash,
				Settings:    tg.CodeSettings{},
			})
			if err != nil {
				errChan <- fmt.Errorf("failed to send code: %w", err)
				return err
			}
			
			switch v := sentCode.(type) {
			case *tg.AuthSentCode:
				codeHash = v.PhoneCodeHash
				errChan <- nil
			default:
				errChan <- fmt.Errorf("unexpected response type: %T", sentCode)
				return fmt.Errorf("unexpected response type: %T", sentCode)
			}
			
			// Keep running until context is canceled
			<-ctx.Done()
			return ctx.Err()
		})
		if err != nil && err != context.Canceled {
			select {
			case errChan <- err:
			default:
			}
		}
	}()
	
	// Wait for send code result
	select {
	case err := <-errChan:
		if err != nil {
			return "", err
		}
		return codeHash, nil
	case <-time.After(30 * time.Second):
		return "", fmt.Errorf("timeout waiting for code to be sent")
	}
}

func (m *MTProtoClient) SignIn(ctx context.Context, phone, code, codeHash string) (*tg.User, error) {
	var user *tg.User
	
	err := m.client.Run(ctx, func(ctx context.Context) error {
		flow := auth.NewFlow(
			auth.Constant(phone, "", auth.CodeAuthenticatorFunc(
				func(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
					return code, nil
				},
			)),
			auth.SendCodeOptions{},
		)
		
		if err := m.client.Auth().IfNecessary(ctx, flow); err != nil {
			return fmt.Errorf("auth failed: %w", err)
		}
		
		self, err := m.client.Self(ctx)
		if err != nil {
			return fmt.Errorf("failed to get self: %w", err)
		}
		
		user = self
		m.api = m.client.API()
		m.connected = true
		
		return nil
	})
	
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

func (m *MTProtoClient) VerifyCode(ctx context.Context, phone, code, codeHash string) (*tg.User, error) {
	if !m.connected || m.api == nil {
		return nil, fmt.Errorf("client not connected - please send code first")
	}
	
	authorization, err := m.api.AuthSignIn(ctx, &tg.AuthSignInRequest{
		PhoneNumber:   phone,
		PhoneCodeHash: codeHash,
		PhoneCode:     code,
	})
	if err != nil {
		return nil, fmt.Errorf("sign in failed: %w", err)
	}
	
	var user *tg.User
	switch v := authorization.(type) {
	case *tg.AuthAuthorization:
		if u, ok := v.User.(*tg.User); ok {
			user = u
		}
	case *tg.AuthAuthorizationSignUpRequired:
		return nil, fmt.Errorf("sign up required - account does not exist")
	default:
		return nil, fmt.Errorf("unexpected authorization type: %T", authorization)
	}
	
	return user, nil
}

func (m *MTProtoClient) GetMe(ctx context.Context) (*tg.User, error) {
	if !m.connected || m.api == nil {
		return nil, fmt.Errorf("not connected")
	}
	
	users, err := m.api.UsersGetUsers(ctx, []tg.InputUserClass{&tg.InputUserSelf{}})
	if err != nil {
		return nil, err
	}
	
	if len(users) == 0 {
		return nil, fmt.Errorf("no user returned")
	}
	
	if user, ok := users[0].(*tg.User); ok {
		return user, nil
	}
	
	return nil, fmt.Errorf("unexpected user type")
}

func (m *MTProtoClient) SendMessage(ctx context.Context, peerID int64, message string) error {
	if !m.connected || m.api == nil {
		return fmt.Errorf("not connected")
	}
	
	_, err := m.api.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
		Peer:     &tg.InputPeerUser{UserID: peerID},
		Message:  message,
		RandomID: int64(ctx.Value("randomID").(int)),
	})
	
	return err
}

func (m *MTProtoClient) GetDialogs(ctx context.Context) ([]tg.DialogClass, error) {
	if !m.connected || m.api == nil {
		return nil, fmt.Errorf("not connected")
	}
	
	dialogs, err := m.api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		OffsetPeer: &tg.InputPeerEmpty{},
		Limit:      100,
	})
	if err != nil {
		return nil, err
	}
	
	switch v := dialogs.(type) {
	case *tg.MessagesDialogs:
		return v.Dialogs, nil
	case *tg.MessagesDialogsSlice:
		return v.Dialogs, nil
	default:
		return nil, fmt.Errorf("unexpected dialogs type: %T", dialogs)
	}
}
