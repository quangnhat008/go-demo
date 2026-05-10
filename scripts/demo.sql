
-- For PostgreSQL
SELECT usename FROM pg_user;
CREATE ROLE genedu with LOGIN PASSWORD 'Demo123@password';
GRANT ALL PRIVILEGES ON DATABASE genedu TO genedu;
GRANT ALL ON SCHEMA public TO genedu;
GRANT ALL ON ALL TABLES IN SCHEMA public TO genedu;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO genedu;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO genedu;

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    password VARCHAR(255) NOT NULL,
    avatar VARCHAR(255),
    gender TEXT DEFAULT 'Other' CHECK (gender IN ('Male', 'Female', 'Other')),
    user_type TEXT DEFAULT 'Student' CHECK (user_type in ('Admin', 'SuperAdmin', 'Student', 'Teacher', 'Parent', 'Educator')),
    full_name VARCHAR(50) NOT NULL,
    phone_number VARCHAR(15),
    title VARCHAR(100),
    dob DATE,
    email VARCHAR(100) NOT NULL UNIQUE,
    address VARCHAR(255),
    status TEXT DEFAULT 'Inited' CHECK (status IN ('Inited', 'Active', 'Inactive', 'Deleted')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
