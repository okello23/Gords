CREATE TABLE facilities (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    district_id INTEGER NOT NULL REFERENCES districts(id) ON DELETE RESTRICT,
    dhis2_code VARCHAR(20) NULL,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_facilities_district_id ON facilities(district_id);
CREATE INDEX idx_facilities_name ON facilities(name);
CREATE INDEX idx_facilities_status ON facilities(status);