CREATE TABLE patients (
    id SERIAL PRIMARY KEY,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    other_names VARCHAR(100) NULL,
    dob DATE NULL,
    age INT NULL,
    gender VARCHAR(10) NULL,
    patient_number VARCHAR(50) UNIQUE,
    address TEXT NULL,
    phone VARCHAR(20) NULL,
    email VARCHAR(100) NULL,
    facility_id INT REFERENCES facilities(id) ON DELETE RESTRICT,
    requesting_clinician VARCHAR(100) NULL,
    other_details JSONB NULL,
    created_by INT REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(50) DEFAULT 'active'
);
CREATE INDEX idx_patients_last_name ON patients(last_name);

