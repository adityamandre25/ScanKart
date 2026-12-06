CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sku TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    image_url TEXT NOT NULL DEFAULT '',
    price REAL NOT NULL CHECK (price >= 0),
    stock_quantity INTEGER NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0)
);


INSERT OR IGNORE INTO products (sku, name, description, image_url, price, stock_quantity) VALUES
    ('SKU-1001', 'Organic Milk 1L', 'Fresh whole organic milk', 'https://images.unsplash.com/photo-1563636619-e9143da7973b?w=300&q=80', 3.49, 25),
    ('SKU-1002', 'Sourdough Bread', 'Artisan crusty sourdough loaf', 'https://images.unsplash.com/photo-1585478259715-876acc5be8eb?w=300&q=80', 4.99, 15),
    ('SKU-1003', 'Espresso Beans 250g', 'Medium roast arabica coffee beans', 'https://images.unsplash.com/photo-1559056199-641a0ac8b55e?w=300&q=80', 11.50, 12),
    ('SKU-1004', 'Sparkling Water 500ml', 'Natural mineral sparkling water', 'https://images.unsplash.com/photo-1523362628745-0c100150b504?w=300&q=80', 1.25, 40),
    ('SKU-1005', 'Dark Chocolate Bar', '70% cacao single origin chocolate', 'https://images.unsplash.com/photo-1511381939415-e44015466834?w=300&q=80', 2.99, 0);
