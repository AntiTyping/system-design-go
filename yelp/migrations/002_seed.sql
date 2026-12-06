-- Seed categories
INSERT INTO categories (name, slug) VALUES
    ('Italian', 'italian'),
    ('Mexican', 'mexican'),
    ('Japanese', 'japanese'),
    ('Chinese', 'chinese'),
    ('Indian', 'indian'),
    ('Thai', 'thai'),
    ('American', 'american'),
    ('Pizza', 'pizza'),
    ('Burgers', 'burgers'),
    ('Sushi', 'sushi'),
    ('Coffee', 'coffee'),
    ('Bakery', 'bakery'),
    ('Seafood', 'seafood'),
    ('Vegetarian', 'vegetarian'),
    ('Bar', 'bar')
ON CONFLICT DO NOTHING;

-- Seed a demo user (password: "password123")
INSERT INTO users (id, email, password, name) VALUES
    ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'demo@example.com',
     '$2a$12$NEGbXZexu5Jm1Cz7E1pMz.nsuJnuENYWSPe3Tde7zU0vabyIwJk2O',
     'Demo User')
ON CONFLICT DO NOTHING;

-- Seed businesses
INSERT INTO businesses (id, name, description, address, city, state, zip_code, latitude, longitude, phone, website, price_range, owner_id) VALUES
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Pizza Palace', 'The best wood-fired pizza in town. Family owned since 1985.', '123 Main St', 'New York', 'NY', '10001', 40.7128, -74.0060, '212-555-0100', 'https://pizzapalace.example.com', 2, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'Sushi Zen', 'Authentic Japanese sushi bar with fresh daily imports.', '456 Broadway', 'New York', 'NY', '10002', 40.7200, -73.9980, '212-555-0200', 'https://sushizen.example.com', 3, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', 'Burger Joint', 'Juicy burgers and craft beer. Best late-night spot in the city.', '789 5th Ave', 'New York', 'NY', '10003', 40.7300, -73.9950, '212-555-0300', NULL, 1, NULL),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', 'Taj Mahal Kitchen', 'Traditional Indian cuisine with a modern twist. Vegetarian friendly.', '321 Lexington Ave', 'New York', 'NY', '10004', 40.7150, -74.0020, '212-555-0400', 'https://tajkitchen.example.com', 2, NULL),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', 'Cafe Latte', 'Artisan coffee and fresh pastries. Free WiFi and cozy atmosphere.', '555 Park Ave', 'New York', 'NY', '10005', 40.7250, -73.9900, '212-555-0500', NULL, 1, NULL),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', 'El Mariachi', 'Authentic Mexican street food. Tacos, burritos, and fresh guacamole.', '888 Houston St', 'New York', 'NY', '10006', 40.7180, -74.0010, '212-555-0600', NULL, 1, NULL),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', 'The Seafood Shack', 'Fresh caught seafood daily. Lobster rolls and clam chowder.', '999 Water St', 'New York', 'NY', '10007', 40.7050, -74.0100, '212-555-0700', 'https://seafoodshack.example.com', 3, NULL),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', 'Green Garden', 'Plant-based dining at its finest. Creative vegan dishes.', '111 Spring St', 'New York', 'NY', '10008', 40.7220, -73.9970, '212-555-0800', NULL, 2, NULL)
ON CONFLICT DO NOTHING;

-- Seed business-category associations
INSERT INTO business_categories (business_id, category_id) VALUES
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', (SELECT id FROM categories WHERE slug = 'pizza')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', (SELECT id FROM categories WHERE slug = 'italian')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', (SELECT id FROM categories WHERE slug = 'japanese')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', (SELECT id FROM categories WHERE slug = 'sushi')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', (SELECT id FROM categories WHERE slug = 'burgers')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', (SELECT id FROM categories WHERE slug = 'american')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', (SELECT id FROM categories WHERE slug = 'indian')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14', (SELECT id FROM categories WHERE slug = 'vegetarian')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', (SELECT id FROM categories WHERE slug = 'coffee')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15', (SELECT id FROM categories WHERE slug = 'bakery')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16', (SELECT id FROM categories WHERE slug = 'mexican')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a17', (SELECT id FROM categories WHERE slug = 'seafood')),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a18', (SELECT id FROM categories WHERE slug = 'vegetarian'))
ON CONFLICT DO NOTHING;

-- Seed reviews (triggers will update avg_rating)
INSERT INTO reviews (business_id, user_id, rating, body) VALUES
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 5, 'Best pizza I have ever had! The wood-fired crust is incredible.'),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 4, 'Fresh fish and great atmosphere. The omakase is a must-try.'),
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 3, 'Decent burgers but the wait time was too long on a Friday night.')
ON CONFLICT DO NOTHING;
