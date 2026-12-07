-- Demo user (password: "password123", bcrypt cost 12)
INSERT INTO users (id, email, password, name) VALUES
    ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'demo@example.com',
     '$2a$12$LJ3m4ys3Lk0TSwHCbMquoeDqMaGPwiLMNiU9fFgsXKQpYsJEGOrKq',
     'Demo User')
ON CONFLICT DO NOTHING;

-- Sample short URLs
INSERT INTO urls (id, short_code, original_url, user_id, click_count) VALUES
    ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'gHj7kLm', 'https://github.com', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 42),
    ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'xYz3aBc', 'https://golang.org', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 128),
    ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13', 'pQr9sTu', 'https://news.ycombinator.com', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 7)
ON CONFLICT DO NOTHING;

-- Sample clicks
INSERT INTO clicks (id, url_id, ip_address, referrer, user_agent) VALUES
    ('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '203.0.113.1', 'https://twitter.com', 'Mozilla/5.0'),
    ('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '198.51.100.2', NULL, 'curl/8.0'),
    ('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a03', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', '192.0.2.3', 'https://reddit.com', 'Mozilla/5.0')
ON CONFLICT DO NOTHING;
