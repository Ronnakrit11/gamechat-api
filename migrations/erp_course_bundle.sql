-- =============================================
-- Course Bundle & Doctor Fee
-- =============================================

-- Add doctor_fee to clinic_services
ALTER TABLE clinic_services ADD COLUMN IF NOT EXISTS doctor_fee DECIMAL(14,2) NOT NULL DEFAULT 0;
ALTER TABLE clinic_services ADD COLUMN IF NOT EXISTS doctor_fee_type VARCHAR(20) NOT NULL DEFAULT 'fixed';
-- doctor_fee_type: 'fixed' = จำนวนเงินคงที่, 'percent' = % ของราคาบริการ

-- Course Bundles (แพ็กเกจ/คอร์ส)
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

-- Course Bundle Items (รายการบริการในแพ็กเกจ)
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

-- Course Purchases (การซื้อคอร์สของลูกค้า)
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

-- Course Usage Logs (บันทึกการใช้คอร์สแต่ละครั้ง)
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
