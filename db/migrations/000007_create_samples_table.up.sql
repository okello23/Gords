CREATE TABLE samples (
    id SERIAL PRIMARY KEY,
    patient_id INT REFERENCES patients(id) ON DELETE CASCADE,
    sample_type VARCHAR(100),
    collection_date DATE,
    collection_time TIME,
    collected_by VARCHAR(100),
    received_date DATE,
    received_time TIME,
    received_by VARCHAR(100),
    test_type VARCHAR(100),
    test_date DATE,
    test_time TIME,
    tested_by VARCHAR(100),
    other_details JSONB,
    created_by INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(50)
);
CREATE INDEX idx_samples_patient_id ON samples(patient_id);
CREATE INDEX idx_samples_sample_type ON samples(sample_type);
CREATE INDEX idx_samples_test_type ON samples(test_type);
CREATE INDEX idx_samples_status ON samples(status);
