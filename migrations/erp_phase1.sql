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
