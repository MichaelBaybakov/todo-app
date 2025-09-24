CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username text UNIQUE NOT NULL,
    password text NOT NULL
);