CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       name VARCHAR(100) NOT NULL,
                       email VARCHAR(100) UNIQUE NOT NULL,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
                       deleted_at TIMESTAMP WITH TIME ZONE DEFAULT NULL
);

CREATE TABLE weather_history (
                                 id SERIAL PRIMARY KEY,
                                 user_id INTEGER NOT NULL REFERENCES users(id),
                                 city VARCHAR(100) NOT NULL,
                                 temperature NUMERIC(5,2),
                                 description TEXT,
                                 requested_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);