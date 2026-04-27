-- Insert the 3 required categories
INSERT INTO categories (code, name) 
VALUES 
    ('CLOTHING', 'Clothing'),
    ('SHOES', 'Shoes'),
    ('ACCESSORIES', 'Accessories')
ON CONFLICT (code) DO NOTHING;

-- Map PROD001, PROD004, PROD007 to Clothing
UPDATE products 
SET category_id = (SELECT id FROM categories WHERE code = 'CLOTHING')
WHERE code IN ('PROD001', 'PROD004', 'PROD007');

-- Map PROD002, PROD006 to Shoes
UPDATE products 
SET category_id = (SELECT id FROM categories WHERE code = 'SHOES')
WHERE code IN ('PROD002', 'PROD006');

-- Map PROD003, PROD005, PROD008 to Accessories
UPDATE products 
SET category_id = (SELECT id FROM categories WHERE code = 'ACCESSORIES')
WHERE code IN ('PROD003', 'PROD005', 'PROD008');