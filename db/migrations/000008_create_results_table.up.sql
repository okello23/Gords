CREATE TABLE results (
    id SERIAL PRIMARY KEY,
    sample_id INTEGER NOT NULL REFERENCES samples(id) ON DELETE CASCADE,
    disease_id INTEGER NOT NULL REFERENCES diseases(id) ON DELETE RESTRICT,
    result VARCHAR(100) NOT NULL,
    result_date DATE NOT NULL,
    result_time TIME,
    remarks TEXT,
    tested_by VARCHAR(100),
    testing_laboratory_id INTEGER REFERENCES facilities(id),
    test_method VARCHAR(100) NOT NULL,
    other_result_params JSONB,
    created_by INTEGER,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW()
);
CREATE INDEX idx_results_sample_id ON results(sample_id);
CREATE INDEX idx_results_disease_id ON results(disease_id);
CREATE INDEX idx_results_result ON results(result);
CREATE INDEX idx_results_status ON results(status);
CREATE INDEX idx_results_created_at ON results(created_at);