-- =============================================
-- Car Showroom & Service Center
-- =============================================

-- Showrooms (โชว์รูม/สาขา)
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

-- Cars (รถในสต็อก)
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

-- Car Parts (อะไหล่/อุปกรณ์)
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

-- Car Customers (ลูกค้ารถ)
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

-- Car Bookings (จองรถ)
CREATE TABLE IF NOT EXISTS car_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    car_id UUID NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
    customer_id UUID NOT NULL REFERENCES car_customers(id) ON DELETE CASCADE,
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

-- Service Jobs (งานซ่อม/อู่สี)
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

-- Service Job Items (อะไหล่ที่ใช้ในงาน)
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

-- Service Job Logs (ประวัติสถานะงาน)
CREATE TABLE IF NOT EXISTS service_job_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES service_jobs(id) ON DELETE CASCADE,
    status VARCHAR(30) NOT NULL,
    note TEXT DEFAULT '',
    created_by VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_service_job_logs_job ON service_job_logs(job_id);
