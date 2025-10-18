CREATE TABLE users(
    id serial PRIMARY KEY,
    first_name varchar(100) not NULL,
    last_name varchar(100) not NULL,
    email varchar(255) UNIQUE NOT NULL,
    password varchar(255) NOT NULL,
    is_shop_owner boolean DEFAULT false,
    created-at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);