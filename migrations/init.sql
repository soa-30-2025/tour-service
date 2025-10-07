CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS tours (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) NOT NULL,
    description TEXT,
    difficulty VARCHAR(10),
    tags TEXT[],
    price DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'draft',
    author_id VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
