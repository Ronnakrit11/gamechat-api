-- =============================================
-- EMR / OPD Paperless System
-- =============================================

-- ALTER patients — เพิ่มฟิลด์ซักประวัติ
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

-- Patient Allergy Alerts (แจ้งเตือนแพ้ยา/โรคประจำตัว)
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

-- OPD Visits (เวชระเบียน OPD)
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

-- OPD Visit Services (บริการที่ทำในแต่ละ visit — for auto DF)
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

-- OPD Lab Results (ผล Lab/X-ray)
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

-- OPD Face Charts (Face Chart annotation)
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

-- ALTER treatment_records — link to visit + doctor fee
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS visit_id UUID REFERENCES opd_visits(id) ON DELETE SET NULL;
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS doctor_fee DECIMAL(14,2) DEFAULT 0;
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS doctor_fee_type VARCHAR(20) DEFAULT '';
ALTER TABLE treatment_records ADD COLUMN IF NOT EXISTS doctor_fee_auto BOOLEAN DEFAULT false;
