ALTER TABLE products ADD COLUMN category_id INTEGER;

ALTER TABLE products 
    ADD CONSTRAINT fk_product_category 
    FOREIGN KEY (category_id) 
    REFERENCES categories(id)
    ON DELETE SET NULL;

CREATE INDEX idx_products_category_id ON products(category_id);