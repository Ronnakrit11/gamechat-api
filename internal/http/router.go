package http

import (
	"context"
	"io"
	"log"
	nethttp "net/http"
	neturl "net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/gotd/td/tg"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/admin"
	"github.com/ronnakrit/chat-api/internal/modules/adminstats"
	"github.com/ronnakrit/chat-api/internal/modules/aiknowledge"
	"github.com/ronnakrit/chat-api/internal/modules/aisettings"
	"github.com/ronnakrit/chat-api/internal/modules/allergyalert"
	"github.com/ronnakrit/chat-api/internal/modules/appointment"
	"github.com/ronnakrit/chat-api/internal/modules/auth"
	"github.com/ronnakrit/chat-api/internal/modules/bankaccount"
	"github.com/ronnakrit/chat-api/internal/modules/booking"
	"github.com/ronnakrit/chat-api/internal/modules/broadcast"
	"github.com/ronnakrit/chat-api/internal/modules/car"
	"github.com/ronnakrit/chat-api/internal/modules/carbooking"
	"github.com/ronnakrit/chat-api/internal/modules/carcustomer"
	"github.com/ronnakrit/chat-api/internal/modules/carpart"
	"github.com/ronnakrit/chat-api/internal/modules/channel/facebook"
	"github.com/ronnakrit/chat-api/internal/modules/channel/instagram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/channel/telegram"
	"github.com/ronnakrit/chat-api/internal/modules/channel/tiktokshop"
	"github.com/ronnakrit/chat-api/internal/modules/channel/waha"
	"github.com/ronnakrit/chat-api/internal/modules/channel/wasender"
	"github.com/ronnakrit/chat-api/internal/modules/channel/whatsapp"
	"github.com/ronnakrit/chat-api/internal/modules/clinic"
	"github.com/ronnakrit/chat-api/internal/modules/clinicservice"
	"github.com/ronnakrit/chat-api/internal/modules/companyinfo"
	"github.com/ronnakrit/chat-api/internal/modules/consentform"
	"github.com/ronnakrit/chat-api/internal/modules/coursebundle"
	"github.com/ronnakrit/chat-api/internal/modules/customer"
	"github.com/ronnakrit/chat-api/internal/modules/doctor"
	"github.com/ronnakrit/chat-api/internal/modules/document"
	"github.com/ronnakrit/chat-api/internal/modules/examinationroom"
	"github.com/ronnakrit/chat-api/internal/modules/facechart"
	"github.com/ronnakrit/chat-api/internal/modules/finance"
	"github.com/ronnakrit/chat-api/internal/modules/financecategory"
	"github.com/ronnakrit/chat-api/internal/modules/followup"
	"github.com/ronnakrit/chat-api/internal/modules/greeting"
	"github.com/ronnakrit/chat-api/internal/modules/inbox"
	"github.com/ronnakrit/chat-api/internal/modules/inventory"
	"github.com/ronnakrit/chat-api/internal/modules/knowledge"
	"github.com/ronnakrit/chat-api/internal/modules/labreport"
	"github.com/ronnakrit/chat-api/internal/modules/loyalty"
	"github.com/ronnakrit/chat-api/internal/modules/medcertificate"
	"github.com/ronnakrit/chat-api/internal/modules/medication"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/modules/opdvisit"
	pkg "github.com/ronnakrit/chat-api/internal/modules/package"
	"github.com/ronnakrit/chat-api/internal/modules/patient"
	"github.com/ronnakrit/chat-api/internal/modules/payment"
	"github.com/ronnakrit/chat-api/internal/modules/performance"
	"github.com/ronnakrit/chat-api/internal/modules/product"
	"github.com/ronnakrit/chat-api/internal/modules/referral"
	"github.com/ronnakrit/chat-api/internal/modules/showroom"
	"github.com/ronnakrit/chat-api/internal/modules/spabilling"
	"github.com/ronnakrit/chat-api/internal/modules/spabooking"
	"github.com/ronnakrit/chat-api/internal/modules/spabranch"
	"github.com/ronnakrit/chat-api/internal/modules/spamembership"
	"github.com/ronnakrit/chat-api/internal/modules/spareview"
	"github.com/ronnakrit/chat-api/internal/modules/sparoom"
	"github.com/ronnakrit/chat-api/internal/modules/spaservice"
	"github.com/ronnakrit/chat-api/internal/modules/stockcount"
	"github.com/ronnakrit/chat-api/internal/modules/stockmovement"
	"github.com/ronnakrit/chat-api/internal/modules/tag"
	"github.com/ronnakrit/chat-api/internal/modules/telegramnotify"
	"github.com/ronnakrit/chat-api/internal/modules/therapist"
	"github.com/ronnakrit/chat-api/internal/modules/translate"
	"github.com/ronnakrit/chat-api/internal/modules/treatment"
	"github.com/ronnakrit/chat-api/internal/modules/upload"
	"github.com/ronnakrit/chat-api/internal/modules/workshift"

	"github.com/ronnakrit/chat-api/internal/queue"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type RouteServices struct {
	LineService       *line.Service
	KnowledgeService  *knowledge.Service
	InboxService      *inbox.Service
	AIReplyService    *aisettings.AIReplyService
	AISettingsService *aisettings.Service
	FollowUpService   *followup.Service
	GreetingService   *greeting.Service
}

func SetupRoutes(ctx context.Context, app *fiber.App, db *storage.Postgres, rdb *storage.Redis, hub *realtime.Hub, cfg *config.Config, messageQueue *queue.MessageQueue) *RouteServices {
	// Initialize R2 storage
	r2, err := storage.NewR2Storage()
	if err != nil {
		log.Printf("Warning: R2 storage not configured: %v", err)
	}

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	// Image proxy (for PDF logo - avoids CORS issues with R2)
	// Protected with auth + domain allowlist to prevent SSRF
	app.Get("/api/proxy-image", middleware.Protected(cfg.JWTSecret), func(c *fiber.Ctx) error {
		imageURL := c.Query("url")
		if imageURL == "" {
			return c.Status(400).JSON(fiber.Map{"error": "missing url parameter"})
		}

		// Validate URL scheme and domain to prevent SSRF
		parsed, parseErr := neturl.Parse(imageURL)
		if parseErr != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			return c.Status(400).JSON(fiber.Map{"error": "invalid url"})
		}
		host := strings.ToLower(parsed.Hostname())
		allowedSuffixes := []string{".r2.dev", ".cloudflarestorage.com"}
		isAllowed := false
		for _, suffix := range allowedSuffixes {
			if strings.HasSuffix(host, suffix) {
				isAllowed = true
				break
			}
		}
		if !isAllowed {
			return c.Status(403).JSON(fiber.Map{"error": "url domain not allowed"})
		}

		httpClient := &nethttp.Client{Timeout: 10 * time.Second}
		resp, err := httpClient.Get(imageURL)
		if err != nil {
			return c.Status(502).JSON(fiber.Map{"error": "failed to fetch image"})
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return c.Status(502).JSON(fiber.Map{"error": "image fetch returned non-200"})
		}
		contentType := resp.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "image/png"
		}
		c.Set("Content-Type", contentType)
		c.Set("Cache-Control", "public, max-age=86400")
		// Limit response body to 10MB to prevent memory exhaustion
		body, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to read image"})
		}
		return c.Send(body)
	})

	// Queue status endpoint for debugging
	app.Get("/queue-status", func(c *fiber.Ctx) error {
		if messageQueue == nil {
			return c.JSON(fiber.Map{"error": "queue not initialized"})
		}
		incomingLen, _ := messageQueue.GetQueueLength(c.Context(), "queue:incoming_messages")
		outgoingLen, _ := messageQueue.GetQueueLength(c.Context(), "queue:outgoing_messages")
		return c.JSON(fiber.Map{
			"incoming_queue_length": incomingLen,
			"outgoing_queue_length": outgoingLen,
		})
	})

	// API routes
	api := app.Group("/api")

	// Auth routes
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)

	authGroup := api.Group("/auth")
	authGroup.Post("/register", authHandler.Register)
	authGroup.Post("/login", authHandler.Login)
	authGroup.Get("/me", middleware.Protected(cfg.JWTSecret), authHandler.Me)

	// User management routes (Owner Dashboard)
	usersGroup := api.Group("/users", middleware.Protected(cfg.JWTSecret))
	usersGroup.Get("/", authHandler.ListUsers)
	usersGroup.Post("/", authHandler.CreateUser)
	usersGroup.Put("/:id", authHandler.UpdateUser)
	usersGroup.Delete("/:id", authHandler.DeleteUser)

	// Telegram Notification service (needed for admin OTP)
	telegramNotifyRepo := telegramnotify.NewRepository(db)
	telegramNotifyService := telegramnotify.NewService(telegramNotifyRepo)

	// Admin routes
	adminRepo := admin.NewRepository(db)
	adminService := admin.NewService(adminRepo, cfg.JWTSecret)
	adminService.SetTelegramNotifyService(telegramNotifyService)
	adminHandler := admin.NewHandler(adminService)

	// Admin login (public)
	authGroup.Post("/admin/login", adminHandler.Login)
	authGroup.Post("/admin/verify-otp", adminHandler.VerifyOTP)

	// Admin management (protected)
	adminGroup := api.Group("/admins", middleware.Protected(cfg.JWTSecret))
	adminGroup.Get("/", adminHandler.List)
	adminGroup.Post("/", adminHandler.Create)
	adminGroup.Get("/:id", adminHandler.Get)
	adminGroup.Put("/:id", adminHandler.Update)
	adminGroup.Put("/:id/password", adminHandler.UpdatePassword)
	adminGroup.Delete("/:id", adminHandler.Delete)
	adminGroup.Get("/:id/channels", adminHandler.GetChannelAssignments)
	adminGroup.Put("/:id/channels", adminHandler.SetChannelAssignments)

	// Work Shift routes
	workshiftRepo := workshift.NewRepository(db)
	workshiftService := workshift.NewService(workshiftRepo)
	workshiftHandler := workshift.NewHandler(workshiftService)

	workshiftGroup := api.Group("/work-shifts", middleware.Protected(cfg.JWTSecret))
	workshiftGroup.Get("/", workshiftHandler.List)
	workshiftGroup.Post("/", workshiftHandler.Create)
	workshiftGroup.Get("/:id", workshiftHandler.Get)
	workshiftGroup.Put("/:id", workshiftHandler.Update)
	workshiftGroup.Delete("/:id", workshiftHandler.Delete)

	// Upload routes (for images)
	if r2 != nil {
		uploadHandler := upload.NewHandler(r2)
		api.Post("/upload", middleware.Protected(cfg.JWTSecret), uploadHandler.Upload)
	} else {
		api.Post("/upload", middleware.Protected(cfg.JWTSecret), func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error":   true,
				"message": "Image upload is not configured. Please add R2 environment variables.",
			})
		})
	}

	// LINE channel routes
	lineRepo := line.NewRepository(db)
	lineService := line.NewService(lineRepo)
	lineAPIBaseURL := "https://game.expert8sols.com"
	lineHandler := line.NewHandler(lineService, lineAPIBaseURL)
	lineWebhook := line.NewWebhookHandler(lineService, hub, messageQueue, r2)

	lineGroup := api.Group("/channels/line", middleware.Protected(cfg.JWTSecret))
	lineGroup.Get("/", lineHandler.List)
	lineGroup.Post("/", lineHandler.Create)
	lineGroup.Get("/:id", lineHandler.Get)
	lineGroup.Put("/:id", lineHandler.Update)
	lineGroup.Delete("/:id", lineHandler.Delete)
	lineGroup.Get("/:id/webhook", lineHandler.GetWebhookURL)

	// Quick Reply routes
	lineGroup.Get("/:id/quick-replies", lineHandler.ListQuickReplies)
	lineGroup.Post("/:id/quick-replies", lineHandler.CreateQuickReply)
	lineGroup.Put("/:id/quick-replies/:replyId", lineHandler.UpdateQuickReply)
	lineGroup.Delete("/:id/quick-replies/:replyId", lineHandler.DeleteQuickReply)

	// Admin utility routes
	lineGroup.Post("/update-avatars", lineHandler.UpdateMissingAvatars)

	// LINE webhook (public)
	app.Post("/webhook/line/:accountId", lineWebhook.Handle)

	// WhatsApp channel routes
	whatsappRepo := whatsapp.NewRepository(db)
	whatsappService := whatsapp.NewService(whatsappRepo)
	whatsappHandler := whatsapp.NewHandler(whatsappService)
	whatsappWebhook := whatsapp.NewWebhookHandler(whatsappRepo, hub, r2, cfg.WhatsAppVerifyToken)
	embeddedSignupHandler := whatsapp.NewEmbeddedSignupHandler(whatsappRepo, cfg.FacebookAppID, cfg.FacebookAppSecret, cfg.FrontendURL)

	whatsappGroup := api.Group("/channels/whatsapp", middleware.Protected(cfg.JWTSecret))
	whatsappGroup.Get("/", whatsappHandler.List)
	whatsappGroup.Post("/", whatsappHandler.Create)
	whatsappGroup.Get("/:id", whatsappHandler.Get)
	whatsappGroup.Put("/:id", whatsappHandler.Update)
	whatsappGroup.Delete("/:id", whatsappHandler.Delete)
	whatsappGroup.Get("/:id/webhook", whatsappHandler.GetWebhookURL)

	// WhatsApp Embedded Signup routes
	whatsappGroup.Get("/embedded-signup/config", embeddedSignupHandler.GetConfig)
	whatsappGroup.Post("/embedded-signup/exchange", embeddedSignupHandler.ExchangeCode)
	whatsappGroup.Post("/embedded-signup/process", embeddedSignupHandler.ProcessEmbeddedData)

	// WhatsApp webhook (public)
	app.All("/webhook/whatsapp/:accountId", whatsappWebhook.Handle)

	// WaSender channel routes
	wasenderRepo := wasender.NewRepository(db)
	wasenderService := wasender.NewService(wasenderRepo)
	wasenderHandler := wasender.NewHandler(wasenderService)
	wasenderWebhook := wasender.NewWebhookHandler(wasenderRepo, hub, r2, cfg.WaSenderWebhookSecret)

	wasenderGroup := api.Group("/channels/wasender", middleware.Protected(cfg.JWTSecret))
	wasenderGroup.Get("/", wasenderHandler.List)
	wasenderGroup.Post("/", wasenderHandler.Create)
	wasenderGroup.Get("/:id", wasenderHandler.Get)
	wasenderGroup.Put("/:id", wasenderHandler.Update)
	wasenderGroup.Delete("/:id", wasenderHandler.Delete)
	wasenderGroup.Get("/:id/webhook", wasenderHandler.GetWebhookURL)

	// WaSender webhook (public)
	app.Post("/webhook/wasender/:accountId", wasenderWebhook.Handle)

	// WAHA (WhatsApp QR Scan) channel routes
	wahaRepo := waha.NewRepository(db)
	wahaClient := waha.NewClient(cfg.WAHABaseURL, cfg.WAHAAPIKey)
	wahaService := waha.NewService(wahaRepo, wahaClient)
	wahaHandler := waha.NewHandler(wahaService)
	wahaWebhook := waha.NewWebhookHandler(wahaRepo, hub, wahaClient)

	// Connect WAHA service to WhatsApp service for message sending
	whatsappService.SetWAHAService(wahaService)

	wahaGroup := api.Group("/channels/waha", middleware.Protected(cfg.JWTSecret))
	wahaGroup.Get("/", wahaHandler.List)
	wahaGroup.Post("/", wahaHandler.Create)
	wahaGroup.Get("/:id", wahaHandler.Get)
	wahaGroup.Delete("/:id", wahaHandler.Delete)
	wahaGroup.Get("/:id/qr", wahaHandler.GetQRCode)
	wahaGroup.Get("/:id/status", wahaHandler.GetStatus)

	// WAHA webhook (public)
	app.Post("/webhook/waha/:sessionName", wahaWebhook.Handle)

	// TikTok Shop channel routes
	tiktokshopRepo := tiktokshop.NewRepository(db)
	tiktokshopService := tiktokshop.NewService(tiktokshopRepo)
	tiktokshopHandler := tiktokshop.NewHandler(tiktokshopService, cfg.FrontendURL)
	tiktokshopWebhook := tiktokshop.NewWebhookHandler(tiktokshopRepo, hub, r2)

	tiktokshopGroup := api.Group("/channels/tiktokshop", middleware.Protected(cfg.JWTSecret))
	tiktokshopGroup.Get("/", tiktokshopHandler.List)
	tiktokshopGroup.Post("/", tiktokshopHandler.Create)
	tiktokshopGroup.Get("/:id", tiktokshopHandler.Get)
	tiktokshopGroup.Put("/:id", tiktokshopHandler.Update)
	tiktokshopGroup.Delete("/:id", tiktokshopHandler.Delete)
	tiktokshopGroup.Get("/:id/webhook", tiktokshopHandler.GetWebhookURL)
	tiktokshopGroup.Get("/:id/auth-url", tiktokshopHandler.GetAuthURL)

	// TikTok Shop OAuth callback (public)
	api.Get("/channels/tiktokshop/oauth/callback", tiktokshopHandler.OAuthCallback)

	// TikTok Shop webhook (public)
	app.Post("/webhook/tiktokshop/:accountId", tiktokshopWebhook.Handle)

	// Facebook Messenger channel routes
	facebookRepo := facebook.NewRepository(db)
	facebookService := facebook.NewService(facebookRepo)
	apiBaseURL := "https://game.expert8sols.com"
	facebookHandler := facebook.NewHandler(facebookService, cfg.FrontendURL, cfg.FacebookAppID, cfg.FacebookAppSecret, apiBaseURL)
	facebookWebhook := facebook.NewWebhookHandler(facebookRepo, hub, r2)

	// Facebook OAuth callback (public) - must be before protected routes
	api.Get("/channels/facebook/oauth/callback", facebookHandler.OAuthCallback)
	api.Get("/channels/facebook/pages", facebookHandler.ListAvailablePages)

	facebookGroup := api.Group("/channels/facebook", middleware.Protected(cfg.JWTSecret))
	facebookGroup.Get("/", facebookHandler.List)
	facebookGroup.Post("/", facebookHandler.Create)
	facebookGroup.Get("/oauth/url", facebookHandler.GetOAuthURL)
	facebookGroup.Post("/connect", facebookHandler.ConnectPage)
	facebookGroup.Get("/:id", facebookHandler.Get)
	facebookGroup.Put("/:id", facebookHandler.Update)
	facebookGroup.Delete("/:id", facebookHandler.Delete)
	facebookGroup.Get("/:id/webhook", facebookHandler.GetWebhookURL)

	// Facebook webhook (public) - supports both GET (verification) and POST (events)
	app.All("/webhook/facebook", facebookWebhook.Handle)
	app.All("/webhook/facebook/:pageId", facebookWebhook.Handle)

	// Instagram channel routes
	instagramRepo := instagram.NewRepository(db)
	instagramService := instagram.NewService(instagramRepo)
	instagramHandler := instagram.NewHandler(instagramService)
	instagramWebhook := instagram.NewWebhookHandler(instagramRepo, hub, r2)

	instagramGroup := api.Group("/channels/instagram", middleware.Protected(cfg.JWTSecret))
	instagramGroup.Get("/", instagramHandler.List)
	instagramGroup.Post("/", instagramHandler.Create)
	instagramGroup.Get("/oauth/url", instagramHandler.GetOAuthURL)
	instagramGroup.Post("/oauth/callback", instagramHandler.OAuthCallback)
	instagramGroup.Get("/:id", instagramHandler.Get)
	instagramGroup.Put("/:id", instagramHandler.Update)
	instagramGroup.Delete("/:id", instagramHandler.Delete)
	instagramGroup.Get("/:id/webhook", instagramHandler.GetWebhookURL)

	// Instagram webhook (public)
	app.All("/webhook/instagram", instagramWebhook.Handle)
	app.All("/webhook/instagram/:accountId", instagramWebhook.Handle)

	// Telegram channel routes
	telegramRepo := telegram.NewRepository(db)
	telegramService := telegram.NewService(telegramRepo)
	telegramHandler := telegram.NewHandler(telegramService)
	telegramWebhook := telegram.NewWebhookHandler(telegramRepo, hub, r2)

	// Set up Telegram message handler and start all accounts
	telegramWebhook.SetManager(telegramService.GetManager())
	telegramService.GetManager().SetMessageHandler(func(ctx context.Context, accountID string, msg *tg.Message, user *tg.User) {
		telegramWebhook.HandleIncomingMessage(ctx, accountID, msg, user)
	})
	go func() {
		if err := telegramService.StartAllAccounts(); err != nil {
			log.Printf("Failed to start Telegram accounts: %v", err)
		}
	}()

	telegramGroup := api.Group("/channels/telegram", middleware.Protected(cfg.JWTSecret))
	telegramGroup.Get("/", telegramHandler.List)
	telegramGroup.Post("/send-code", telegramHandler.SendCode)
	telegramGroup.Post("/verify-code", telegramHandler.VerifyCode)
	telegramGroup.Get("/:id", telegramHandler.Get)
	telegramGroup.Put("/:id", telegramHandler.Update)
	telegramGroup.Delete("/:id", telegramHandler.Delete)

	// Telegram webhook (public) - for MTProto updates
	app.Post("/webhook/telegram/:userId", telegramWebhook.Handle)

	// Message routes
	messageRepo := message.NewRepository(db)

	// Inbox routes
	inboxRepo := inbox.NewRepository(db)
	inboxService := inbox.NewService(inboxRepo)
	aiService := inbox.NewAIService(cfg.OpenAIAPIKey, messageRepo)
	inboxHandler := inbox.NewHandler(inboxService, lineService, adminService, aiService)

	inboxGroup := api.Group("/inbox", middleware.Protected(cfg.JWTSecret))
	inboxGroup.Get("/", inboxHandler.List)
	inboxGroup.Get("/:id", inboxHandler.Get)
	inboxGroup.Put("/:id/status", inboxHandler.UpdateStatus)
	inboxGroup.Post("/:id/read", inboxHandler.MarkAsRead)
	inboxGroup.Post("/:id/typing", inboxHandler.SendTypingIndicator)
	inboxGroup.Post("/:id/summarize", inboxHandler.SummarizeOrder)
	inboxGroup.Put("/:id/bot", inboxHandler.ToggleBot)
	inboxGroup.Put("/:id/customer-name", inboxHandler.UpdateCustomName)
	messageService := message.NewService(messageRepo, lineService, whatsappService, wasenderService, tiktokshopService, facebookService, telegramService, hub)
	messageHandler := message.NewHandler(messageService)

	inboxGroup.Get("/:id/messages", messageHandler.List)
	inboxGroup.Post("/:id/messages", messageHandler.Send)

	// Knowledge routes
	knowledgeRepo := knowledge.NewRepository(db)
	knowledgeService := knowledge.NewService(knowledgeRepo)
	knowledgeHandler := knowledge.NewHandler(knowledgeService)

	knowledgeGroup := api.Group("/knowledge", middleware.Protected(cfg.JWTSecret))
	knowledgeGroup.Get("/", knowledgeHandler.List)
	knowledgeGroup.Post("/", knowledgeHandler.Create)
	knowledgeGroup.Put("/:id", knowledgeHandler.Update)
	knowledgeGroup.Delete("/:id", knowledgeHandler.Delete)

	// AI Knowledge Files routes
	aiKnowledgeRepo := aiknowledge.NewRepository(db)
	aiKnowledgeService := aiknowledge.NewService(aiKnowledgeRepo)
	aiKnowledgeHandler := aiknowledge.NewHandler(aiKnowledgeService, r2)

	aiKnowledgeGroup := api.Group("/ai-knowledge", middleware.Protected(cfg.JWTSecret))
	aiKnowledgeGroup.Get("/", aiKnowledgeHandler.List)
	aiKnowledgeGroup.Post("/upload", aiKnowledgeHandler.Upload)
	aiKnowledgeGroup.Put("/:id/content", aiKnowledgeHandler.UpdateContent)
	aiKnowledgeGroup.Put("/:id/toggle", aiKnowledgeHandler.ToggleActive)
	aiKnowledgeGroup.Delete("/:id", aiKnowledgeHandler.Delete)

	// AI Settings routes
	aiSettingsRepo := aisettings.NewRepository(db)
	aiSettingsService := aisettings.NewService(aiSettingsRepo)
	aiReplyService := aisettings.NewAIReplyService(cfg.OpenAIAPIKey, aiSettingsRepo, knowledgeService, aiKnowledgeService)
	aiSettingsHandler := aisettings.NewHandler(aiSettingsService, aiReplyService)

	aiGroup := api.Group("/ai-settings", middleware.Protected(cfg.JWTSecret))
	aiGroup.Get("/", aiSettingsHandler.List)
	aiGroup.Get("/:channelType/:channelId", aiSettingsHandler.GetByChannel)
	aiGroup.Put("/:channelType/:channelId", aiSettingsHandler.Upsert)
	aiGroup.Post("/test", aiSettingsHandler.Test)

	// AI toggle per conversation
	inboxGroup.Put("/:id/ai-bot", aiSettingsHandler.ToggleAI)

	// Bot auto-reply function for all platforms (keyword first → AI fallback)
	botAutoReplyFn := NewBotAutoReplyFunc(&BotAutoReplyDeps{
		InboxService:      inboxService,
		KnowledgeService:  knowledgeService,
		AIReplyService:    aiReplyService,
		AISettingsService: aiSettingsService,
		LineService:       lineService,
		FacebookService:   facebookService,
		MessageRepo:       messageRepo,
		Hub:               hub,
	})

	lineWebhook.SetBotAutoReply(botAutoReplyFn)
	facebookWebhook.SetBotAutoReply(botAutoReplyFn)

	// Tag routes
	tagRepo := tag.NewRepository(db)
	tagService := tag.NewService(tagRepo)
	tagHandler := tag.NewHandler(tagService)

	tagGroup := api.Group("/tags", middleware.Protected(cfg.JWTSecret))
	tagGroup.Get("/", tagHandler.List)
	tagGroup.Post("/", tagHandler.Create)
	tagGroup.Put("/:id", tagHandler.Update)
	tagGroup.Delete("/:id", tagHandler.Delete)

	// Conversation tag routes
	inboxGroup.Get("/:id/customer-info", inboxHandler.GetCustomerInfo)
	inboxGroup.Put("/:id/customer-info", inboxHandler.SaveCustomerInfo)

	inboxGroup.Get("/:id/tags", tagHandler.GetConversationTags)
	inboxGroup.Post("/:id/tags/:tagId", tagHandler.AddTagToConversation)
	inboxGroup.Delete("/:id/tags/:tagId", tagHandler.RemoveTagFromConversation)

	// Broadcast routes
	broadcastRepo := broadcast.NewRepository(db)
	broadcastService := broadcast.NewService(broadcastRepo, tagService, lineService, messageRepo, hub)
	broadcastHandler := broadcast.NewHandler(broadcastService)

	broadcastGroup := api.Group("/broadcast", middleware.Protected(cfg.JWTSecret))
	broadcastGroup.Post("/", broadcastHandler.Broadcast)
	broadcastGroup.Get("/history", broadcastHandler.ListHistory)
	broadcastGroup.Get("/quotas", broadcastHandler.GetQuotas)

	// Package routes
	pkgRepo := pkg.NewRepository(db)
	pkgService := pkg.NewService(pkgRepo)
	pkgHandler := pkg.NewHandler(pkgService)

	pkgGroup := api.Group("/packages", middleware.Protected(cfg.JWTSecret))
	pkgGroup.Get("/", pkgHandler.List)
	pkgGroup.Post("/", pkgHandler.Create)
	pkgGroup.Get("/:id", pkgHandler.Get)
	pkgGroup.Put("/:id", pkgHandler.Update)
	pkgGroup.Delete("/:id", pkgHandler.Delete)

	// Performance routes (for manager role)
	perfRepo := performance.NewRepository(db)
	perfService := performance.NewService(perfRepo)
	perfHandler := performance.NewHandler(perfService)

	perfGroup := api.Group("/performance", middleware.Protected(cfg.JWTSecret))
	perfGroup.Get("/admins", perfHandler.GetAdminPerformance)
	perfGroup.Get("/slow-responses", perfHandler.GetSlowResponses)
	perfGroup.Get("/pending-responses", perfHandler.GetPendingResponses)
	perfGroup.Post("/warnings", perfHandler.CreateWarning)
	perfGroup.Get("/history", perfHandler.GetSlowResponseHistory)
	perfGroup.Post("/history", perfHandler.LogSlowResponse)

	// Translate routes
	translateHandler := translate.NewHandler()
	api.Post("/translate", middleware.Protected(cfg.JWTSecret), translateHandler.Translate)

	// Telegram Notification routes (for owner)
	telegramNotifyHandler := telegramnotify.NewHandler(telegramNotifyService)

	telegramNotifyGroup := api.Group("/telegram-notify", middleware.Protected(cfg.JWTSecret))
	telegramNotifyGroup.Get("/settings", telegramNotifyHandler.GetSettings)
	telegramNotifyGroup.Post("/settings", telegramNotifyHandler.SaveSettings)
	telegramNotifyGroup.Delete("/settings", telegramNotifyHandler.DeleteSettings)
	telegramNotifyGroup.Post("/test", telegramNotifyHandler.TestConnection)

	// Admin Stats routes (for owner)
	adminStatsRepo := adminstats.NewRepository(db)
	adminStatsService := adminstats.NewService(adminStatsRepo)
	adminStatsHandler := adminstats.NewHandler(adminStatsService)

	adminStatsGroup := api.Group("/admin-stats", middleware.Protected(cfg.JWTSecret))
	adminStatsGroup.Get("/", adminStatsHandler.GetAdminStats)
	adminStatsGroup.Get("/daily", adminStatsHandler.GetAdminDailyStats)
	adminStatsGroup.Get("/hourly", adminStatsHandler.GetAdminHourlyStats)

	// Product routes
	productRepo := product.NewRepository(db)
	productService := product.NewService(productRepo)
	productHandler := product.NewHandler(productService)

	productGroup := api.Group("/products", middleware.Protected(cfg.JWTSecret))
	productGroup.Get("/", productHandler.List)
	productGroup.Post("/", productHandler.Create)
	productGroup.Get("/:id", productHandler.Get)
	productGroup.Put("/:id", productHandler.Update)
	productGroup.Delete("/:id", productHandler.Delete)

	// Company Info routes
	companyInfoRepo := companyinfo.NewRepository(db)
	companyInfoService := companyinfo.NewService(companyInfoRepo)
	companyInfoHandler := companyinfo.NewHandler(companyInfoService)

	companyInfoGroup := api.Group("/company-info", middleware.Protected(cfg.JWTSecret))
	companyInfoGroup.Get("/", companyInfoHandler.Get)
	companyInfoGroup.Put("/", companyInfoHandler.Save)

	// Document routes
	documentRepo := document.NewRepository(db)
	documentService := document.NewService(documentRepo)
	documentHandler := document.NewHandler(documentService)

	documentGroup := api.Group("/documents", middleware.Protected(cfg.JWTSecret))
	documentGroup.Get("/", documentHandler.List)
	documentGroup.Post("/", documentHandler.Create)
	documentGroup.Get("/:id", documentHandler.Get)
	documentGroup.Put("/:id/status", documentHandler.UpdateStatus)
	documentGroup.Delete("/:id", documentHandler.Delete)

	// Booking routes
	bookingRepo := booking.NewRepository(db)
	bookingService := booking.NewService(bookingRepo, cfg)
	bookingHandler := booking.NewHandler(bookingService)

	// Public free-slots endpoint (no auth - for bot/external use)
	api.Get("/public/free-slots", bookingHandler.GetPublicFreeSlots)

	// Google OAuth callback (public - no auth required, must be before protected group)
	api.Get("/google/callback", bookingHandler.OAuthCallback)

	// Google OAuth routes (protected)
	googleGroup := api.Group("/google", middleware.Protected(cfg.JWTSecret))
	googleGroup.Get("/auth-url", bookingHandler.GetAuthURL)
	googleGroup.Get("/status", bookingHandler.GetConnectionStatus)
	googleGroup.Delete("/disconnect", bookingHandler.Disconnect)

	// Booking CRUD routes
	bookingGroup := api.Group("/bookings", middleware.Protected(cfg.JWTSecret))
	bookingGroup.Get("/calendar-events", bookingHandler.GetCalendarEvents)
	bookingGroup.Get("/free-slots", bookingHandler.GetFreeSlots)
	bookingGroup.Get("/", bookingHandler.ListBookings)
	bookingGroup.Post("/", bookingHandler.CreateBooking)
	bookingGroup.Get("/:id", bookingHandler.GetBooking)
	bookingGroup.Put("/:id/cancel", bookingHandler.CancelBooking)

	// Follow-up Flow routes
	followUpRepo := followup.NewRepository(db)
	followUpService := followup.NewService(followUpRepo, lineService, messageRepo, hub)
	followUpHandler := followup.NewHandler(followUpService)

	followUpGroup := api.Group("/follow-up-flows", middleware.Protected(cfg.JWTSecret))
	followUpGroup.Get("/", followUpHandler.ListFlows)
	followUpGroup.Post("/", followUpHandler.CreateFlow)
	followUpGroup.Put("/:id", followUpHandler.UpdateFlow)
	followUpGroup.Delete("/:id", followUpHandler.DeleteFlow)

	// Payment status per conversation
	inboxGroup.Get("/:id/payment-status", followUpHandler.GetPaymentStatus)
	inboxGroup.Put("/:id/payment-status", followUpHandler.SetPaymentStatus)

	// Greeting message routes
	greetingRepo := greeting.NewRepository(db)
	greetingNodeRepo := greeting.NewNodeRepository(db)
	greetingService := greeting.NewService(greetingRepo, greetingNodeRepo, lineService, messageRepo, hub)
	greetingService.SetTelegramNotifyService(telegramNotifyService)
	greetingService.SetAIKnowledgeService(aiKnowledgeService, cfg.OpenAIAPIKey)
	greetingService.SetBookingService(bookingService)
	greetingHandler := greeting.NewHandler(greetingService)

	greetingGroup := api.Group("/greeting-messages", middleware.Protected(cfg.JWTSecret))
	greetingGroup.Get("/", greetingHandler.List)
	greetingGroup.Post("/", greetingHandler.Create)
	greetingGroup.Put("/:id", greetingHandler.Update)
	greetingGroup.Delete("/:id", greetingHandler.Delete)
	greetingGroup.Post("/:id/clone", greetingHandler.Clone)

	// Flow node routes
	greetingGroup.Get("/:id/nodes", greetingHandler.ListNodes)
	greetingGroup.Post("/:id/nodes", greetingHandler.CreateNode)
	greetingGroup.Put("/:id/nodes/:nodeId", greetingHandler.UpdateNode)
	greetingGroup.Delete("/:id/nodes/:nodeId", greetingHandler.DeleteNode)

	// Background worker for follow-up push messages
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("Follow-up worker stopped")
				return
			case <-ticker.C:
				followUpService.ProcessPendingPushes()
			}
		}
	}()

	// =============================================
	// Clinic Module Routes
	// =============================================

	// Patient routes
	patientRepo := patient.NewRepository(db)
	patientService := patient.NewService(patientRepo)
	patientHandler := patient.NewHandler(patientService)

	patientGroup := api.Group("/patients", middleware.Protected(cfg.JWTSecret))
	patientGroup.Get("/", patientHandler.List)
	patientGroup.Post("/", patientHandler.Create)
	patientGroup.Get("/:id", patientHandler.Get)
	patientGroup.Put("/:id", patientHandler.Update)
	patientGroup.Delete("/:id", patientHandler.Delete)
	patientGroup.Post("/:id/conversations/:conversationId", patientHandler.LinkConversation)
	patientGroup.Delete("/:id/conversations/:conversationId", patientHandler.UnlinkConversation)

	// Patient lookup by conversation (used in chat panel)
	inboxGroup.Get("/:id/patient", patientHandler.GetByConversation)

	// Clinic (Branch) routes
	clinicRepo := clinic.NewRepository(db)
	clinicService := clinic.NewService(clinicRepo)
	clinicHandler := clinic.NewHandler(clinicService)

	clinicGroup := api.Group("/clinics", middleware.Protected(cfg.JWTSecret))
	clinicGroup.Get("/", clinicHandler.List)
	clinicGroup.Post("/", clinicHandler.Create)
	clinicGroup.Get("/:id", clinicHandler.Get)
	clinicGroup.Put("/:id", clinicHandler.Update)
	clinicGroup.Delete("/:id", clinicHandler.Delete)
	clinicGroup.Get("/:id/doctors", clinicHandler.ListDoctors)
	clinicGroup.Post("/:id/doctors/:doctorId", clinicHandler.AddDoctor)
	clinicGroup.Delete("/:id/doctors/:doctorId", clinicHandler.RemoveDoctor)
	clinicGroup.Get("/:id/patients", clinicHandler.ListPatients)
	clinicGroup.Post("/:id/patients/:patientId", clinicHandler.AddPatient)
	clinicGroup.Delete("/:id/patients/:patientId", clinicHandler.RemovePatient)

	// Doctor routes
	doctorRepo := doctor.NewRepository(db)
	doctorService := doctor.NewService(doctorRepo)
	doctorHandler := doctor.NewHandler(doctorService)

	doctorGroup := api.Group("/doctors", middleware.Protected(cfg.JWTSecret))
	doctorGroup.Get("/", doctorHandler.List)
	doctorGroup.Post("/", doctorHandler.Create)
	doctorGroup.Get("/:id", doctorHandler.Get)
	doctorGroup.Put("/:id", doctorHandler.Update)
	doctorGroup.Delete("/:id", doctorHandler.Delete)

	// Clinic Service routes
	clinicServiceRepo := clinicservice.NewRepository(db)
	clinicServiceSvc := clinicservice.NewService(clinicServiceRepo)
	clinicServiceHandler := clinicservice.NewHandler(clinicServiceSvc)

	clinicServiceGroup := api.Group("/clinic-services", middleware.Protected(cfg.JWTSecret))
	clinicServiceGroup.Get("/", clinicServiceHandler.List)
	clinicServiceGroup.Post("/", clinicServiceHandler.Create)
	clinicServiceGroup.Get("/:id", clinicServiceHandler.Get)
	clinicServiceGroup.Put("/:id", clinicServiceHandler.Update)
	clinicServiceGroup.Delete("/:id", clinicServiceHandler.Delete)

	// Examination Room routes
	examinationRoomRepo := examinationroom.NewRepository(db)
	examinationRoomSvc := examinationroom.NewService(examinationRoomRepo)
	examinationRoomHandler := examinationroom.NewHandler(examinationRoomSvc)

	examinationRoomGroup := api.Group("/examination-rooms", middleware.Protected(cfg.JWTSecret))
	examinationRoomGroup.Get("/", examinationRoomHandler.List)
	examinationRoomGroup.Post("/", examinationRoomHandler.Create)
	examinationRoomGroup.Get("/:id", examinationRoomHandler.Get)
	examinationRoomGroup.Put("/:id", examinationRoomHandler.Update)
	examinationRoomGroup.Delete("/:id", examinationRoomHandler.Delete)

	// Appointment routes
	appointmentRepo := appointment.NewRepository(db)
	appointmentService := appointment.NewService(appointmentRepo)
	appointmentStatsService := appointment.NewStatsService(db)
	appointmentHandler := appointment.NewHandlerWithStats(appointmentService, appointmentStatsService)

	// Wire appointment notification service (Google Calendar + LINE Flex confirm/reject)
	appointmentNotifySvc := appointment.NewNotificationService(db, bookingService, lineService, messageRepo, hub)
	appointmentService.SetNotificationService(appointmentNotifySvc)
	greetingService.SetAppointmentService(appointmentService)

	appointmentGroup := api.Group("/appointments", middleware.Protected(cfg.JWTSecret))
	appointmentGroup.Get("/", appointmentHandler.List)
	appointmentGroup.Post("/", appointmentHandler.Create)
	appointmentGroup.Get("/today-stats", appointmentHandler.GetTodayStats)
	appointmentGroup.Get("/dashboard-stats", appointmentHandler.GetDashboardStats)
	appointmentGroup.Get("/dashboard-stats-by-clinic", appointmentHandler.GetDashboardStatsByClinic)
	appointmentGroup.Get("/:id", appointmentHandler.Get)
	appointmentGroup.Put("/:id", appointmentHandler.Update)
	appointmentGroup.Put("/:id/status", appointmentHandler.UpdateStatus)
	appointmentGroup.Delete("/:id", appointmentHandler.Delete)

	// Treatment routes
	treatmentRepo := treatment.NewRepository(db)
	treatmentService := treatment.NewService(treatmentRepo)
	billingService := treatment.NewBillingService(db)
	treatmentHandler := treatment.NewHandlerWithBilling(treatmentService, billingService)

	treatmentGroup := api.Group("/treatments", middleware.Protected(cfg.JWTSecret))
	treatmentGroup.Get("/", treatmentHandler.ListByPatient)
	treatmentGroup.Post("/", treatmentHandler.Create)
	treatmentGroup.Get("/:id", treatmentHandler.Get)
	treatmentGroup.Put("/:id", treatmentHandler.Update)
	treatmentGroup.Delete("/:id", treatmentHandler.Delete)
	treatmentGroup.Get("/:id/images", treatmentHandler.ListImages)
	treatmentGroup.Post("/:id/images", treatmentHandler.AddImage)
	treatmentGroup.Delete("/:id/images/:imageId", treatmentHandler.DeleteImage)
	treatmentGroup.Post("/:id/invoice", treatmentHandler.GenerateInvoice)

	// Medication routes
	medicationRepo := medication.NewRepository(db)
	medicationService := medication.NewService(medicationRepo)
	medicationHandler := medication.NewHandler(medicationService)

	medicationGroup := api.Group("/medications", middleware.Protected(cfg.JWTSecret))
	medicationGroup.Get("/", medicationHandler.ListMedications)
	medicationGroup.Post("/", medicationHandler.CreateMedication)
	medicationGroup.Get("/low-stock", medicationHandler.ListLowStock)
	medicationGroup.Get("/:id", medicationHandler.GetMedication)
	medicationGroup.Put("/:id", medicationHandler.UpdateMedication)
	medicationGroup.Delete("/:id", medicationHandler.DeleteMedication)
	medicationGroup.Post("/:id/adjust-stock", medicationHandler.AdjustStock)

	// Prescription routes
	prescriptionGroup := api.Group("/prescriptions", middleware.Protected(cfg.JWTSecret))
	prescriptionGroup.Get("/", medicationHandler.ListPrescriptionsByPatient)
	prescriptionGroup.Post("/", medicationHandler.CreatePrescription)
	prescriptionGroup.Get("/:id", medicationHandler.GetPrescription)
	prescriptionGroup.Post("/:id/dispense", medicationHandler.DispensePrescription)

	// Appointment reminder background worker
	appointmentReminderService := appointment.NewReminderService(db, lineService, messageRepo, hub)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("Appointment reminder worker stopped")
				return
			case <-ticker.C:
				appointmentReminderService.ProcessReminders()
			}
		}
	}()

	// =============================================
	// Spa & Massage Module Routes
	// =============================================

	// Spa Branch routes
	spaBranchRepo := spabranch.NewRepository(db)
	spaBranchSvc := spabranch.NewService(spaBranchRepo)
	spaBranchHandler := spabranch.NewHandler(spaBranchSvc)

	spaBranchGroup := api.Group("/spa-branches", middleware.Protected(cfg.JWTSecret))
	spaBranchGroup.Get("/", spaBranchHandler.List)
	spaBranchGroup.Post("/", spaBranchHandler.Create)
	spaBranchGroup.Get("/:id", spaBranchHandler.Get)
	spaBranchGroup.Put("/:id", spaBranchHandler.Update)
	spaBranchGroup.Delete("/:id", spaBranchHandler.Delete)

	// Therapist routes
	therapistRepo := therapist.NewRepository(db)
	therapistService := therapist.NewService(therapistRepo)
	therapistHandler := therapist.NewHandler(therapistService)

	therapistGroup := api.Group("/therapists", middleware.Protected(cfg.JWTSecret))
	therapistGroup.Get("/", therapistHandler.List)
	therapistGroup.Post("/", therapistHandler.Create)
	therapistGroup.Get("/:id", therapistHandler.Get)
	therapistGroup.Put("/:id", therapistHandler.Update)
	therapistGroup.Delete("/:id", therapistHandler.Delete)
	therapistGroup.Get("/:id/schedules", therapistHandler.GetSchedules)
	therapistGroup.Post("/:id/schedules", therapistHandler.SetSchedule)

	// Spa Service routes
	spaServiceRepo := spaservice.NewRepository(db)
	spaServiceSvc := spaservice.NewService(spaServiceRepo)
	spaServiceHandler := spaservice.NewHandler(spaServiceSvc)

	spaServiceGroup := api.Group("/spa-services", middleware.Protected(cfg.JWTSecret))
	spaServiceGroup.Get("/", spaServiceHandler.List)
	spaServiceGroup.Post("/", spaServiceHandler.Create)
	spaServiceGroup.Get("/:id", spaServiceHandler.Get)
	spaServiceGroup.Put("/:id", spaServiceHandler.Update)
	spaServiceGroup.Delete("/:id", spaServiceHandler.Delete)

	// Spa Room routes
	spaRoomRepo := sparoom.NewRepository(db)
	spaRoomSvc := sparoom.NewService(spaRoomRepo)
	spaRoomHandler := sparoom.NewHandler(spaRoomSvc)

	spaRoomGroup := api.Group("/spa-rooms", middleware.Protected(cfg.JWTSecret))
	spaRoomGroup.Get("/", spaRoomHandler.List)
	spaRoomGroup.Post("/", spaRoomHandler.Create)
	spaRoomGroup.Get("/:id", spaRoomHandler.Get)
	spaRoomGroup.Put("/:id", spaRoomHandler.Update)
	spaRoomGroup.Delete("/:id", spaRoomHandler.Delete)

	// Spa Booking routes
	spaBookingRepo := spabooking.NewRepository(db)
	spaBookingSvc := spabooking.NewService(spaBookingRepo)
	spaBookingHandler := spabooking.NewHandler(spaBookingSvc)
	greetingService.SetSpaBookingService(spaBookingSvc)

	// Set LINE webhook appointment action handler (confirm/reject from patient)
	// Tries appointment first, then spa booking if not found
	lineWebhook.SetAppointmentAction(func(tenantID, recordID, action string) error {
		if err := appointmentService.UpdateStatus(tenantID, recordID, action); err == nil {
			return nil
		}
		return spaBookingSvc.UpdateStatus(tenantID, recordID, action)
	})

	spaBookingGroup := api.Group("/spa-bookings", middleware.Protected(cfg.JWTSecret))
	spaBookingGroup.Get("/", spaBookingHandler.List)
	spaBookingGroup.Post("/", spaBookingHandler.Create)
	spaBookingGroup.Get("/today-stats", spaBookingHandler.GetTodayStats)
	spaBookingGroup.Get("/dashboard", spaBookingHandler.GetDashboardStats)
	spaBookingGroup.Get("/:id", spaBookingHandler.Get)
	spaBookingGroup.Put("/:id", spaBookingHandler.Update)
	spaBookingGroup.Put("/:id/status", spaBookingHandler.UpdateStatus)
	spaBookingGroup.Delete("/:id", spaBookingHandler.Delete)

	// Spa Billing routes
	spaBillingRepo := spabilling.NewRepository(db)
	spaBillingSvc := spabilling.NewService(spaBillingRepo)
	spaBillingHandler := spabilling.NewHandler(spaBillingSvc)

	spaBillingGroup := api.Group("/spa-billing", middleware.Protected(cfg.JWTSecret))
	spaBillingGroup.Get("/", spaBillingHandler.List)
	spaBillingGroup.Post("/", spaBillingHandler.Create)
	spaBillingGroup.Get("/:id", spaBillingHandler.Get)
	spaBillingGroup.Post("/:id/pay", spaBillingHandler.Pay)

	// Spa Membership routes
	spaMembershipRepo := spamembership.NewRepository(db)
	spaMembershipSvc := spamembership.NewService(spaMembershipRepo)
	spaMembershipHandler := spamembership.NewHandler(spaMembershipSvc)

	spaMembershipGroup := api.Group("/spa-memberships", middleware.Protected(cfg.JWTSecret))
	spaMembershipGroup.Get("/", spaMembershipHandler.ListMemberships)
	spaMembershipGroup.Post("/", spaMembershipHandler.CreateMembership)
	spaMembershipGroup.Get("/:id", spaMembershipHandler.GetMembership)
	spaMembershipGroup.Put("/:id", spaMembershipHandler.UpdateMembership)
	spaMembershipGroup.Delete("/:id", spaMembershipHandler.DeleteMembership)

	// Spa Member Package routes
	spaPackageGroup := api.Group("/spa-packages", middleware.Protected(cfg.JWTSecret))
	spaPackageGroup.Get("/", spaMembershipHandler.ListPackages)
	spaPackageGroup.Post("/", spaMembershipHandler.CreatePackage)
	spaPackageGroup.Get("/:id", spaMembershipHandler.GetPackage)
	spaPackageGroup.Post("/:id/use", spaMembershipHandler.UsePackage)
	spaPackageGroup.Get("/:id/usage", spaMembershipHandler.ListUsage)

	// Spa Review routes
	spaReviewRepo := spareview.NewRepository(db)
	spaReviewSvc := spareview.NewService(spaReviewRepo)
	spaReviewHandler := spareview.NewHandler(spaReviewSvc)

	spaReviewGroup := api.Group("/spa-reviews", middleware.Protected(cfg.JWTSecret))
	spaReviewGroup.Get("/", spaReviewHandler.List)
	spaReviewGroup.Post("/", spaReviewHandler.Create)
	spaReviewGroup.Get("/stats", spaReviewHandler.GetStats)

	// =============================================
	// ERP Module Routes (Phase 1: Finance & Payments)
	// =============================================

	// Finance Category routes
	finCatRepo := financecategory.NewRepository(db)
	finCatService := financecategory.NewService(finCatRepo)
	finCatHandler := financecategory.NewHandler(finCatService)

	finCatGroup := api.Group("/finance-categories", middleware.Protected(cfg.JWTSecret))
	finCatGroup.Get("/", finCatHandler.List)
	finCatGroup.Post("/", finCatHandler.Create)
	finCatGroup.Get("/:id", finCatHandler.Get)
	finCatGroup.Put("/:id", finCatHandler.Update)
	finCatGroup.Delete("/:id", finCatHandler.Delete)

	// Bank Account routes
	bankAccRepo := bankaccount.NewRepository(db)
	bankAccService := bankaccount.NewService(bankAccRepo)
	bankAccHandler := bankaccount.NewHandler(bankAccService)

	bankAccGroup := api.Group("/bank-accounts", middleware.Protected(cfg.JWTSecret))
	bankAccGroup.Get("/", bankAccHandler.List)
	bankAccGroup.Post("/", bankAccHandler.Create)
	bankAccGroup.Get("/:id", bankAccHandler.Get)
	bankAccGroup.Put("/:id", bankAccHandler.Update)
	bankAccGroup.Delete("/:id", bankAccHandler.Delete)

	// Finance Transaction routes (income & expense)
	finRepo := finance.NewRepository(db)
	finService := finance.NewService(finRepo)
	finHandler := finance.NewHandler(finService)

	finGroup := api.Group("/finance", middleware.Protected(cfg.JWTSecret))
	finGroup.Get("/", finHandler.List)
	finGroup.Post("/", finHandler.Create)
	finGroup.Get("/summary", finHandler.GetSummary)
	finGroup.Get("/dashboard", finHandler.GetDashboard)
	finGroup.Get("/:id", finHandler.Get)
	finGroup.Put("/:id", finHandler.Update)
	finGroup.Delete("/:id", finHandler.Delete)

	// Payment routes
	paymentRepo := payment.NewRepository(db)
	paymentService := payment.NewService(paymentRepo)
	paymentHandler := payment.NewHandler(paymentService)

	paymentGroup := api.Group("/payments", middleware.Protected(cfg.JWTSecret))
	paymentGroup.Get("/", paymentHandler.List)
	paymentGroup.Post("/", paymentHandler.Create)
	paymentGroup.Get("/settlement", paymentHandler.GetDailySettlement)
	paymentGroup.Post("/settlement/close", paymentHandler.CloseSettlement)
	paymentGroup.Get("/:id", paymentHandler.Get)

	// =============================================
	// ERP Module Routes (Phase 2: Inventory & Stock)
	// =============================================

	// Inventory Category routes
	invRepo := inventory.NewRepository(db)
	invService := inventory.NewService(invRepo)
	invHandler := inventory.NewHandler(invService)

	invCatGroup := api.Group("/inventory-categories", middleware.Protected(cfg.JWTSecret))
	invCatGroup.Get("/", invHandler.ListCategories)
	invCatGroup.Post("/", invHandler.CreateCategory)
	invCatGroup.Get("/:id", invHandler.GetCategory)
	invCatGroup.Put("/:id", invHandler.UpdateCategory)
	invCatGroup.Delete("/:id", invHandler.DeleteCategory)

	// Inventory Item routes
	invItemGroup := api.Group("/inventory", middleware.Protected(cfg.JWTSecret))
	invItemGroup.Get("/", invHandler.ListItems)
	invItemGroup.Post("/", invHandler.CreateItem)
	invItemGroup.Get("/dashboard", invHandler.GetDashboard)
	invItemGroup.Get("/:id", invHandler.GetItem)
	invItemGroup.Put("/:id", invHandler.UpdateItem)
	invItemGroup.Delete("/:id", invHandler.DeleteItem)

	// Stock Movement routes
	smRepo := stockmovement.NewRepository(db)
	smService := stockmovement.NewService(smRepo)
	smHandler := stockmovement.NewHandler(smService)

	smGroup := api.Group("/stock-movements", middleware.Protected(cfg.JWTSecret))
	smGroup.Get("/", smHandler.List)
	smGroup.Post("/", smHandler.Create)
	smGroup.Get("/:id", smHandler.Get)

	// Stock Count routes
	scRepo := stockcount.NewRepository(db)
	scService := stockcount.NewService(scRepo)
	scHandler := stockcount.NewHandler(scService)

	scGroup := api.Group("/stock-counts", middleware.Protected(cfg.JWTSecret))
	scGroup.Get("/", scHandler.List)
	scGroup.Post("/", scHandler.Create)
	scGroup.Get("/:id", scHandler.Get)
	scGroup.Post("/:id/complete", scHandler.Complete)

	// =============================================
	// ERP Module Routes (Phase 4: CRM)
	// =============================================

	// CRM Customer routes
	custRepo := customer.NewRepository(db)
	custService := customer.NewService(custRepo)
	custHandler := customer.NewHandler(custService)

	custSegGroup := api.Group("/crm-segments", middleware.Protected(cfg.JWTSecret))
	custSegGroup.Get("/", custHandler.ListSegments)
	custSegGroup.Post("/", custHandler.CreateSegment)
	custSegGroup.Get("/:id", custHandler.GetSegment)
	custSegGroup.Put("/:id", custHandler.UpdateSegment)
	custSegGroup.Delete("/:id", custHandler.DeleteSegment)

	custGroup := api.Group("/crm-customers", middleware.Protected(cfg.JWTSecret))
	custGroup.Get("/", custHandler.List)
	custGroup.Post("/", custHandler.Create)
	custGroup.Get("/dashboard", custHandler.GetDashboard)
	custGroup.Get("/:id", custHandler.Get)
	custGroup.Put("/:id", custHandler.Update)
	custGroup.Delete("/:id", custHandler.Delete)
	custGroup.Post("/:id/tag", custHandler.AddTag)
	custGroup.Delete("/:id/tag", custHandler.RemoveTag)

	actGroup := api.Group("/crm-activities", middleware.Protected(cfg.JWTSecret))
	actGroup.Get("/", custHandler.ListActivities)
	actGroup.Post("/", custHandler.CreateActivity)

	// Loyalty routes
	loyaltyRepo := loyalty.NewRepository(db)
	loyaltyService := loyalty.NewService(loyaltyRepo)
	loyaltyHandler := loyalty.NewHandler(loyaltyService)

	tierGroup := api.Group("/crm-tiers", middleware.Protected(cfg.JWTSecret))
	tierGroup.Get("/", loyaltyHandler.ListTiers)
	tierGroup.Post("/", loyaltyHandler.CreateTier)
	tierGroup.Get("/:id", loyaltyHandler.GetTier)
	tierGroup.Put("/:id", loyaltyHandler.UpdateTier)
	tierGroup.Delete("/:id", loyaltyHandler.DeleteTier)

	loyaltyGroup := api.Group("/crm-loyalty", middleware.Protected(cfg.JWTSecret))
	loyaltyGroup.Get("/", loyaltyHandler.ListTransactions)
	loyaltyGroup.Post("/earn", loyaltyHandler.EarnPoints)
	loyaltyGroup.Post("/redeem", loyaltyHandler.RedeemPoints)
	loyaltyGroup.Post("/adjust", loyaltyHandler.AdjustPoints)

	// =============================================
	// Course Bundle & Doctor Fee Routes
	// =============================================

	cbRepo := coursebundle.NewRepository(db)
	cbService := coursebundle.NewService(cbRepo)
	cbHandler := coursebundle.NewHandler(cbService)

	bundleGroup := api.Group("/course-bundles", middleware.Protected(cfg.JWTSecret))
	bundleGroup.Get("/", cbHandler.ListBundles)
	bundleGroup.Post("/", cbHandler.CreateBundle)
	bundleGroup.Get("/:id", cbHandler.GetBundle)
	bundleGroup.Put("/:id", cbHandler.UpdateBundle)
	bundleGroup.Delete("/:id", cbHandler.DeleteBundle)

	purchaseGroup := api.Group("/course-purchases", middleware.Protected(cfg.JWTSecret))
	purchaseGroup.Get("/", cbHandler.ListPurchases)
	purchaseGroup.Post("/", cbHandler.CreatePurchase)
	purchaseGroup.Get("/:id", cbHandler.GetPurchase)
	purchaseGroup.Post("/:id/use", cbHandler.UseCourse)

	usageGroup := api.Group("/course-usage-logs", middleware.Protected(cfg.JWTSecret))
	usageGroup.Get("/", cbHandler.ListUsageLogs)

	feeGroup := api.Group("/doctor-fees", middleware.Protected(cfg.JWTSecret))
	feeGroup.Get("/summary", cbHandler.GetDoctorFeeSummary)

	// =============================================
	// Car Showroom & Service Center Routes
	// =============================================

	showroomRepo := showroom.NewRepository(db)
	showroomService := showroom.NewService(showroomRepo)
	showroomHandler := showroom.NewHandler(showroomService)

	showroomGroup := api.Group("/showrooms", middleware.Protected(cfg.JWTSecret))
	showroomGroup.Get("/", showroomHandler.List)
	showroomGroup.Post("/", showroomHandler.Create)
	showroomGroup.Get("/:id", showroomHandler.Get)
	showroomGroup.Put("/:id", showroomHandler.Update)
	showroomGroup.Delete("/:id", showroomHandler.Delete)

	carRepo := car.NewRepository(db)
	carService := car.NewService(carRepo)
	carHandler := car.NewHandler(carService)

	carGroup := api.Group("/cars", middleware.Protected(cfg.JWTSecret))
	carGroup.Get("/", carHandler.List)
	carGroup.Post("/", carHandler.Create)
	carGroup.Get("/:id", carHandler.Get)
	carGroup.Put("/:id", carHandler.Update)
	carGroup.Delete("/:id", carHandler.Delete)
	carGroup.Put("/:id/status", carHandler.UpdateStatus)

	carPartRepo := carpart.NewRepository(db)
	carPartService := carpart.NewService(carPartRepo)
	carPartHandler := carpart.NewHandler(carPartService)

	carPartGroup := api.Group("/car-parts", middleware.Protected(cfg.JWTSecret))
	carPartGroup.Get("/", carPartHandler.List)
	carPartGroup.Post("/", carPartHandler.Create)
	carPartGroup.Get("/:id", carPartHandler.Get)
	carPartGroup.Put("/:id", carPartHandler.Update)
	carPartGroup.Delete("/:id", carPartHandler.Delete)
	carPartGroup.Post("/:id/adjust-stock", carPartHandler.AdjustStock)

	carCustRepo := carcustomer.NewRepository(db)
	carCustService := carcustomer.NewService(carCustRepo)
	carCustHandler := carcustomer.NewHandler(carCustService)

	carCustGroup := api.Group("/car-customers", middleware.Protected(cfg.JWTSecret))
	carCustGroup.Get("/", carCustHandler.List)
	carCustGroup.Post("/", carCustHandler.Create)
	carCustGroup.Get("/:id", carCustHandler.Get)
	carCustGroup.Put("/:id", carCustHandler.Update)
	carCustGroup.Delete("/:id", carCustHandler.Delete)

	carBookRepo := carbooking.NewRepository(db)
	carBookService := carbooking.NewService(carBookRepo)
	carBookHandler := carbooking.NewHandler(carBookService)

	carBookGroup := api.Group("/car-bookings", middleware.Protected(cfg.JWTSecret))
	carBookGroup.Get("/", carBookHandler.ListBookings)
	carBookGroup.Post("/", carBookHandler.CreateBooking)
	carBookGroup.Get("/:id", carBookHandler.GetBooking)
	carBookGroup.Put("/:id/status", carBookHandler.UpdateBookingStatus)

	serviceJobGroup := api.Group("/service-jobs", middleware.Protected(cfg.JWTSecret))
	serviceJobGroup.Get("/", carBookHandler.ListJobs)
	serviceJobGroup.Post("/", carBookHandler.CreateJob)
	serviceJobGroup.Get("/:id", carBookHandler.GetJob)
	serviceJobGroup.Put("/:id/status", carBookHandler.UpdateJobStatus)
	serviceJobGroup.Post("/:id/items", carBookHandler.AddJobItem)
	serviceJobGroup.Delete("/:id/items/:itemId", carBookHandler.DeleteJobItem)

	carDashGroup := api.Group("/car-dashboard", middleware.Protected(cfg.JWTSecret))
	carDashGroup.Get("/", carBookHandler.GetDashboard)

	// =============================================
	// EMR / OPD Paperless System Routes
	// =============================================

	// Allergy Alerts
	alertRepo := allergyalert.NewRepository(db)
	alertService := allergyalert.NewService(alertRepo)
	alertHandler := allergyalert.NewHandler(alertService)

	alertGroup := api.Group("/patients/:patientId/alerts", middleware.Protected(cfg.JWTSecret))
	alertGroup.Get("/", alertHandler.List)
	alertGroup.Post("/", alertHandler.Create)
	alertGroup.Put("/:alertId", alertHandler.Update)
	alertGroup.Delete("/:alertId", alertHandler.Delete)

	// OPD Visits
	opdRepo := opdvisit.NewRepository(db)
	opdService := opdvisit.NewService(opdRepo)
	opdHandler := opdvisit.NewHandler(opdService)

	opdGroup := api.Group("/opd-visits", middleware.Protected(cfg.JWTSecret))
	opdGroup.Get("/", opdHandler.List)
	opdGroup.Post("/", opdHandler.Create)
	opdGroup.Get("/:id", opdHandler.Get)
	opdGroup.Put("/:id", opdHandler.Update)
	opdGroup.Delete("/:id", opdHandler.Delete)
	opdGroup.Put("/:id/status", opdHandler.UpdateStatus)
	opdGroup.Post("/:id/complete", opdHandler.Complete)
	opdGroup.Get("/:id/services", opdHandler.ListServiceItems)
	opdGroup.Post("/:id/services", opdHandler.AddServiceItem)
	opdGroup.Delete("/:id/services/:itemId", opdHandler.DeleteServiceItem)

	// Patient Timeline
	timelineGroup := api.Group("/patients/:patientId/timeline", middleware.Protected(cfg.JWTSecret))
	timelineGroup.Get("/", opdHandler.Timeline)

	// Lab Results (nested under OPD visits)
	labRepo := labreport.NewRepository(db)
	labService := labreport.NewService(labRepo)
	labHandler := labreport.NewHandler(labService)

	labGroup := api.Group("/opd-visits/:id/labs", middleware.Protected(cfg.JWTSecret))
	labGroup.Get("/", labHandler.ListByVisit)
	labGroup.Post("/", labHandler.Create)
	labGroup.Put("/:labId", labHandler.Update)
	labGroup.Delete("/:labId", labHandler.Delete)

	// Face Charts (nested under OPD visits)
	fcRepo := facechart.NewRepository(db)
	fcService := facechart.NewService(fcRepo)
	fcHandler := facechart.NewHandler(fcService)

	fcGroup := api.Group("/opd-visits/:id/face-charts", middleware.Protected(cfg.JWTSecret))
	fcGroup.Get("/", fcHandler.ListByVisit)
	fcGroup.Post("/", fcHandler.Create)
	fcGroup.Put("/:chartId", fcHandler.Update)
	fcGroup.Delete("/:chartId", fcHandler.Delete)

	// Medical Certificates
	mcRepo := medcertificate.NewRepository(db)
	if err := mcRepo.EnsureTable(); err != nil {
		log.Printf("[WARN] medcertificate table: %v", err)
	}
	mcService := medcertificate.NewService(mcRepo)
	mcHandler := medcertificate.NewHandler(mcService)

	mcGroup := api.Group("/medical-certificates", middleware.Protected(cfg.JWTSecret))
	mcGroup.Get("/", mcHandler.List)
	mcGroup.Post("/", mcHandler.Create)
	mcGroup.Get("/:id", mcHandler.Get)
	mcGroup.Delete("/:id", mcHandler.Delete)

	// Referrals
	refRepo := referral.NewRepository(db)
	if err := refRepo.EnsureTable(); err != nil {
		log.Printf("[WARN] referrals table: %v", err)
	}
	refService := referral.NewService(refRepo)
	refHandler := referral.NewHandler(refService)

	refGroup := api.Group("/referrals", middleware.Protected(cfg.JWTSecret))
	refGroup.Get("/", refHandler.List)
	refGroup.Post("/", refHandler.Create)
	refGroup.Get("/:id", refHandler.Get)
	refGroup.Delete("/:id", refHandler.Delete)

	// Consent Forms
	cfRepo := consentform.NewRepository(db)
	if err := cfRepo.EnsureTable(); err != nil {
		log.Printf("[WARN] consent_forms table: %v", err)
	}
	cfService := consentform.NewService(cfRepo)
	cfHandler := consentform.NewHandler(cfService)

	cfGroup := api.Group("/consent-forms", middleware.Protected(cfg.JWTSecret))
	cfGroup.Get("/", cfHandler.List)
	cfGroup.Post("/", cfHandler.Create)
	cfGroup.Get("/:id", cfHandler.Get)
	cfGroup.Delete("/:id", cfHandler.Delete)

	// WebSocket
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws", websocket.New(func(c *websocket.Conn) {
		realtime.HandleWebSocket(c, hub, cfg.JWTSecret)
	}))

	return &RouteServices{
		LineService:       lineService,
		KnowledgeService:  knowledgeService,
		InboxService:      inboxService,
		AIReplyService:    aiReplyService,
		AISettingsService: aiSettingsService,
		FollowUpService:   followUpService,
		GreetingService:   greetingService,
	}
}
