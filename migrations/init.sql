-- =============================================
-- Complete Database Schema for NookChat
-- Combined from all migrations
-- =============================================

-- Create tenants table first
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    plan VARCHAR(50) DEFAULT 'free',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role VARCHAR(50) DEFAULT 'owner',
    allowed_channels TEXT[] DEFAULT '{}',
    package_id UUID,
    package_expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_tenant_id ON users(tenant_id);
CREATE INDEX IF NOT EXISTS idx_users_package_id ON users(package_id);

-- Create packages table
CREATE TABLE IF NOT EXISTS packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    duration_days INTEGER NOT NULL DEFAULT 30,
    max_line_accounts INTEGER NOT NULL DEFAULT 0,
    max_whatsapp_accounts INTEGER NOT NULL DEFAULT 0,
    max_facebook_pages INTEGER NOT NULL DEFAULT 0,
    max_telegram_accounts INTEGER NOT NULL DEFAULT 0,
    max_instagram_accounts INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_packages_tenant_id ON packages(tenant_id);

-- Add foreign key for users.package_id
ALTER TABLE users ADD CONSTRAINT fk_users_package FOREIGN KEY (package_id) REFERENCES packages(id) ON DELETE SET NULL;

-- Create line_accounts table
CREATE TABLE IF NOT EXISTS line_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    channel_id VARCHAR(255) NOT NULL,
    channel_secret VARCHAR(255) NOT NULL,
    access_token TEXT NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_line_accounts_tenant_id ON line_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_line_accounts_user_id ON line_accounts(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_line_accounts_channel_id ON line_accounts(channel_id);

-- Create whatsapp_accounts table
CREATE TABLE IF NOT EXISTS whatsapp_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    phone_number_id VARCHAR(255) NOT NULL,
    business_account_id VARCHAR(255) NOT NULL,
    access_token TEXT NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_whatsapp_accounts_tenant_id ON whatsapp_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_whatsapp_accounts_user_id ON whatsapp_accounts(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_whatsapp_accounts_phone_number_id ON whatsapp_accounts(phone_number_id);

-- Create wasender_accounts table
CREATE TABLE IF NOT EXISTS wasender_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    api_key TEXT NOT NULL,
    webhook_secret TEXT,
    session_id VARCHAR(255),
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wasender_accounts_tenant_id ON wasender_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_wasender_accounts_user_id ON wasender_accounts(user_id);

-- Create waha_accounts table (WhatsApp HTTP API)
CREATE TABLE IF NOT EXISTS waha_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    session_name VARCHAR(255) NOT NULL UNIQUE,
    phone_number VARCHAR(50),
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_waha_accounts_tenant_id ON waha_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_waha_accounts_user_id ON waha_accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_waha_accounts_session_name ON waha_accounts(session_name);

-- Create tiktok_shop_accounts table
CREATE TABLE IF NOT EXISTS tiktok_shop_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    app_key VARCHAR(255) NOT NULL,
    app_secret TEXT NOT NULL,
    access_token TEXT,
    refresh_token TEXT,
    shop_id VARCHAR(255),
    shop_cipher VARCHAR(255),
    shop_name VARCHAR(255),
    token_expires_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tiktok_shop_accounts_tenant_id ON tiktok_shop_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tiktok_shop_accounts_user_id ON tiktok_shop_accounts(user_id);

-- Create facebook_pages table
CREATE TABLE IF NOT EXISTS facebook_pages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    page_id VARCHAR(255) NOT NULL,
    page_name VARCHAR(255),
    page_access_token TEXT NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, page_id)
);

CREATE INDEX IF NOT EXISTS idx_facebook_pages_tenant_id ON facebook_pages(tenant_id);
CREATE INDEX IF NOT EXISTS idx_facebook_pages_user_id ON facebook_pages(user_id);
CREATE INDEX IF NOT EXISTS idx_facebook_pages_page_id ON facebook_pages(page_id);

