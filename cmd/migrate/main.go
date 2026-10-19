package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// PlatformTenantID is the sentinel tenant that houses platform_owner accounts.
// Platform owners aren't scoped to a real business tenant, but users.tenant_id
// is NOT NULL, so this fixed record satisfies the FK without touching every
// tenant-scoped query in the codebase.
const PlatformTenantID = "00000000-0000-0000-0000-000000000001"

const PlatformOwnerEmail = "nookteanook@gmail.com"
const PlatformOwnerPassword = "123456"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	queries := []struct {
		name  string
		query string
	}{
		{
			name: "clinics table",
			query: `
CREATE TABLE IF NOT EXISTS clinics (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL,
    name        VARCHAR(255) NOT NULL,
    address     TEXT DEFAULT '',
    phone       VARCHAR(100) DEFAULT '',
    logo_url    TEXT DEFAULT '',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_clinics_tenant_id ON clinics(tenant_id);
`,
		},
		{
			name: "clinic_doctors junction",
			query: `
CREATE TABLE IF NOT EXISTS clinic_doctors (
    clinic_id UUID NOT NULL,
    doctor_id UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (clinic_id, doctor_id)
);
CREATE INDEX IF NOT EXISTS idx_clinic_doctors_clinic ON clinic_doctors(clinic_id);
CREATE INDEX IF NOT EXISTS idx_clinic_doctors_doctor ON clinic_doctors(doctor_id);
`,
		},
		{
			name: "clinic_patients junction",
			query: `
CREATE TABLE IF NOT EXISTS clinic_patients (
    clinic_id  UUID NOT NULL,
    patient_id UUID NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (clinic_id, patient_id)
);
CREATE INDEX IF NOT EXISTS idx_clinic_patients_clinic ON clinic_patients(clinic_id);
CREATE INDEX IF NOT EXISTS idx_clinic_patients_patient ON clinic_patients(patient_id);
`,
		},
		{
			name: "add clinic_id to examination_rooms",
			query: `
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='examination_rooms' AND column_name='clinic_id') THEN
        ALTER TABLE examination_rooms ADD COLUMN clinic_id UUID;
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_examination_rooms_clinic_id ON examination_rooms(clinic_id);
`,
		},
		{
			name: "add clinic_id to clinic_services",
			query: `
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='clinic_services' AND column_name='clinic_id') THEN
        ALTER TABLE clinic_services ADD COLUMN clinic_id UUID;
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_clinic_services_clinic_id ON clinic_services(clinic_id);
`,
		},
		{
			name: "add clinic_id to appointments",
			query: `
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='appointments' AND column_name='clinic_id') THEN
        ALTER TABLE appointments ADD COLUMN clinic_id UUID;
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_appointments_clinic_id ON appointments(clinic_id);
`,
		},
		{
			name: "add google_event_id to appointments",
			query: `
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='appointments' AND column_name='google_event_id') THEN
        ALTER TABLE appointments ADD COLUMN google_event_id TEXT DEFAULT '';
    END IF;
END $$;
`,
		},
		{
			name: "add is_primary_owner to users",
			query: `
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='users' AND column_name='is_primary_owner') THEN
        ALTER TABLE users ADD COLUMN is_primary_owner BOOLEAN NOT NULL DEFAULT FALSE;
        -- Mark existing owners who registered themselves as primary owners
        UPDATE users SET is_primary_owner = TRUE WHERE role = 'owner';
    END IF;
END $$;
`,
		},
		{
			name: "spa_branches table",
			query: `
CREATE TABLE IF NOT EXISTS spa_branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    address TEXT DEFAULT '',
    phone VARCHAR(50) DEFAULT '',
    logo_url TEXT DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_spa_branches_tenant ON spa_branches(tenant_id);
`,
		},
		{
			name: "add branch_id to spa tables",
			query: `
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
`,
		},
		{
			name: "integration_api_keys table",
			query: `
CREATE TABLE IF NOT EXISTS integration_api_keys (
    id           VARCHAR(36) PRIMARY KEY,
    tenant_id    VARCHAR(36) NOT NULL,
    key_name     VARCHAR(255) NOT NULL,
    api_key_hash VARCHAR(128) NOT NULL,
    key_prefix   VARCHAR(12) NOT NULL,
    scopes       TEXT[] NOT NULL DEFAULT '{}',
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    last_used_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_integration_api_keys_tenant ON integration_api_keys(tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_api_keys_prefix ON integration_api_keys(key_prefix);
`,
		},
		{
			name: "integration_lab_results table",
			query: `
CREATE TABLE IF NOT EXISTS integration_lab_results (
    id             VARCHAR(36) PRIMARY KEY,
    tenant_id      VARCHAR(36) NOT NULL,
    external_id    VARCHAR(255) NOT NULL,
    patient_hn     VARCHAR(100) NOT NULL DEFAULT '',
    patient_id     VARCHAR(36) DEFAULT '',
    visit_id       VARCHAR(36) DEFAULT '',
    order_number   VARCHAR(100) DEFAULT '',
    test_code      VARCHAR(100) DEFAULT '',
    test_name      VARCHAR(255) NOT NULL,
    test_category  VARCHAR(100) DEFAULT 'lab',
    result_value   TEXT DEFAULT '',
    result_unit    VARCHAR(50) DEFAULT '',
    normal_range   VARCHAR(100) DEFAULT '',
    is_abnormal    BOOLEAN NOT NULL DEFAULT FALSE,
    status         VARCHAR(20) NOT NULL DEFAULT 'final',
    performed_at   TIMESTAMPTZ,
    reported_by    VARCHAR(255) DEFAULT '',
    raw_data       JSONB DEFAULT '{}',
    synced_to_opd  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, external_id)
);
CREATE INDEX IF NOT EXISTS idx_integration_lab_tenant ON integration_lab_results(tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_lab_patient_hn ON integration_lab_results(tenant_id, patient_hn);
CREATE INDEX IF NOT EXISTS idx_integration_lab_patient_id ON integration_lab_results(patient_id);
`,
		},
		{
			name: "integration_pacs_studies table",
			query: `
CREATE TABLE IF NOT EXISTS integration_pacs_studies (
    id                VARCHAR(36) PRIMARY KEY,
    tenant_id         VARCHAR(36) NOT NULL,
    external_id       VARCHAR(255) NOT NULL,
    patient_hn        VARCHAR(100) NOT NULL DEFAULT '',
    patient_id        VARCHAR(36) DEFAULT '',
    visit_id          VARCHAR(36) DEFAULT '',
    accession_number  VARCHAR(100) DEFAULT '',
    study_type        VARCHAR(100) DEFAULT '',
    study_description VARCHAR(500) DEFAULT '',
    body_part         VARCHAR(255) DEFAULT '',
    findings          TEXT DEFAULT '',
    impression        TEXT DEFAULT '',
    radiologist_name  VARCHAR(255) DEFAULT '',
    performed_at      TIMESTAMPTZ,
    status            VARCHAR(20) NOT NULL DEFAULT 'final',
    viewer_url        TEXT DEFAULT '',
    image_urls        TEXT[] NOT NULL DEFAULT '{}',
    raw_data          JSONB DEFAULT '{}',
    synced_to_opd     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, external_id)
);
CREATE INDEX IF NOT EXISTS idx_integration_pacs_tenant ON integration_pacs_studies(tenant_id);
CREATE INDEX IF NOT EXISTS idx_integration_pacs_patient_hn ON integration_pacs_studies(tenant_id, patient_hn);
CREATE INDEX IF NOT EXISTS idx_integration_pacs_patient_id ON integration_pacs_studies(patient_id);
`,
		},
		{
			name: "api_request_logs table",
			query: `
CREATE TABLE IF NOT EXISTS api_request_logs (
    id           VARCHAR(36) PRIMARY KEY,
    tenant_id    VARCHAR(36) NOT NULL,
    api_key_id   VARCHAR(36) NOT NULL,
    method       VARCHAR(10) NOT NULL,
    path         TEXT NOT NULL,
    status_code  INT NOT NULL DEFAULT 0,
    duration_ms  INT NOT NULL DEFAULT 0,
    ip_address   VARCHAR(50) DEFAULT '',
    user_agent   TEXT DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_api_logs_tenant ON api_request_logs(tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_api_logs_key ON api_request_logs(api_key_id, created_at DESC);
`,
		},
		{
			name: "alter integration_api_keys add rate_limit and description",
			query: `
ALTER TABLE integration_api_keys ADD COLUMN IF NOT EXISTS rate_limit INT NOT NULL DEFAULT 100;
ALTER TABLE integration_api_keys ADD COLUMN IF NOT EXISTS description TEXT DEFAULT '';
`,
		},
		{
			name: "platform_packages table",
			query: `
CREATE TABLE IF NOT EXISTS platform_packages (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name           VARCHAR(255) NOT NULL,
    description    TEXT DEFAULT '',
    duration_days  INTEGER NOT NULL DEFAULT 30,
    modules        TEXT[] NOT NULL DEFAULT '{}',
    is_active      BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
		},
		{
			name: "alter platform_packages add is_default_trial",
			query: `
ALTER TABLE platform_packages ADD COLUMN IF NOT EXISTS is_default_trial BOOLEAN NOT NULL DEFAULT false;
`,
		},
		{
			name: "alter users add platform_package columns",
			query: `
ALTER TABLE users ADD COLUMN IF NOT EXISTS platform_package_id UUID REFERENCES platform_packages(id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS platform_package_expires_at TIMESTAMPTZ;
`,
		},
		{
			name: "alter greeting_messages add channel_type and facebook_page_id",
			query: `
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS channel_type VARCHAR(50) NOT NULL DEFAULT 'line';
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS facebook_page_id UUID REFERENCES facebook_pages(id) ON DELETE SET NULL;
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS quick_replies TEXT DEFAULT '[]';
-- line_account_id must be nullable to support facebook-channel greetings
ALTER TABLE greeting_messages ALTER COLUMN line_account_id DROP NOT NULL;
CREATE INDEX IF NOT EXISTS idx_greeting_messages_facebook_page ON greeting_messages(facebook_page_id);
`,
		},
		{
			name: "alter greeting_messages add whatsapp, waha and telegram account columns",
			query: `
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS whatsapp_account_id UUID REFERENCES whatsapp_accounts(id) ON DELETE SET NULL;
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS telegram_account_id UUID REFERENCES telegram_accounts(id) ON DELETE SET NULL;
ALTER TABLE greeting_messages ADD COLUMN IF NOT EXISTS waha_account_id UUID REFERENCES waha_accounts(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_greeting_messages_whatsapp_account ON greeting_messages(whatsapp_account_id);
CREATE INDEX IF NOT EXISTS idx_greeting_messages_telegram_account ON greeting_messages(telegram_account_id);
CREATE INDEX IF NOT EXISTS idx_greeting_messages_waha_account ON greeting_messages(waha_account_id);
`,
		},
		{
			name: "alter follow_up_flows add channel_type, whatsapp, waha and telegram account columns",
			query: `
ALTER TABLE follow_up_flows ALTER COLUMN line_account_id DROP NOT NULL;
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS channel_type VARCHAR(50) NOT NULL DEFAULT 'line';
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS whatsapp_account_id UUID REFERENCES whatsapp_accounts(id) ON DELETE CASCADE;
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS telegram_account_id UUID REFERENCES telegram_accounts(id) ON DELETE CASCADE;
ALTER TABLE follow_up_flows ADD COLUMN IF NOT EXISTS waha_account_id UUID REFERENCES waha_accounts(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_whatsapp_account ON follow_up_flows(whatsapp_account_id);
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_telegram_account ON follow_up_flows(telegram_account_id);
CREATE INDEX IF NOT EXISTS idx_follow_up_flows_waha_account ON follow_up_flows(waha_account_id);
`,
		},
		{
			name: "alter facebook_pages add persistent_menu columns",
			query: `
ALTER TABLE facebook_pages ADD COLUMN IF NOT EXISTS persistent_menu_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE facebook_pages ADD COLUMN IF NOT EXISTS persistent_menu JSONB;
`,
		},
		// =============================================
		// Thai Traditional Medicine (TTM) Module
		// =============================================
		{
			name: "ttm_records table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_records (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID NOT NULL,
    patient_id        UUID NOT NULL,
    record_number     VARCHAR(50) NOT NULL DEFAULT '',
    visit_date        DATE NOT NULL DEFAULT CURRENT_DATE,
    chief_complaint   TEXT DEFAULT '',
    present_illness   TEXT DEFAULT '',
    ttm_history       JSONB DEFAULT '{}',
    dominant_element  VARCHAR(20) DEFAULT '',
    ttm_symptoms      TEXT DEFAULT '',
    diagnosis         TEXT DEFAULT '',
    disease_group     VARCHAR(100) DEFAULT '',
    soap_subjective   TEXT DEFAULT '',
    soap_objective    TEXT DEFAULT '',
    soap_assessment   TEXT DEFAULT '',
    soap_plan         TEXT DEFAULT '',
    status            VARCHAR(20) NOT NULL DEFAULT 'in_progress',
    notes             TEXT DEFAULT '',
    created_by        VARCHAR(255) DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_records_tenant ON ttm_records(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_records_patient ON ttm_records(patient_id);
CREATE INDEX IF NOT EXISTS idx_ttm_records_visit_date ON ttm_records(visit_date);
`,
		},
		{
			name: "ttm_record_images table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_record_images (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    record_id   UUID NOT NULL REFERENCES ttm_records(id) ON DELETE CASCADE,
    image_url   TEXT NOT NULL,
    caption     TEXT DEFAULT '',
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_record_images_record ON ttm_record_images(record_id);
`,
		},
		{
			name: "ttm_treatment_types table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_treatment_types (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID NOT NULL,
    name                 VARCHAR(255) NOT NULL,
    category             VARCHAR(20) NOT NULL DEFAULT 'thai',
    default_duration_min INTEGER NOT NULL DEFAULT 60,
    price                NUMERIC(10,2) NOT NULL DEFAULT 0,
    is_active            BOOLEAN NOT NULL DEFAULT TRUE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_treatment_types_tenant ON ttm_treatment_types(tenant_id);
`,
		},
		{
			name: "ttm_treatments table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_treatments (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID NOT NULL,
    record_id          UUID,
    patient_id         UUID NOT NULL,
    treatment_type_id  UUID,
    duration_min       INTEGER NOT NULL DEFAULT 60,
    positions          JSONB DEFAULT '[]',
    therapist_id       VARCHAR(255) DEFAULT '',
    notes              TEXT DEFAULT '',
    treated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_treatments_tenant ON ttm_treatments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_treatments_patient ON ttm_treatments(patient_id);
CREATE INDEX IF NOT EXISTS idx_ttm_treatments_record ON ttm_treatments(record_id);
`,
		},
		{
			name: "ttm_herbs table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_herbs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL,
    name         VARCHAR(255) NOT NULL,
    thai_name    VARCHAR(255) DEFAULT '',
    properties   TEXT DEFAULT '',
    unit         VARCHAR(50) DEFAULT '',
    stock        INTEGER NOT NULL DEFAULT 0,
    min_stock    INTEGER NOT NULL DEFAULT 0,
    expiry_date  DATE,
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_herbs_tenant ON ttm_herbs(tenant_id);
`,
		},
		{
			name: "ttm_formulas and ttm_formula_items tables",
			query: `
CREATE TABLE IF NOT EXISTS ttm_formulas (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID NOT NULL,
    name              VARCHAR(255) NOT NULL,
    formula_type      VARCHAR(20) NOT NULL DEFAULT 'standard',
    indication        TEXT DEFAULT '',
    usage_instruction TEXT DEFAULT '',
    is_active         BOOLEAN NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_formulas_tenant ON ttm_formulas(tenant_id);

CREATE TABLE IF NOT EXISTS ttm_formula_items (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    formula_id  UUID NOT NULL REFERENCES ttm_formulas(id) ON DELETE CASCADE,
    herb_id     UUID,
    amount      NUMERIC(10,2) NOT NULL DEFAULT 0,
    unit        VARCHAR(50) DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_formula_items_formula ON ttm_formula_items(formula_id);
`,
		},
		{
			name: "ttm_prescriptions and ttm_prescription_items tables",
			query: `
CREATE TABLE IF NOT EXISTS ttm_prescriptions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL,
    record_id   UUID,
    patient_id  UUID NOT NULL,
    doctor_id   VARCHAR(255) DEFAULT '',
    status      VARCHAR(20) NOT NULL DEFAULT 'pending',
    notes       TEXT DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_prescriptions_tenant ON ttm_prescriptions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_prescriptions_patient ON ttm_prescriptions(patient_id);

CREATE TABLE IF NOT EXISTS ttm_prescription_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prescription_id UUID NOT NULL REFERENCES ttm_prescriptions(id) ON DELETE CASCADE,
    formula_id      UUID,
    formula_name    VARCHAR(255) DEFAULT '',
    herb_id         UUID,
    herb_name       VARCHAR(255) DEFAULT '',
    amount          NUMERIC(10,2) NOT NULL DEFAULT 0,
    adjusted_amount NUMERIC(10,2) NOT NULL DEFAULT 0,
    unit            VARCHAR(50) DEFAULT '',
    usage_instruction TEXT DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_prescription_items_presc ON ttm_prescription_items(prescription_id);
`,
		},
		{
			name: "ttm_packages and related tables",
			query: `
CREATE TABLE IF NOT EXISTS ttm_packages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL,
    name            VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    original_price  NUMERIC(10,2) NOT NULL DEFAULT 0,
    selling_price   NUMERIC(10,2) NOT NULL DEFAULT 0,
    total_sessions  INTEGER NOT NULL DEFAULT 0,
    validity_days   INTEGER NOT NULL DEFAULT 0,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_packages_tenant ON ttm_packages(tenant_id);

CREATE TABLE IF NOT EXISTS ttm_package_items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id          UUID NOT NULL REFERENCES ttm_packages(id) ON DELETE CASCADE,
    treatment_type_id   UUID,
    treatment_name      VARCHAR(255) DEFAULT '',
    sessions            INTEGER NOT NULL DEFAULT 1,
    sort_order          INTEGER NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_package_items_package ON ttm_package_items(package_id);

CREATE TABLE IF NOT EXISTS ttm_package_purchases (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID NOT NULL,
    package_id        UUID NOT NULL,
    package_name      VARCHAR(255) DEFAULT '',
    patient_id        UUID NOT NULL,
    purchase_number   VARCHAR(50) NOT NULL DEFAULT '',
    price_paid        NUMERIC(10,2) NOT NULL DEFAULT 0,
    total_sessions    INTEGER NOT NULL DEFAULT 0,
    used_sessions     INTEGER NOT NULL DEFAULT 0,
    remaining_sessions INTEGER NOT NULL DEFAULT 0,
    status            VARCHAR(20) NOT NULL DEFAULT 'active',
    purchased_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at        TIMESTAMPTZ,
    notes             TEXT DEFAULT '',
    created_by        VARCHAR(255) DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_package_purchases_tenant ON ttm_package_purchases(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_package_purchases_patient ON ttm_package_purchases(patient_id);

CREATE TABLE IF NOT EXISTS ttm_package_usage_logs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL,
    purchase_id         UUID NOT NULL,
    package_item_id     UUID,
    treatment_type_id   UUID,
    treatment_name      VARCHAR(255) DEFAULT '',
    therapist_id        VARCHAR(255) DEFAULT '',
    patient_id          UUID NOT NULL,
    notes               TEXT DEFAULT '',
    used_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by          VARCHAR(255) DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_package_usage_logs_tenant ON ttm_package_usage_logs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_package_usage_logs_purchase ON ttm_package_usage_logs(purchase_id);
`,
		},
		{
			name: "ttm_appointments table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_appointments (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             UUID NOT NULL,
    patient_id            UUID NOT NULL,
    appointment_type      VARCHAR(30) NOT NULL DEFAULT 'massage',
    appointment_date      DATE NOT NULL DEFAULT CURRENT_DATE,
    start_time            VARCHAR(10) DEFAULT '',
    end_time              VARCHAR(10) DEFAULT '',
    package_purchase_id   UUID,
    therapist_id          VARCHAR(255) DEFAULT '',
    status                VARCHAR(20) NOT NULL DEFAULT 'scheduled',
    notes                 TEXT DEFAULT '',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_appointments_tenant ON ttm_appointments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_appointments_patient ON ttm_appointments(patient_id);
CREATE INDEX IF NOT EXISTS idx_ttm_appointments_date ON ttm_appointments(appointment_date);
`,
		},
		{
			name: "ttm_assessments table",
			query: `
CREATE TABLE IF NOT EXISTS ttm_assessments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL,
    patient_id    UUID NOT NULL,
    record_id     UUID,
    treatment_id  UUID,
    phase         VARCHAR(10) NOT NULL DEFAULT 'pre',
    pain_score    INTEGER NOT NULL DEFAULT 0,
    rom_data      JSONB DEFAULT '{}',
    notes         TEXT DEFAULT '',
    assessed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ttm_assessments_tenant ON ttm_assessments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ttm_assessments_patient ON ttm_assessments(patient_id);
CREATE INDEX IF NOT EXISTS idx_ttm_assessments_record ON ttm_assessments(record_id);
`,
		},
		{
			name: "work_shifts table and admins.work_shift_id",
			query: `
CREATE TABLE IF NOT EXISTS work_shifts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL,
    name        VARCHAR(255) NOT NULL,
    start_time  TIME NOT NULL,
    end_time    TIME NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_work_shifts_tenant ON work_shifts(tenant_id);

ALTER TABLE admins ADD COLUMN IF NOT EXISTS work_shift_id UUID REFERENCES work_shifts(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_admins_work_shift ON admins(work_shift_id);
`,
		},
		{
			name: "admins.allowed_menus",
			query: `
ALTER TABLE admins ADD COLUMN IF NOT EXISTS allowed_menus TEXT[];
`,
		},
		{
			name: "doctor fee payout status (course usage + opd visits)",
			query: `
ALTER TABLE course_usage_logs ADD COLUMN IF NOT EXISTS fee_status VARCHAR(20) NOT NULL DEFAULT 'pending';
ALTER TABLE course_usage_logs ADD COLUMN IF NOT EXISTS fee_paid_at TIMESTAMPTZ;
ALTER TABLE opd_visits ADD COLUMN IF NOT EXISTS doctor_fee_status VARCHAR(20) NOT NULL DEFAULT 'pending';
ALTER TABLE opd_visits ADD COLUMN IF NOT EXISTS doctor_fee_paid_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_finance_tx_ref_unique ON finance_transactions(tenant_id, type, reference_type, reference_id);
`,
		},
		{
			name: "opd_visit_photos table",
			query: `
CREATE TABLE IF NOT EXISTS opd_visit_photos (
    id          UUID PRIMARY KEY,
    tenant_id   UUID NOT NULL,
    visit_id    UUID NOT NULL REFERENCES opd_visits(id) ON DELETE CASCADE,
    patient_id  UUID NOT NULL,
    phase       VARCHAR(10) NOT NULL CHECK (phase IN ('before', 'after')),
    url         TEXT NOT NULL,
    caption     TEXT DEFAULT '',
    created_by  VARCHAR(255) DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_opd_visit_photos_visit ON opd_visit_photos(visit_id);
CREATE INDEX IF NOT EXISTS idx_opd_visit_photos_patient ON opd_visit_photos(tenant_id, patient_id);
`,
		},
		{
			name: "payments source/channel/slip",
			query: `
ALTER TABLE payments ADD COLUMN IF NOT EXISTS source VARCHAR(30) NOT NULL DEFAULT '';
ALTER TABLE payments ADD COLUMN IF NOT EXISTS channel VARCHAR(30) NOT NULL DEFAULT '';
ALTER TABLE payments ADD COLUMN IF NOT EXISTS slip_url TEXT NOT NULL DEFAULT '';
`,
		},
		{
			name: "admins.doctor_id (link doctor login to doctors)",
			query: `
ALTER TABLE admins ADD COLUMN IF NOT EXISTS doctor_id UUID REFERENCES doctors(id) ON DELETE SET NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_admins_doctor_unique ON admins(doctor_id) WHERE doctor_id IS NOT NULL;
`,
		},
		{
			name: "bot_defaults table",
			query: `
CREATE TABLE IF NOT EXISTS bot_defaults (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL,
    channel_type  VARCHAR(50) NOT NULL,
    channel_id    UUID NOT NULL,
    bot_enabled   BOOLEAN NOT NULL DEFAULT FALSE,
    ai_enabled    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, channel_type, channel_id)
);
CREATE INDEX IF NOT EXISTS idx_bot_defaults_tenant ON bot_defaults(tenant_id);
`,
		},
		{
			name: "alter broadcast_history for multi-channel broadcast (facebook, whatsapp, telegram)",
			query: `
ALTER TABLE broadcast_history ALTER COLUMN line_account_id DROP NOT NULL;
ALTER TABLE broadcast_history ADD COLUMN IF NOT EXISTS channel_type VARCHAR(50) NOT NULL DEFAULT 'line';
ALTER TABLE broadcast_history ADD COLUMN IF NOT EXISTS channel_id UUID;
ALTER TABLE broadcast_history ADD COLUMN IF NOT EXISTS channel_name VARCHAR(255);
UPDATE broadcast_history bh SET channel_id = bh.line_account_id WHERE bh.channel_id IS NULL;
UPDATE broadcast_history bh SET channel_name = la.name FROM line_accounts la WHERE bh.channel_name IS NULL AND la.id = bh.line_account_id;
CREATE INDEX IF NOT EXISTS idx_broadcast_history_channel ON broadcast_history(channel_type, channel_id);
`,
		},
		{
			name: "allow broadcast_history.tag_id to be null (send-to-everyone broadcasts)",
			query: `
ALTER TABLE broadcast_history ALTER COLUMN tag_id DROP NOT NULL;
`,
		},
	}

	for _, m := range queries {
		if _, err := db.Exec(m.query); err != nil {
			log.Fatalf("Migration '%s' failed: %v", m.name, err)
		}
		log.Printf("Migration OK: %s", m.name)
	}

	if err := seedPlatformOwner(db); err != nil {
		log.Fatalf("Failed to seed platform owner: %v", err)
	}

	log.Println("All migrations completed successfully")
}

// seedPlatformOwner ensures the sentinel platform tenant and the initial
// platform_owner account exist. Idempotent: does nothing if the account
// already exists.
func seedPlatformOwner(db *sql.DB) error {
	if _, err := db.Exec(`
		INSERT INTO tenants (id, name)
		VALUES ($1, 'Platform')
		ON CONFLICT (id) DO NOTHING
	`, PlatformTenantID); err != nil {
		return err
	}

	var existingID string
	err := db.QueryRow(`SELECT id FROM users WHERE email = $1`, PlatformOwnerEmail).Scan(&existingID)
	if err == nil {
		log.Printf("Platform owner already exists: %s", PlatformOwnerEmail)
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(PlatformOwnerPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		INSERT INTO users (id, email, password, name, tenant_id, role, is_primary_owner, allowed_channels, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'platform_owner', false, '{}', NOW(), NOW())
	`, uuid.New().String(), PlatformOwnerEmail, string(hashed), "Platform Owner", PlatformTenantID)
	if err != nil {
		return err
	}

	log.Printf("Migration OK: seeded platform owner %s", PlatformOwnerEmail)
	return nil
}
