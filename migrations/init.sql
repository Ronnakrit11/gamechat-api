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

-- Add WhatsApp / Telegram support to follow-up flows
ALTER TABLE follow_up_flows ALTER COLUMN line_account_id DROP NOT NULL;
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS channel_type VARCHAR(50) NOT NULL DEFAULT 'line';
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS whatsapp_account_id UUID REFERENCES whatsapp_accounts(id) ON DELETE CASCADE;
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS telegram_account_id UUID REFERENCES telegram_accounts(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_whatsapp_account ON follow_up_flows(whatsapp_account_id);
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_telegram_account ON follow_up_flows(telegram_account_id);

ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS waha_account_id UUID REFERENCES waha_accounts(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_waha_account ON follow_up_flows(waha_account_id);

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
    channel_type VARCHAR(50) NOT NULL DEFAULT 'line',
    line_account_id UUID REFERENCES line_accounts(id) ON DELETE CASCADE,
    facebook_page_id UUID REFERENCES facebook_pages(id) ON DELETE SET NULL,
    message_text TEXT NOT NULL DEFAULT '',
    image_url TEXT DEFAULT '',
    quick_replies TEXT DEFAULT '[]',
    is_active BOOLEAN DEFAULT true,
    cooldown_minutes INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_greeting_messages_tenant_id ON greeting_messages(tenant_id);
CREATE INDEX IF NOT EXISTS idx_greeting_messages_line_account ON greeting_messages(line_account_id);
CREATE INDEX IF NOT EXISTS idx_greeting_messages_facebook_page ON greeting_messages(facebook_page_id);

-- Add WhatsApp / Telegram support to greeting messages
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS whatsapp_account_id UUID REFERENCES whatsapp_accounts(id) ON DELETE SET NULL;
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS telegram_account_id UUID REFERENCES telegram_accounts(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_greeting_messages_whatsapp_account ON greeting_messages(whatsapp_account_id);
CREATE INDEX IF NOT EXISTS idx_greeting_messages_telegram_account ON greeting_messages(telegram_account_id);

-- WAHA (QR-scan WhatsApp) is a distinct account table but the same "whatsapp" channel/platform
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS waha_account_id UUID REFERENCES waha_accounts(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_greeting_messages_waha_account ON greeting_messages(waha_account_id);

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

-- =============================================
-- Clinic Module Tables
-- =============================================

-- Doctors table
CREATE TABLE IF NOT EXISTS doctors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    license_number VARCHAR(100) DEFAULT '',
    specialty VARCHAR(255) DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    email VARCHAR(255) DEFAULT '',
    avatar_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_doctors_tenant ON doctors(tenant_id);

-- Patients table
CREATE TABLE IF NOT EXISTS patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    id_card VARCHAR(20) DEFAULT '',
    date_of_birth DATE,
    gender VARCHAR(10) DEFAULT '',
    blood_type VARCHAR(5) DEFAULT '',
    address TEXT DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    email VARCHAR(255) DEFAULT '',
    allergies TEXT DEFAULT '',
    chronic_diseases TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    hn_number VARCHAR(50) DEFAULT '',
    emergency_contact VARCHAR(255) DEFAULT '',
    emergency_phone VARCHAR(50) DEFAULT '',
    occupation VARCHAR(255) DEFAULT '',
    nationality VARCHAR(100) DEFAULT '',
    religion VARCHAR(100) DEFAULT '',
    marital_status VARCHAR(50) DEFAULT '',
    past_medical_history TEXT DEFAULT '',
    past_surgical_history TEXT DEFAULT '',
    family_history TEXT DEFAULT '',
    social_history TEXT DEFAULT '',
    current_medications TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_patients_tenant ON patients(tenant_id);
CREATE INDEX IF NOT EXISTS idx_patients_name ON patients(tenant_id, first_name, last_name);
CREATE INDEX IF NOT EXISTS idx_patients_phone ON patients(tenant_id, phone);
CREATE INDEX IF NOT EXISTS idx_patients_id_card ON patients(tenant_id, id_card);
CREATE INDEX IF NOT EXISTS idx_patients_hn ON patients(tenant_id, hn_number);

-- Patient-Conversation link (many-to-many)
CREATE TABLE IF NOT EXISTS patient_conversations (
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY(patient_id, conversation_id)
);
CREATE INDEX IF NOT EXISTS idx_patient_conversations_conv ON patient_conversations(conversation_id);

-- Clinic services / procedures
CREATE TABLE IF NOT EXISTS clinic_services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    category VARCHAR(100) DEFAULT '',
    price DECIMAL(12,2) NOT NULL DEFAULT 0,
    duration_minutes INTEGER NOT NULL DEFAULT 30,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_clinic_services_tenant ON clinic_services(tenant_id);

-- Appointments (extends booking concept)
CREATE TABLE IF NOT EXISTS appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id UUID REFERENCES patients(id) ON DELETE SET NULL,
    doctor_id UUID REFERENCES doctors(id) ON DELETE SET NULL,
    service_id UUID REFERENCES clinic_services(id) ON DELETE SET NULL,
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    booking_id UUID REFERENCES bookings(id) ON DELETE SET NULL,
    appointment_date DATE NOT NULL,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    room VARCHAR(100) DEFAULT '',
    status VARCHAR(50) DEFAULT 'scheduled',
    notes TEXT DEFAULT '',
    is_walkin BOOLEAN DEFAULT false,
    queue_number INTEGER DEFAULT 0,
    reminder_sent_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_appointments_tenant ON appointments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_appointments_patient ON appointments(patient_id);
CREATE INDEX IF NOT EXISTS idx_appointments_doctor ON appointments(doctor_id);
CREATE INDEX IF NOT EXISTS idx_appointments_date ON appointments(tenant_id, appointment_date);
CREATE INDEX IF NOT EXISTS idx_appointments_status ON appointments(tenant_id, status);

-- Treatment records
CREATE TABLE IF NOT EXISTS treatment_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    doctor_id UUID REFERENCES doctors(id) ON DELETE SET NULL,
    appointment_id UUID REFERENCES appointments(id) ON DELETE SET NULL,
    chief_complaint TEXT DEFAULT '',
    present_illness TEXT DEFAULT '',
    vital_bp VARCHAR(20) DEFAULT '',
    vital_hr INTEGER DEFAULT 0,
    vital_temp DECIMAL(4,1) DEFAULT 0,
    vital_rr INTEGER DEFAULT 0,
    vital_weight DECIMAL(5,1) DEFAULT 0,
    vital_height DECIMAL(5,1) DEFAULT 0,
    diagnosis TEXT DEFAULT '',
    icd10_code VARCHAR(20) DEFAULT '',
    treatment_plan TEXT DEFAULT '',
    procedures_done TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_treatment_records_tenant ON treatment_records(tenant_id);
CREATE INDEX IF NOT EXISTS idx_treatment_records_patient ON treatment_records(patient_id);
CREATE INDEX IF NOT EXISTS idx_treatment_records_doctor ON treatment_records(doctor_id);
CREATE INDEX IF NOT EXISTS idx_treatment_records_created ON treatment_records(created_at DESC);

-- Treatment images (before/after photos)
CREATE TABLE IF NOT EXISTS treatment_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_record_id UUID NOT NULL REFERENCES treatment_records(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    image_type VARCHAR(20) DEFAULT 'other',
    caption TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_treatment_images_record ON treatment_images(treatment_record_id);

-- Medications (drug inventory)
CREATE TABLE IF NOT EXISTS medications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    generic_name VARCHAR(255) DEFAULT '',
    unit VARCHAR(50) DEFAULT '',
    price DECIMAL(12,2) NOT NULL DEFAULT 0,
    stock INTEGER NOT NULL DEFAULT 0,
    min_stock INTEGER NOT NULL DEFAULT 10,
    description TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_medications_tenant ON medications(tenant_id);

-- Prescriptions
CREATE TABLE IF NOT EXISTS prescriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    treatment_record_id UUID NOT NULL REFERENCES treatment_records(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    doctor_id UUID REFERENCES doctors(id) ON DELETE SET NULL,
    status VARCHAR(20) DEFAULT 'pending',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_prescriptions_tenant ON prescriptions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_prescriptions_treatment ON prescriptions(treatment_record_id);
CREATE INDEX IF NOT EXISTS idx_prescriptions_patient ON prescriptions(patient_id);

-- Prescription items
CREATE TABLE IF NOT EXISTS prescription_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prescription_id UUID NOT NULL REFERENCES prescriptions(id) ON DELETE CASCADE,
    medication_id UUID NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
    dosage VARCHAR(255) DEFAULT '',
    frequency VARCHAR(255) DEFAULT '',
    duration VARCHAR(100) DEFAULT '',
    quantity INTEGER NOT NULL DEFAULT 0,
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_prescription_items_prescription ON prescription_items(prescription_id);

-- =============================================
-- Spa & Massage Module Tables
-- =============================================

-- Therapists (spa staff)
CREATE TABLE IF NOT EXISTS therapists (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    nickname VARCHAR(100) DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    email VARCHAR(255) DEFAULT '',
    avatar_url TEXT DEFAULT '',
    specialties TEXT[] DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_therapists_tenant ON therapists(tenant_id);

-- Therapist schedules (weekly availability)
CREATE TABLE IF NOT EXISTS therapist_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    therapist_id UUID NOT NULL REFERENCES therapists(id) ON DELETE CASCADE,
    day_of_week INTEGER NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    is_available BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_therapist_schedules_therapist ON therapist_schedules(therapist_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_therapist_schedules_unique ON therapist_schedules(therapist_id, day_of_week);

-- Spa services (massage/treatment types)
CREATE TABLE IF NOT EXISTS spa_services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    category VARCHAR(100) DEFAULT '',
    price DECIMAL(12,2) NOT NULL DEFAULT 0,
    duration_minutes INTEGER NOT NULL DEFAULT 60,
    image_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_services_tenant ON spa_services(tenant_id);

-- Spa rooms
CREATE TABLE IF NOT EXISTS spa_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    room_type VARCHAR(50) DEFAULT 'single',
    capacity INTEGER NOT NULL DEFAULT 1,
    status VARCHAR(50) DEFAULT 'available',
    notes TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_rooms_tenant ON spa_rooms(tenant_id);

-- Spa bookings
CREATE TABLE IF NOT EXISTS spa_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    customer_name VARCHAR(255) NOT NULL DEFAULT '',
    customer_phone VARCHAR(100) DEFAULT '',
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    service_id UUID REFERENCES spa_services(id) ON DELETE SET NULL,
    therapist_id UUID REFERENCES therapists(id) ON DELETE SET NULL,
    room_id UUID REFERENCES spa_rooms(id) ON DELETE SET NULL,
    booking_date DATE NOT NULL,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(50) DEFAULT 'booked',
    notes TEXT DEFAULT '',
    is_walkin BOOLEAN DEFAULT false,
    queue_number INTEGER DEFAULT 0,
    google_event_id VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_bookings_tenant ON spa_bookings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_spa_bookings_date ON spa_bookings(tenant_id, booking_date);
CREATE INDEX IF NOT EXISTS idx_spa_bookings_therapist ON spa_bookings(therapist_id);
CREATE INDEX IF NOT EXISTS idx_spa_bookings_room ON spa_bookings(room_id);
CREATE INDEX IF NOT EXISTS idx_spa_bookings_conversation ON spa_bookings(conversation_id);
CREATE INDEX IF NOT EXISTS idx_spa_bookings_status ON spa_bookings(tenant_id, status);

-- Spa billing
CREATE TABLE IF NOT EXISTS spa_billing (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    booking_id UUID REFERENCES spa_bookings(id) ON DELETE SET NULL,
    customer_name VARCHAR(255) DEFAULT '',
    receipt_number VARCHAR(50) NOT NULL DEFAULT '',
    subtotal DECIMAL(12,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    discount_note VARCHAR(255) DEFAULT '',
    vat_rate DECIMAL(5,2) NOT NULL DEFAULT 7,
    vat_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    total DECIMAL(12,2) NOT NULL DEFAULT 0,
    payment_method VARCHAR(50) DEFAULT 'cash',
    status VARCHAR(20) DEFAULT 'unpaid',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_billing_tenant ON spa_billing(tenant_id);
CREATE INDEX IF NOT EXISTS idx_spa_billing_booking ON spa_billing(booking_id);

-- Spa billing items
CREATE TABLE IF NOT EXISTS spa_billing_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    billing_id UUID NOT NULL REFERENCES spa_billing(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    quantity DECIMAL(10,2) NOT NULL DEFAULT 1,
    unit_price DECIMAL(12,2) NOT NULL DEFAULT 0,
    total DECIMAL(12,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_billing_items_billing ON spa_billing_items(billing_id);

-- Spa memberships (tiers)
CREATE TABLE IF NOT EXISTS spa_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    tier VARCHAR(50) DEFAULT 'normal',
    discount_percent DECIMAL(5,2) NOT NULL DEFAULT 0,
    description TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_memberships_tenant ON spa_memberships(tenant_id);

-- Spa member packages (purchased by customers)
CREATE TABLE IF NOT EXISTS spa_member_packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    customer_name VARCHAR(255) NOT NULL DEFAULT '',
    customer_phone VARCHAR(100) DEFAULT '',
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    membership_id UUID REFERENCES spa_memberships(id) ON DELETE SET NULL,
    package_name VARCHAR(255) NOT NULL DEFAULT '',
    package_type VARCHAR(50) DEFAULT 'credits',
    total_credits DECIMAL(12,2) NOT NULL DEFAULT 0,
    used_credits DECIMAL(12,2) NOT NULL DEFAULT 0,
    remaining_credits DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_sessions INTEGER NOT NULL DEFAULT 0,
    used_sessions INTEGER NOT NULL DEFAULT 0,
    remaining_sessions INTEGER NOT NULL DEFAULT 0,
    price DECIMAL(12,2) NOT NULL DEFAULT 0,
    expires_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_member_packages_tenant ON spa_member_packages(tenant_id);
CREATE INDEX IF NOT EXISTS idx_spa_member_packages_conversation ON spa_member_packages(conversation_id);

-- Spa package usage history
CREATE TABLE IF NOT EXISTS spa_package_usage (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id UUID NOT NULL REFERENCES spa_member_packages(id) ON DELETE CASCADE,
    booking_id UUID REFERENCES spa_bookings(id) ON DELETE SET NULL,
    amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    sessions_used INTEGER NOT NULL DEFAULT 0,
    note TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_package_usage_package ON spa_package_usage(package_id);

-- Spa reviews
CREATE TABLE IF NOT EXISTS spa_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    booking_id UUID REFERENCES spa_bookings(id) ON DELETE SET NULL,
    therapist_id UUID REFERENCES therapists(id) ON DELETE SET NULL,
    conversation_id UUID REFERENCES conversations(id) ON DELETE SET NULL,
    customer_name VARCHAR(255) DEFAULT '',
    rating INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_reviews_tenant ON spa_reviews(tenant_id);
CREATE INDEX IF NOT EXISTS idx_spa_reviews_therapist ON spa_reviews(therapist_id);

-- Spa branches (like clinics but for spa/massage)
CREATE TABLE IF NOT EXISTS spa_branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    address TEXT DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    logo_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_branches_tenant ON spa_branches(tenant_id);

-- Add branch_id to spa tables
ALTER TABLE therapists ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_therapists_branch ON therapists(branch_id);

ALTER TABLE spa_services ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_spa_services_branch ON spa_services(branch_id);

ALTER TABLE spa_rooms ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_spa_rooms_branch ON spa_rooms(branch_id);

ALTER TABLE spa_bookings ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_spa_bookings_branch ON spa_bookings(branch_id);

ALTER TABLE spa_billing ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_spa_billing_branch ON spa_billing(branch_id);

ALTER TABLE spa_member_packages ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_spa_member_packages_branch ON spa_member_packages(branch_id);

ALTER TABLE spa_reviews ADD COLUMN IF NOT EXISTS branch_id UUID REFERENCES spa_branches(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_spa_reviews_branch ON spa_reviews(branch_id);

-- Spa customer-conversation link
CREATE TABLE IF NOT EXISTS spa_customer_conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    customer_name VARCHAR(255) NOT NULL DEFAULT '',
    customer_phone VARCHAR(100) DEFAULT '',
    membership_id UUID REFERENCES spa_memberships(id) ON DELETE SET NULL,
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, conversation_id)
);
CREATE INDEX IF NOT EXISTS idx_spa_customer_conversations_tenant ON spa_customer_conversations(tenant_id);
CREATE INDEX IF NOT EXISTS idx_spa_customer_conversations_conv ON spa_customer_conversations(conversation_id);

-- =============================================
-- ERP Phase 1: Finance, Accounting & Payments
-- =============================================

-- Finance categories (for income & expense)
CREATE TABLE IF NOT EXISTS finance_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
    color VARCHAR(20) DEFAULT '#6366f1',
    icon VARCHAR(50) DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_finance_categories_tenant ON finance_categories(tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_categories_type ON finance_categories(tenant_id, type);

-- Bank accounts
CREATE TABLE IF NOT EXISTS bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    bank_name VARCHAR(255) NOT NULL DEFAULT '',
    account_number VARCHAR(100) DEFAULT '',
    account_type VARCHAR(50) DEFAULT 'savings',
    balance DECIMAL(14,2) NOT NULL DEFAULT 0,
    is_default BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_bank_accounts_tenant ON bank_accounts(tenant_id);

-- Finance transactions (income & expense records)
CREATE TABLE IF NOT EXISTS finance_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
    category_id UUID REFERENCES finance_categories(id) ON DELETE SET NULL,
    bank_account_id UUID REFERENCES bank_accounts(id) ON DELETE SET NULL,
    reference_type VARCHAR(50) DEFAULT '',
    reference_id VARCHAR(100) DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    amount DECIMAL(14,2) NOT NULL DEFAULT 0,
    transaction_date DATE NOT NULL DEFAULT CURRENT_DATE,
    payment_method VARCHAR(50) DEFAULT 'cash',
    receipt_number VARCHAR(100) DEFAULT '',
    notes TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_finance_transactions_tenant ON finance_transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_finance_transactions_type ON finance_transactions(tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_finance_transactions_date ON finance_transactions(tenant_id, transaction_date);
CREATE INDEX IF NOT EXISTS idx_finance_transactions_category ON finance_transactions(category_id);
CREATE INDEX IF NOT EXISTS idx_finance_transactions_bank ON finance_transactions(bank_account_id);
CREATE INDEX IF NOT EXISTS idx_finance_transactions_ref ON finance_transactions(reference_type, reference_id);

-- Payments (detailed payment records linked to documents/billing)
CREATE TABLE IF NOT EXISTS payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    reference_type VARCHAR(50) NOT NULL DEFAULT '',
    reference_id VARCHAR(100) NOT NULL DEFAULT '',
    customer_name VARCHAR(255) DEFAULT '',
    amount DECIMAL(14,2) NOT NULL DEFAULT 0,
    payment_method VARCHAR(50) DEFAULT 'cash',
    bank_account_id UUID REFERENCES bank_accounts(id) ON DELETE SET NULL,
    receipt_number VARCHAR(100) DEFAULT '',
    notes TEXT DEFAULT '',
    status VARCHAR(20) DEFAULT 'completed',
    payment_date TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_payments_tenant ON payments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_payments_ref ON payments(reference_type, reference_id);
CREATE INDEX IF NOT EXISTS idx_payments_date ON payments(tenant_id, payment_date);
CREATE INDEX IF NOT EXISTS idx_payments_method ON payments(tenant_id, payment_method);

-- Daily settlements
CREATE TABLE IF NOT EXISTS daily_settlements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    settlement_date DATE NOT NULL,
    cash_total DECIMAL(14,2) NOT NULL DEFAULT 0,
    transfer_total DECIMAL(14,2) NOT NULL DEFAULT 0,
    credit_card_total DECIMAL(14,2) NOT NULL DEFAULT 0,
    qr_total DECIMAL(14,2) NOT NULL DEFAULT 0,
    other_total DECIMAL(14,2) NOT NULL DEFAULT 0,
    grand_total DECIMAL(14,2) NOT NULL DEFAULT 0,
    notes TEXT DEFAULT '',
    status VARCHAR(20) DEFAULT 'open',
    closed_by VARCHAR(255) DEFAULT '',
    closed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tenant_id, settlement_date)
);
CREATE INDEX IF NOT EXISTS idx_daily_settlements_tenant ON daily_settlements(tenant_id);
CREATE INDEX IF NOT EXISTS idx_daily_settlements_date ON daily_settlements(tenant_id, settlement_date);

-- =============================================
-- ERP Phase 2: Inventory & Stock Management
-- =============================================

-- Product/Material categories
CREATE TABLE IF NOT EXISTS inventory_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    parent_id UUID REFERENCES inventory_categories(id) ON DELETE SET NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_inventory_categories_tenant ON inventory_categories(tenant_id);

-- Products / Materials
CREATE TABLE IF NOT EXISTS inventory_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    category_id UUID REFERENCES inventory_categories(id) ON DELETE SET NULL,
    sku VARCHAR(100) DEFAULT '',
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    unit VARCHAR(50) DEFAULT 'ชิ้น',
    cost_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    selling_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    current_stock DECIMAL(14,2) NOT NULL DEFAULT 0,
    min_stock DECIMAL(14,2) NOT NULL DEFAULT 0,
    max_stock DECIMAL(14,2) NOT NULL DEFAULT 0,
    location VARCHAR(255) DEFAULT '',
    barcode VARCHAR(255) DEFAULT '',
    image_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_inventory_items_tenant ON inventory_items(tenant_id);
CREATE INDEX IF NOT EXISTS idx_inventory_items_category ON inventory_items(category_id);
CREATE INDEX IF NOT EXISTS idx_inventory_items_sku ON inventory_items(tenant_id, sku);
CREATE INDEX IF NOT EXISTS idx_inventory_items_barcode ON inventory_items(tenant_id, barcode);
CREATE INDEX IF NOT EXISTS idx_inventory_items_low_stock ON inventory_items(tenant_id, current_stock, min_stock);

-- Stock Movements (in/out/adjustment)
CREATE TABLE IF NOT EXISTS stock_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES inventory_items(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('in', 'out', 'adjustment')),
    quantity DECIMAL(14,2) NOT NULL DEFAULT 0,
    unit_cost DECIMAL(14,2) NOT NULL DEFAULT 0,
    total_cost DECIMAL(14,2) NOT NULL DEFAULT 0,
    reference_type VARCHAR(50) DEFAULT '',
    reference_id VARCHAR(100) DEFAULT '',
    lot_number VARCHAR(100) DEFAULT '',
    expiry_date DATE,
    supplier VARCHAR(255) DEFAULT '',
    reason VARCHAR(255) DEFAULT '',
    notes TEXT DEFAULT '',
    stock_before DECIMAL(14,2) NOT NULL DEFAULT 0,
    stock_after DECIMAL(14,2) NOT NULL DEFAULT 0,
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_stock_movements_tenant ON stock_movements(tenant_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_item ON stock_movements(item_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_type ON stock_movements(tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_stock_movements_date ON stock_movements(tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_stock_movements_lot ON stock_movements(lot_number);
CREATE INDEX IF NOT EXISTS idx_stock_movements_ref ON stock_movements(reference_type, reference_id);

-- Stock Count (inventory check / audit)
CREATE TABLE IF NOT EXISTS stock_counts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    count_number VARCHAR(100) DEFAULT '',
    count_date DATE NOT NULL DEFAULT CURRENT_DATE,
    status VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft', 'in_progress', 'completed', 'cancelled')),
    notes TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    completed_by VARCHAR(255) DEFAULT '',
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_stock_counts_tenant ON stock_counts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_stock_counts_date ON stock_counts(tenant_id, count_date);
CREATE INDEX IF NOT EXISTS idx_stock_counts_status ON stock_counts(tenant_id, status);

-- Stock Count Items (line items for each count)
CREATE TABLE IF NOT EXISTS stock_count_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stock_count_id UUID NOT NULL REFERENCES stock_counts(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES inventory_items(id) ON DELETE CASCADE,
    system_stock DECIMAL(14,2) NOT NULL DEFAULT 0,
    actual_stock DECIMAL(14,2) NOT NULL DEFAULT 0,
    difference DECIMAL(14,2) NOT NULL DEFAULT 0,
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_stock_count_items_count ON stock_count_items(stock_count_id);
CREATE INDEX IF NOT EXISTS idx_stock_count_items_item ON stock_count_items(item_id);

-- =============================================
-- ERP Phase 4: CRM (Customer Relationship Management)
-- =============================================

CREATE TABLE IF NOT EXISTS crm_segments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    color VARCHAR(20) DEFAULT '#6366f1',
    criteria JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_crm_segments_tenant ON crm_segments(tenant_id);

CREATE TABLE IF NOT EXISTS crm_customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    code VARCHAR(50) DEFAULT '',
    first_name VARCHAR(255) NOT NULL DEFAULT '',
    last_name VARCHAR(255) DEFAULT '',
    email VARCHAR(255) DEFAULT '',
    phone VARCHAR(100) DEFAULT '',
    line_id VARCHAR(255) DEFAULT '',
    gender VARCHAR(20) DEFAULT '',
    date_of_birth DATE,
    address TEXT DEFAULT '',
    avatar_url TEXT DEFAULT '',
    segment_id UUID REFERENCES crm_segments(id) ON DELETE SET NULL,
    tags TEXT[] DEFAULT '{}',
    source VARCHAR(50) DEFAULT 'manual',
    patient_id UUID,
    spa_customer_id UUID,
    conversation_id UUID,
    loyalty_points INT NOT NULL DEFAULT 0,
    loyalty_tier VARCHAR(50) DEFAULT 'normal',
    total_spent DECIMAL(14,2) NOT NULL DEFAULT 0,
    total_visits INT NOT NULL DEFAULT 0,
    last_visit_at TIMESTAMP WITH TIME ZONE,
    first_visit_at TIMESTAMP WITH TIME ZONE,
    lifetime_value DECIMAL(14,2) NOT NULL DEFAULT 0,
    avg_order_value DECIMAL(14,2) NOT NULL DEFAULT 0,
    notes TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_crm_customers_tenant ON crm_customers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_phone ON crm_customers(tenant_id, phone);
CREATE INDEX IF NOT EXISTS idx_crm_customers_email ON crm_customers(tenant_id, email);
CREATE INDEX IF NOT EXISTS idx_crm_customers_segment ON crm_customers(segment_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_tier ON crm_customers(tenant_id, loyalty_tier);
CREATE INDEX IF NOT EXISTS idx_crm_customers_name ON crm_customers(tenant_id, first_name, last_name);
CREATE INDEX IF NOT EXISTS idx_crm_customers_line ON crm_customers(tenant_id, line_id);
CREATE INDEX IF NOT EXISTS idx_crm_customers_patient ON crm_customers(patient_id);

CREATE TABLE IF NOT EXISTS crm_activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    customer_id UUID NOT NULL REFERENCES crm_customers(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL DEFAULT 'note',
    title VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT DEFAULT '',
    reference_type VARCHAR(50) DEFAULT '',
    reference_id VARCHAR(100) DEFAULT '',
    amount DECIMAL(14,2) DEFAULT 0,
    metadata JSONB DEFAULT '{}',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_crm_activities_tenant ON crm_activities(tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_customer ON crm_activities(customer_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_type ON crm_activities(tenant_id, type);
CREATE INDEX IF NOT EXISTS idx_crm_activities_date ON crm_activities(tenant_id, created_at);

CREATE TABLE IF NOT EXISTS crm_loyalty_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    customer_id UUID NOT NULL REFERENCES crm_customers(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('earn', 'redeem', 'adjust', 'expire')),
    points INT NOT NULL DEFAULT 0,
    balance_after INT NOT NULL DEFAULT 0,
    reference_type VARCHAR(50) DEFAULT '',
    reference_id VARCHAR(100) DEFAULT '',
    description TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_crm_loyalty_tx_tenant ON crm_loyalty_transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_loyalty_tx_customer ON crm_loyalty_transactions(customer_id);
CREATE INDEX IF NOT EXISTS idx_crm_loyalty_tx_type ON crm_loyalty_transactions(tenant_id, type);

CREATE TABLE IF NOT EXISTS crm_loyalty_tiers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    min_points INT NOT NULL DEFAULT 0,
    discount_percent DECIMAL(5,2) DEFAULT 0,
    points_multiplier DECIMAL(5,2) DEFAULT 1.0,
    color VARCHAR(20) DEFAULT '#6366f1',
    benefits TEXT DEFAULT '',
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_crm_loyalty_tiers_tenant ON crm_loyalty_tiers(tenant_id);

-- =============================================
-- Course Bundle & Doctor Fee
-- =============================================

ALTER TABLE clinic_services ADD COLUMN IF NOT EXISTS doctor_fee DECIMAL(14,2) NOT NULL DEFAULT 0;
ALTER TABLE clinic_services ADD COLUMN IF NOT EXISTS doctor_fee_type VARCHAR(20) NOT NULL DEFAULT 'fixed';

CREATE TABLE IF NOT EXISTS course_bundles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    original_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    selling_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    total_sessions INT NOT NULL DEFAULT 0,
    validity_days INT NOT NULL DEFAULT 365,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_course_bundles_tenant ON course_bundles(tenant_id);

CREATE TABLE IF NOT EXISTS course_bundle_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bundle_id UUID NOT NULL REFERENCES course_bundles(id) ON DELETE CASCADE,
    service_id UUID NOT NULL REFERENCES clinic_services(id) ON DELETE CASCADE,
    sessions INT NOT NULL DEFAULT 1,
    doctor_fee_per_session DECIMAL(14,2) NOT NULL DEFAULT 0,
    doctor_fee_type VARCHAR(20) NOT NULL DEFAULT 'fixed',
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_course_bundle_items_bundle ON course_bundle_items(bundle_id);
CREATE INDEX IF NOT EXISTS idx_course_bundle_items_service ON course_bundle_items(service_id);

CREATE TABLE IF NOT EXISTS course_purchases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    bundle_id UUID NOT NULL REFERENCES course_bundles(id) ON DELETE RESTRICT,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    purchase_number VARCHAR(100) DEFAULT '',
    price_paid DECIMAL(14,2) NOT NULL DEFAULT 0,
    total_sessions INT NOT NULL DEFAULT 0,
    used_sessions INT NOT NULL DEFAULT 0,
    remaining_sessions INT NOT NULL DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'completed', 'expired', 'cancelled')),
    purchased_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    notes TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_course_purchases_tenant ON course_purchases(tenant_id);
CREATE INDEX IF NOT EXISTS idx_course_purchases_patient ON course_purchases(patient_id);
CREATE INDEX IF NOT EXISTS idx_course_purchases_bundle ON course_purchases(bundle_id);
CREATE INDEX IF NOT EXISTS idx_course_purchases_status ON course_purchases(tenant_id, status);

CREATE TABLE IF NOT EXISTS course_usage_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    purchase_id UUID NOT NULL REFERENCES course_purchases(id) ON DELETE CASCADE,
    bundle_item_id UUID NOT NULL REFERENCES course_bundle_items(id) ON DELETE CASCADE,
    service_id UUID NOT NULL REFERENCES clinic_services(id) ON DELETE CASCADE,
    doctor_id UUID REFERENCES doctors(id) ON DELETE SET NULL,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    service_name VARCHAR(255) DEFAULT '',
    doctor_name VARCHAR(255) DEFAULT '',
    doctor_fee DECIMAL(14,2) NOT NULL DEFAULT 0,
    notes TEXT DEFAULT '',
    used_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_course_usage_logs_tenant ON course_usage_logs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_course_usage_logs_purchase ON course_usage_logs(purchase_id);
CREATE INDEX IF NOT EXISTS idx_course_usage_logs_doctor ON course_usage_logs(doctor_id);
CREATE INDEX IF NOT EXISTS idx_course_usage_logs_date ON course_usage_logs(tenant_id, used_at);

-- =============================================
-- Car Showroom & Service Center
-- =============================================

CREATE TABLE IF NOT EXISTS showrooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    address TEXT DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    logo_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_showrooms_tenant ON showrooms(tenant_id);

CREATE TABLE IF NOT EXISTS cars (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    showroom_id UUID REFERENCES showrooms(id) ON DELETE SET NULL,
    brand VARCHAR(100) NOT NULL DEFAULT '',
    model VARCHAR(100) NOT NULL DEFAULT '',
    year INT NOT NULL DEFAULT 0,
    color VARCHAR(50) DEFAULT '',
    license_plate VARCHAR(50) DEFAULT '',
    vin VARCHAR(100) DEFAULT '',
    mileage INT DEFAULT 0,
    engine_size VARCHAR(50) DEFAULT '',
    fuel_type VARCHAR(30) DEFAULT '',
    transmission VARCHAR(30) DEFAULT '',
    cost_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    selling_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    status VARCHAR(30) DEFAULT 'available' CHECK (status IN ('available','reserved','sold','service','pending')),
    image_url TEXT DEFAULT '',
    description TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_cars_tenant ON cars(tenant_id);
CREATE INDEX IF NOT EXISTS idx_cars_status ON cars(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_cars_showroom ON cars(showroom_id);

CREATE TABLE IF NOT EXISTS car_parts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sku VARCHAR(100) DEFAULT '',
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) DEFAULT '',
    description TEXT DEFAULT '',
    cost_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    selling_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    current_stock DECIMAL(14,2) NOT NULL DEFAULT 0,
    min_stock DECIMAL(14,2) DEFAULT 0,
    unit VARCHAR(50) DEFAULT 'ชิ้น',
    image_url TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_car_parts_tenant ON car_parts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_car_parts_sku ON car_parts(tenant_id, sku);

CREATE TABLE IF NOT EXISTS car_customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    first_name VARCHAR(255) NOT NULL DEFAULT '',
    last_name VARCHAR(255) DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    email VARCHAR(255) DEFAULT '',
    line_id VARCHAR(100) DEFAULT '',
    address TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_car_customers_tenant ON car_customers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_car_customers_phone ON car_customers(tenant_id, phone);

CREATE TABLE IF NOT EXISTS car_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    car_id UUID NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
    customer_id UUID REFERENCES car_customers(id) ON DELETE SET NULL,
    booking_number VARCHAR(100) DEFAULT '',
    deposit DECIMAL(14,2) DEFAULT 0,
    total_price DECIMAL(14,2) DEFAULT 0,
    pickup_date TIMESTAMP WITH TIME ZONE,
    status VARCHAR(30) DEFAULT 'pending' CHECK (status IN ('pending','confirmed','completed','cancelled')),
    notes TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_car_bookings_tenant ON car_bookings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_car_bookings_car ON car_bookings(car_id);
CREATE INDEX IF NOT EXISTS idx_car_bookings_customer ON car_bookings(customer_id);
CREATE INDEX IF NOT EXISTS idx_car_bookings_status ON car_bookings(tenant_id, status);

CREATE TABLE IF NOT EXISTS service_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    car_id UUID REFERENCES cars(id) ON DELETE SET NULL,
    customer_id UUID REFERENCES car_customers(id) ON DELETE SET NULL,
    job_number VARCHAR(100) DEFAULT '',
    job_type VARCHAR(50) DEFAULT 'repair' CHECK (job_type IN ('paint_shop','repair','body_repair','detailing','inspection','other')),
    title VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT DEFAULT '',
    external_plate VARCHAR(50) DEFAULT '',
    external_brand VARCHAR(100) DEFAULT '',
    external_model VARCHAR(100) DEFAULT '',
    estimated_price DECIMAL(14,2) DEFAULT 0,
    actual_price DECIMAL(14,2) DEFAULT 0,
    status VARCHAR(30) DEFAULT 'pending' CHECK (status IN ('pending','in_progress','waiting_parts','completed','delivered','cancelled')),
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    notes TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_service_jobs_tenant ON service_jobs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_service_jobs_status ON service_jobs(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_service_jobs_car ON service_jobs(car_id);
CREATE INDEX IF NOT EXISTS idx_service_jobs_customer ON service_jobs(customer_id);

CREATE TABLE IF NOT EXISTS service_job_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES service_jobs(id) ON DELETE CASCADE,
    part_id UUID REFERENCES car_parts(id) ON DELETE SET NULL,
    part_name VARCHAR(255) DEFAULT '',
    quantity DECIMAL(14,2) NOT NULL DEFAULT 1,
    unit_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    total_price DECIMAL(14,2) NOT NULL DEFAULT 0,
    is_labor BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_service_job_items_job ON service_job_items(job_id);
CREATE INDEX IF NOT EXISTS idx_service_job_items_part ON service_job_items(part_id);

CREATE TABLE IF NOT EXISTS service_job_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES service_jobs(id) ON DELETE CASCADE,
    status VARCHAR(30) NOT NULL,
    note TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_service_job_logs_job ON service_job_logs(job_id);

-- =============================================
-- EMR / OPD Paperless System
-- =============================================

ALTER TABLE patients ADD COLUMN IF NOT EXISTS hn_number VARCHAR(50) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS emergency_contact VARCHAR(255) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS emergency_phone VARCHAR(50) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS occupation VARCHAR(255) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS nationality VARCHAR(100) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS religion VARCHAR(100) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS marital_status VARCHAR(50) DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS past_medical_history TEXT DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS past_surgical_history TEXT DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS family_history TEXT DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS social_history TEXT DEFAULT '';
ALTER TABLE patients ADD COLUMN IF NOT EXISTS current_medications TEXT DEFAULT '';

CREATE TABLE IF NOT EXISTS patient_allergy_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    alert_type VARCHAR(30) DEFAULT 'drug_allergy' CHECK (alert_type IN ('drug_allergy','food_allergy','chronic_disease','latex_allergy','other')),
    name VARCHAR(255) NOT NULL,
    severity VARCHAR(20) DEFAULT 'moderate' CHECK (severity IN ('mild','moderate','severe','critical')),
    reaction TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_patient_allergy_alerts_tenant ON patient_allergy_alerts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_patient_allergy_alerts_patient ON patient_allergy_alerts(patient_id);

CREATE TABLE IF NOT EXISTS opd_visits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    doctor_id UUID REFERENCES doctors(id) ON DELETE SET NULL,
    appointment_id UUID REFERENCES appointments(id) ON DELETE SET NULL,
    visit_number VARCHAR(50) DEFAULT '',
    visit_date DATE NOT NULL DEFAULT CURRENT_DATE,
    visit_type VARCHAR(20) DEFAULT 'new' CHECK (visit_type IN ('new','follow_up')),
    chief_complaint TEXT DEFAULT '',
    present_illness TEXT DEFAULT '',
    physical_exam TEXT DEFAULT '',
    vital_bp VARCHAR(20) DEFAULT '',
    vital_hr INT DEFAULT 0,
    vital_temp DECIMAL(5,2) DEFAULT 0,
    vital_rr INT DEFAULT 0,
    vital_spo2 DECIMAL(5,2) DEFAULT 0,
    vital_weight DECIMAL(6,2) DEFAULT 0,
    vital_height DECIMAL(6,2) DEFAULT 0,
    vital_bmi DECIMAL(5,2) DEFAULT 0,
    diagnosis TEXT DEFAULT '',
    icd10_code VARCHAR(20) DEFAULT '',
    treatment_plan TEXT DEFAULT '',
    procedures_done TEXT DEFAULT '',
    doctor_fee DECIMAL(14,2) DEFAULT 0,
    doctor_fee_auto BOOLEAN DEFAULT false,
    status VARCHAR(20) DEFAULT 'in_progress' CHECK (status IN ('in_progress','completed','signed')),
    notes TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_opd_visits_tenant ON opd_visits(tenant_id);
CREATE INDEX IF NOT EXISTS idx_opd_visits_patient ON opd_visits(patient_id);
CREATE INDEX IF NOT EXISTS idx_opd_visits_doctor ON opd_visits(doctor_id);
CREATE INDEX IF NOT EXISTS idx_opd_visits_date ON opd_visits(tenant_id, visit_date);
CREATE INDEX IF NOT EXISTS idx_opd_visits_status ON opd_visits(tenant_id, status);

CREATE TABLE IF NOT EXISTS opd_visit_services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_id UUID NOT NULL REFERENCES opd_visits(id) ON DELETE CASCADE,
    service_id UUID REFERENCES clinic_services(id) ON DELETE SET NULL,
    service_name VARCHAR(255) DEFAULT '',
    price DECIMAL(14,2) DEFAULT 0,
    doctor_fee DECIMAL(14,2) DEFAULT 0,
    doctor_fee_type VARCHAR(20) DEFAULT 'fixed',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_opd_visit_services_visit ON opd_visit_services(visit_id);

CREATE TABLE IF NOT EXISTS opd_lab_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    visit_id UUID NOT NULL REFERENCES opd_visits(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    test_name VARCHAR(255) NOT NULL,
    test_category VARCHAR(30) DEFAULT 'lab' CHECK (test_category IN ('lab','xray','imaging','other')),
    result TEXT DEFAULT '',
    normal_range VARCHAR(100) DEFAULT '',
    unit VARCHAR(50) DEFAULT '',
    is_abnormal BOOLEAN DEFAULT false,
    image_url TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    tested_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_opd_lab_results_tenant ON opd_lab_results(tenant_id);
CREATE INDEX IF NOT EXISTS idx_opd_lab_results_visit ON opd_lab_results(visit_id);
CREATE INDEX IF NOT EXISTS idx_opd_lab_results_patient ON opd_lab_results(patient_id);

CREATE TABLE IF NOT EXISTS opd_face_charts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    visit_id UUID NOT NULL REFERENCES opd_visits(id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    template_type VARCHAR(30) DEFAULT 'face_front' CHECK (template_type IN ('face_front','face_side_left','face_side_right','body_front','body_back')),
    annotations_json TEXT DEFAULT '[]',
    image_url TEXT DEFAULT '',
    notes TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_opd_face_charts_tenant ON opd_face_charts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_opd_face_charts_visit ON opd_face_charts(visit_id);
CREATE INDEX IF NOT EXISTS idx_opd_face_charts_patient ON opd_face_charts(patient_id);

ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS visit_id UUID REFERENCES opd_visits(id) ON DELETE SET NULL;
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS doctor_fee DECIMAL(14,2) DEFAULT 0;
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS doctor_fee_type VARCHAR(20) DEFAULT '';
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS doctor_fee_auto BOOLEAN DEFAULT false;