-- Create instagram_accounts table
CREATE TABLE IF NOT EXISTS instagram_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    name VARCHAR(255) NOT NULL,
    instagram_account_id VARCHAR(255) NOT NULL UNIQUE,
    username VARCHAR(255),
    access_token TEXT NOT NULL,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_instagram_accounts_tenant_id ON instagram_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_instagram_accounts_user_id ON instagram_accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_instagram_accounts_instagram_account_id ON instagram_accounts(instagram_account_id);

-- Create telegram_accounts table
CREATE TABLE IF NOT EXISTS telegram_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    owner_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    user_id_tg BIGINT NOT NULL,
    username VARCHAR(255),
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    session_data BYTEA,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_telegram_accounts_tenant_id ON telegram_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_telegram_accounts_user_id ON telegram_accounts(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_telegram_accounts_phone ON telegram_accounts(phone);
CREATE UNIQUE INDEX IF NOT EXISTS idx_telegram_accounts_user_id_tg ON telegram_accounts(user_id_tg);

-- Create conversations table
CREATE TABLE IF NOT EXISTS conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    line_account_id UUID REFERENCES line_accounts(id) ON DELETE CASCADE,
    whatsapp_account_id UUID REFERENCES whatsapp_accounts(id) ON DELETE CASCADE,
    wasender_account_id UUID REFERENCES wasender_accounts(id) ON DELETE SET NULL,
    waha_account_id UUID REFERENCES waha_accounts(id) ON DELETE SET NULL,
    tiktok_shop_account_id UUID REFERENCES tiktok_shop_accounts(id) ON DELETE SET NULL,
    facebook_page_id UUID REFERENCES facebook_pages(id) ON DELETE SET NULL,
    instagram_account_id UUID REFERENCES instagram_accounts(id) ON DELETE SET NULL,
    telegram_account_id UUID REFERENCES telegram_accounts(id) ON DELETE SET NULL,
    platform VARCHAR(50) DEFAULT 'line',
    customer_id VARCHAR(255) NOT NULL,
    customer_name VARCHAR(255) NOT NULL,
    customer_avatar TEXT,
    last_message TEXT,
    last_message_at TIMESTAMP WITH TIME ZONE,
    unread_count INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'open',
    is_group BOOLEAN DEFAULT FALSE,
    group_id VARCHAR(255),
    chat_id BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_conversations_tenant_id ON conversations(tenant_id);
CREATE INDEX IF NOT EXISTS idx_conversations_line_account_id ON conversations(line_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_whatsapp_account_id ON conversations(whatsapp_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_wasender_account_id ON conversations(wasender_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_waha_account_id ON conversations(waha_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_tiktok_shop_account_id ON conversations(tiktok_shop_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_facebook_page_id ON conversations(facebook_page_id);
CREATE INDEX IF NOT EXISTS idx_conversations_instagram_account_id ON conversations(instagram_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_telegram_account_id ON conversations(telegram_account_id);
CREATE INDEX IF NOT EXISTS idx_conversations_customer_id ON conversations(customer_id);
CREATE INDEX IF NOT EXISTS idx_conversations_status ON conversations(status);
CREATE INDEX IF NOT EXISTS idx_conversations_is_group ON conversations(is_group);
CREATE INDEX IF NOT EXISTS idx_conversations_group_id ON conversations(group_id);

-- Create messages table
CREATE TABLE IF NOT EXISTS messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    sender VARCHAR(50) NOT NULL,
    sender_name VARCHAR(255),
    sender_avatar TEXT,
    status VARCHAR(50) DEFAULT 'sent',
    metadata JSONB,
    image_url TEXT,
    sticker_url TEXT,
    external_id VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);
CREATE INDEX IF NOT EXISTS idx_messages_image_url ON messages(image_url) WHERE image_url IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_external_id ON messages(external_id) WHERE external_id IS NOT NULL;

-- Create quick_replies table
CREATE TABLE IF NOT EXISTS quick_replies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    line_account_id UUID NOT NULL REFERENCES line_accounts(id) ON DELETE CASCADE,
    title VARCHAR(100) NOT NULL,
    content TEXT NOT NULL,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_quick_replies_line_account ON quick_replies(line_account_id);

-- Create admins table (sub-users under a tenant)
CREATE TABLE IF NOT EXISTS admins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    password TEXT NOT NULL,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'admin',
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, email)
);

CREATE INDEX IF NOT EXISTS idx_admins_tenant_id ON admins(tenant_id);
CREATE INDEX IF NOT EXISTS idx_admins_email ON admins(email);

-- Create admin_channel_assignments table
CREATE TABLE IF NOT EXISTS admin_channel_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    channel_type VARCHAR(50) NOT NULL,
    channel_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(admin_id, channel_type, channel_id)
);

CREATE INDEX IF NOT EXISTS idx_admin_channel_assignments_admin_id ON admin_channel_assignments(admin_id);
CREATE INDEX IF NOT EXISTS idx_admin_channel_assignments_channel ON admin_channel_assignments(channel_type, channel_id);

-- Create tags table
CREATE TABLE IF NOT EXISTS tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    color VARCHAR(20) DEFAULT '#6366f1',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, name)
);

CREATE INDEX IF NOT EXISTS idx_tags_tenant_id ON tags(tenant_id);

-- Create conversation_tags table (many-to-many)
CREATE TABLE IF NOT EXISTS conversation_tags (
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY(conversation_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_conversation_tags_tag_id ON conversation_tags(tag_id);

-- Create broadcast_history table
CREATE TABLE IF NOT EXISTS broadcast_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    line_account_id UUID NOT NULL REFERENCES line_accounts(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    message TEXT,
    message_type VARCHAR(20) DEFAULT 'text',
    flex_json TEXT,
    image_url TEXT,
    total_users INT DEFAULT 0,
    success_count INT DEFAULT 0,
    failed_count INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_broadcast_history_tenant_id ON broadcast_history(tenant_id);
CREATE INDEX IF NOT EXISTS idx_broadcast_history_line_account_id ON broadcast_history(line_account_id);
CREATE INDEX IF NOT EXISTS idx_broadcast_history_created_at ON broadcast_history(created_at DESC);

-- Add bot_enabled column to conversations
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS bot_enabled BOOLEAN DEFAULT false;

-- Create bot_knowledge table
CREATE TABLE IF NOT EXISTS bot_knowledge (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    keywords TEXT[] NOT NULL DEFAULT '{}',
    answer_text TEXT NOT NULL DEFAULT '',
    answer_image_url TEXT,
    is_active BOOLEAN DEFAULT true,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Add channel_id and channel_type to bot_knowledge for per-account knowledge
ALTER TABLE bot_knowledge ADD COLUMN IF NOT EXISTS channel_id VARCHAR(255) DEFAULT '';
ALTER TABLE bot_knowledge ADD COLUMN IF NOT EXISTS channel_type VARCHAR(50) DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_bot_knowledge_tenant_id ON bot_knowledge(tenant_id);
CREATE INDEX IF NOT EXISTS idx_bot_knowledge_is_active ON bot_knowledge(tenant_id, is_active);
CREATE INDEX IF NOT EXISTS idx_bot_knowledge_channel ON bot_knowledge(tenant_id, channel_type, channel_id);

-- AI Auto-Reply settings per channel
CREATE TABLE IF NOT EXISTS ai_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    channel_type VARCHAR(50) NOT NULL DEFAULT '',
    channel_id VARCHAR(255) NOT NULL DEFAULT '',
    enabled BOOLEAN DEFAULT false,
    system_prompt TEXT DEFAULT '',
    model VARCHAR(50) DEFAULT 'gpt-4o-mini',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, channel_type, channel_id)
);

CREATE INDEX IF NOT EXISTS idx_ai_settings_tenant_id ON ai_settings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ai_settings_channel ON ai_settings(tenant_id, channel_type, channel_id);

-- Add ai_auto_reply_enabled column to conversations (per-conversation AI toggle)
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS ai_auto_reply_enabled BOOLEAN DEFAULT false;

-- AI Knowledge Files (uploaded PDF/DOCX for bot learning)
CREATE TABLE IF NOT EXISTS ai_knowledge_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    file_name VARCHAR(500) NOT NULL,
    file_url TEXT NOT NULL DEFAULT '',
    file_type VARCHAR(50) NOT NULL DEFAULT '',
    file_size BIGINT NOT NULL DEFAULT 0,
    content TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ai_knowledge_files_tenant ON ai_knowledge_files(tenant_id);

-- Custom name for conversations (user-defined name, original from LINE/FB stays in customer_name)
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS custom_name VARCHAR(255) DEFAULT '';

-- Follow-up Flow management (push message to unpaid customers)
CREATE TABLE IF NOT EXISTS follow_up_flows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    line_account_id UUID NOT NULL REFERENCES line_accounts(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    message_text TEXT NOT NULL DEFAULT '',
    image_url TEXT DEFAULT '',
    max_pushes INTEGER NOT NULL DEFAULT 3,
    interval_minutes INTEGER NOT NULL DEFAULT 60,
    allowed_start_hour INTEGER NOT NULL DEFAULT 9,
    allowed_end_hour INTEGER NOT NULL DEFAULT 21,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_follow_up_flows_tenant_id ON follow_up_flows(tenant_id);
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_line_account ON follow_up_flows(line_account_id);

CREATE TABLE IF NOT EXISTS conversation_follow_ups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    flow_id UUID NOT NULL REFERENCES follow_up_flows(id) ON DELETE CASCADE,
    payment_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    push_count INTEGER NOT NULL DEFAULT 0,
    last_pushed_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(conversation_id, flow_id)
);

CREATE INDEX IF NOT EXISTS idx_conversation_follow_ups_conv ON conversation_follow_ups(conversation_id);
CREATE INDEX IF NOT EXISTS idx_conversation_follow_ups_flow ON conversation_follow_ups(flow_id);
CREATE INDEX IF NOT EXISTS idx_conversation_follow_ups_active ON conversation_follow_ups(is_active, payment_status);

-- Greeting messages for LINE (auto-reply on first message)
CREATE TABLE IF NOT EXISTS greeting_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    line_account_id UUID NOT NULL REFERENCES line_accounts(id) ON DELETE CASCADE,
    message_text TEXT NOT NULL DEFAULT '',
    image_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_greeting_messages_tenant_id ON greeting_messages(tenant_id);
CREATE INDEX IF NOT EXISTS idx_greeting_messages_line_account ON greeting_messages(line_account_id);

-- Add cooldown_minutes to greeting_messages
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS cooldown_minutes INTEGER DEFAULT 0;

-- Greeting flow nodes
CREATE TABLE IF NOT EXISTS greeting_flow_nodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    greeting_id UUID NOT NULL REFERENCES greeting_messages(id) ON DELETE CASCADE,
    parent_node_id UUID REFERENCES greeting_flow_nodes(id) ON DELETE CASCADE,
    trigger_text TEXT DEFAULT '',
    go_to_node_id TEXT,
    node_type VARCHAR(50) DEFAULT 'text',
    message_text TEXT DEFAULT '',
    image_url TEXT DEFAULT '',
    quick_replies JSONB DEFAULT '[]',
    imagemap_data JSONB DEFAULT '{}',
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_greeting_flow_nodes_greeting ON greeting_flow_nodes(greeting_id);
CREATE INDEX IF NOT EXISTS idx_greeting_flow_nodes_parent ON greeting_flow_nodes(parent_node_id);

-- Add go_to_node_id column if table already exists but column doesn't
ALTER TABLE greeting_flow_nodes ADD COLUMN IF NOT EXISTS go_to_node_id TEXT;

-- Greeting flow sessions
CREATE TABLE IF NOT EXISTS greeting_flow_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL UNIQUE,
    current_node_id UUID,
    greeting_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_greeting_flow_sessions_conv ON greeting_flow_sessions(conversation_id);

-- Telegram notification settings
CREATE TABLE IF NOT EXISTS telegram_notification_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE REFERENCES tenants(id) ON DELETE CASCADE,
    bot_token TEXT NOT NULL DEFAULT '',
    chat_id TEXT NOT NULL DEFAULT '',
    is_enabled BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_telegram_notification_settings_tenant ON telegram_notification_settings(tenant_id);

-- Admin OTP table
CREATE TABLE IF NOT EXISTS admin_otp (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id UUID NOT NULL,
    otp_code VARCHAR(10) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_used BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_otp_admin ON admin_otp(admin_id);

-- Create view for tiktokshop_accounts (alias)
CREATE OR REPLACE VIEW tiktokshop_accounts AS SELECT * FROM tiktok_shop_accounts;

-- Products/Services table
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(12,2) NOT NULL DEFAULT 0,
    unit VARCHAR(50) DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_tenant_id ON products(tenant_id);

-- Company info (per tenant)
CREATE TABLE IF NOT EXISTS company_info (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL UNIQUE REFERENCES tenants(id) ON DELETE CASCADE,
    company_name VARCHAR(255) DEFAULT '',
    address TEXT DEFAULT '',
    tax_id VARCHAR(50) DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    email VARCHAR(255) DEFAULT '',
    logo_url TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_company_info_tenant_id ON company_info(tenant_id);

-- Documents table (quotation, invoice, receipt)
CREATE TABLE IF NOT EXISTS documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    document_type VARCHAR(20) NOT NULL DEFAULT 'quotation',
    document_number VARCHAR(50) NOT NULL DEFAULT '',
    customer_name VARCHAR(255) DEFAULT '',
    customer_address TEXT DEFAULT '',
    customer_phone VARCHAR(50) DEFAULT '',
    customer_email VARCHAR(255) DEFAULT '',
    items JSONB DEFAULT '[]',
    subtotal DECIMAL(12,2) NOT NULL DEFAULT 0,
    vat_rate DECIMAL(5,2) NOT NULL DEFAULT 7,
    vat_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    total DECIMAL(12,2) NOT NULL DEFAULT 0,
    notes TEXT DEFAULT '',
    status VARCHAR(20) DEFAULT 'draft',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_documents_tenant_id ON documents(tenant_id);
CREATE INDEX IF NOT EXISTS idx_documents_document_type ON documents(tenant_id, document_type);
CREATE INDEX IF NOT EXISTS idx_documents_created_at ON documents(created_at DESC);

-- Google Calendar OAuth tokens per tenant
CREATE TABLE IF NOT EXISTS google_calendar_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    google_email VARCHAR(255),
    access_token TEXT NOT NULL,
    refresh_token TEXT NOT NULL,
    token_expiry TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_google_cal_tokens_tenant ON google_calendar_tokens(tenant_id);

-- Bookings table
CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    conversation_id UUID,
    google_event_id VARCHAR(255),
    title VARCHAR(500) NOT NULL,
    description TEXT DEFAULT '',
    customer_name VARCHAR(255) DEFAULT '',
    customer_phone VARCHAR(100) DEFAULT '',
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    channel_type VARCHAR(50) DEFAULT '',
    channel_name VARCHAR(255) DEFAULT '',
    status VARCHAR(50) DEFAULT 'confirmed',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_bookings_tenant ON bookings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_bookings_start ON bookings(start_time);
CREATE INDEX IF NOT EXISTS idx_bookings_conversation ON bookings(conversation_id);
