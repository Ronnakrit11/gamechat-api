package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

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
	}

	for _, m := range queries {
		if _, err := db.Exec(m.query); err != nil {
			log.Fatalf("Migration '%s' failed: %v", m.name, err)
		}
		log.Printf("Migration OK: %s", m.name)
	}

	log.Println("All migrations completed successfully")
}
