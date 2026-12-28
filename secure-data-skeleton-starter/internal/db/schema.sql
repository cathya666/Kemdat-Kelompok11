-- Applied automatically the first time the database container starts. FIXED: do not edit.
-- All data in this project is synthetic.

CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role          VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'analyst')),
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- The raw data. Classification (see your plan):
--   direct identifiers : full_name, phone
--   quasi-identifiers  : age, gender, postal_code, occupation
--   sensitive attribute: health_condition
CREATE TABLE participants (
    id               SERIAL PRIMARY KEY,
    full_name        VARCHAR(100) NOT NULL,
    phone            VARCHAR(20)  NOT NULL,
    age              INT          NOT NULL,
    gender           VARCHAR(10)  NOT NULL,
    postal_code      VARCHAR(10)  NOT NULL,
    occupation       VARCHAR(50)  NOT NULL,
    health_condition VARCHAR(50)  NOT NULL
);

-- One row per published (anonymized) release. report and data are JSON text.
CREATE TABLE releases (
    id         SERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(50) NOT NULL,
    report     TEXT NOT NULL,
    data       TEXT NOT NULL
);

-- Accounting: who did what, when, from where.
CREATE TABLE audit_logs (
    id          SERIAL PRIMARY KEY,
    timestamp   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_id     INT REFERENCES users(id) ON DELETE SET NULL,
    username    VARCHAR(50),
    method      VARCHAR(10),
    path        TEXT,
    query       TEXT,
    status_code INT,
    ip_address  VARCHAR(50),
    user_agent  TEXT
);
