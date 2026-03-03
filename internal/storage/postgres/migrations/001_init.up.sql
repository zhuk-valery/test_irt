CREATE TABLE IF NOT EXISTS users (
    id text primary key,
    firstname text not null,
    lastname text not null,
    fullname text not null unique,
    age int not null,
    is_married boolean not null,
    password_hash text not null,
    created_at timestamptz not null default now()
);

CREATE TABLE IF NOT EXISTS products (
    id text primary key,
    description text not null,
    tags text[] not null default '{}',
    quantity int not null,
    price bigint not null,
    created_at timestamptz not null default now()
);

CREATE TABLE IF NOT EXISTS orders (
    id text primary key,
    user_id text not null references users(id),
    created_at timestamptz not null default now()
);

CREATE TABLE IF NOT EXISTS order_items (
    order_id text not null references orders(id),
    product_id text not null,
    description text not null,
    quantity int not null,
    price_at_order bigint not null,
    created_at timestamptz not null default now(),
    primary key(order_id, product_id)
);
