# LINE Chat Hub API

Go Fiber backend for multi-LINE OA chat management.

## Requirements

- Go 1.21+
- PostgreSQL 14+
- Redis 7+

## Setup

1. Copy environment file:
```bash
cp .env.example .env
```

2. Update `.env` with your configuration

3. Create database:
```bash
createdb chat
```

4. Run migrations:
```bash
psql -d chat -f migrations/001_users.sql
psql -d chat -f migrations/002_tenants.sql
psql -d chat -f migrations/003_line_accounts.sql
psql -d chat -f migrations/004_conversations.sql
psql -d chat -f migrations/005_messages.sql
```

5. Install dependencies:
```bash
go mod download
```

6. Run server:
```bash
go run cmd/server/main.go
```

## API Endpoints

### Auth
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login
- `GET /api/auth/me` - Get current user

### LINE Channels
- `GET /api/channels/line` - List LINE accounts
- `POST /api/channels/line` - Add LINE account
- `GET /api/channels/line/:id` - Get LINE account
- `PUT /api/channels/line/:id` - Update LINE account
- `DELETE /api/channels/line/:id` - Delete LINE account
- `GET /api/channels/line/:id/webhook` - Get webhook URL

### Inbox
- `GET /api/inbox` - List conversations
- `GET /api/inbox/:id` - Get conversation
- `PUT /api/inbox/:id/status` - Update conversation status
- `POST /api/inbox/:id/read` - Mark as read

### Messages
- `GET /api/inbox/:id/messages` - List messages
- `POST /api/inbox/:id/messages` - Send message

### Webhook
- `POST /webhook/line/:accountId` - LINE webhook endpoint

### WebSocket
- `GET /ws?token=<jwt>` - WebSocket connection

## LINE Setup

1. Create a LINE Official Account at [LINE Developers Console](https://developers.line.biz/)
2. Create a Messaging API channel
3. Get Channel ID, Channel Secret, and Channel Access Token
4. Add LINE account in the dashboard
5. Set webhook URL to: `https://your-domain.com/webhook/line/<account-id>`

## Docker

Build and run:
```bash
docker build -t chat-api .
docker run -p 3001:3001 --env-file .env chat-api
```
