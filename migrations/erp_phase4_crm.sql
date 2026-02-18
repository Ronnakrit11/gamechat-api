-- =============================================
-- ERP Phase 4: CRM (Customer Relationship Management)
-- =============================================

-- Customer Segments (groups)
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

-- Unified Customer table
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
    -- linked references
    patient_id UUID,
    spa_customer_id UUID,
    conversation_id UUID,
    -- loyalty
    loyalty_points INT NOT NULL DEFAULT 0,
    loyalty_tier VARCHAR(50) DEFAULT 'normal',
    -- aggregated stats
    total_spent DECIMAL(14,2) NOT NULL DEFAULT 0,
    total_visits INT NOT NULL DEFAULT 0,
    last_visit_at TIMESTAMP WITH TIME ZONE,
    first_visit_at TIMESTAMP WITH TIME ZONE,
    -- CLV
    lifetime_value DECIMAL(14,2) NOT NULL DEFAULT 0,
    avg_order_value DECIMAL(14,2) NOT NULL DEFAULT 0,
    --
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

-- Customer Activities (service history, interactions)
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

-- Loyalty Point Transactions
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

-- Loyalty Tiers configuration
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
