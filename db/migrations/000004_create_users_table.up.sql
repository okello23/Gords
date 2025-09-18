CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE,
    full_name VARCHAR(200),
    phone VARCHAR(20),
    email VARCHAR(100) UNIQUE,
    password_hash VARCHAR(255),
    status VARCHAR(50),
    designation VARCHAR(100),
    facility_id INT REFERENCES facilities(id) ON DELETE RESTRICT,
    district_id INT REFERENCES districts(id) ON DELETE RESTRICT,
    role VARCHAR(50),
    created_by INT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_users_username ON users(username);