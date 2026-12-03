INSERT INTO products (sku, name, price, stock, is_active, created_at) VALUES
    ('SF-001', 'Kopi Arabika Gayo 250g',     250000,  40, TRUE,  now() - interval '40 days'),
    ('SF-002', 'Kopi Robusta Lampung 250g',  180000,  55, TRUE,  now() - interval '40 days'),
    ('SF-003', 'Teh Hijau Premium 100g',      95000,   8, TRUE,  now() - interval '38 days'),
    ('SF-004', 'Gula Aren Cair 500ml',        45000, 120, TRUE,  now() - interval '35 days'),
    ('SF-005', 'Susu UHT Full Cream 1L',      22000, 200, TRUE,  now() - interval '35 days'),
    ('SF-006', 'Cokelat Bubuk 200g',          68000,   6, TRUE,  now() - interval '30 days'),
    ('SF-007', 'Sirup Vanila 750ml',          89000,  30, TRUE,  now() - interval '30 days'),
    ('SF-008', 'Cup Plastik 16oz (50pcs)',    35000, 500, TRUE,  now() - interval '28 days'),
    ('SF-009', 'Sedotan Bambu (100pcs)',      42000,   0, TRUE,  now() - interval '25 days'),
    ('SF-010', 'Mesin Grinder Manual',       475000,  12, TRUE,  now() - interval '20 days'),
    ('SF-011', 'French Press 600ml',         320000,   9, TRUE,  now() - interval '18 days'),
    ('SF-012', 'Timbangan Digital 5kg',      165000,   3, TRUE,  now() - interval '15 days'),
    ('SF-013', 'Filter V60 (100pcs)',         58000,  75, TRUE,  now() - interval '12 days'),
    ('SF-014', 'Cold Brew Bottle 500ml',     135000,   0, FALSE, now() - interval '10 days')
ON CONFLICT (sku) DO NOTHING;

INSERT INTO sales_orders (id, customer, status, total, created_at, cancelled_at) VALUES
    (1, 'Budi Santoso', 'CREATED',   544000, now() - interval '3 days', NULL),
    (2, 'Rina Wijaya',  'CANCELLED', 193000, now() - interval '2 days', now() - interval '1 day')
ON CONFLICT (id) DO NOTHING;

INSERT INTO sales_order_items (id, order_id, sku, qty, unit_price) VALUES
    (1, 1, 'SF-001', 2, 250000),
    (2, 1, 'SF-005', 2,  22000),
    (3, 2, 'SF-004', 3,  45000),
    (4, 2, 'SF-013', 1,  58000)
ON CONFLICT (id) DO NOTHING;

SELECT setval('products_id_seq', (SELECT COALESCE(MAX(id), 1) FROM products));
SELECT setval('sales_orders_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sales_orders));
SELECT setval('sales_order_items_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sales_order_items));

INSERT INTO stock_movements (product_id, type, qty, note, created_at)
SELECT p.id, 'in', s.qty, 'Initial stock (seed)', now() - interval '30 days'
FROM products p
JOIN LATERAL (
    SELECT p.stock + COALESCE((
        SELECT SUM(i.qty)
        FROM sales_order_items i
        JOIN sales_orders o ON o.id = i.order_id
        WHERE i.sku = p.sku AND o.status = 'CREATED'
    ), 0) AS qty
) s ON TRUE
WHERE s.qty > 0
  AND NOT EXISTS (SELECT 1 FROM stock_movements);

INSERT INTO stock_movements (product_id, type, qty, note, created_at)
SELECT p.id, 'out', i.qty, 'Sales order #' || o.id, o.created_at
FROM sales_order_items i
JOIN products p ON p.sku = i.sku
JOIN sales_orders o ON o.id = i.order_id
WHERE o.status = 'CREATED'
  AND NOT EXISTS (SELECT 1 FROM stock_movements WHERE note LIKE 'Sales order #%');
