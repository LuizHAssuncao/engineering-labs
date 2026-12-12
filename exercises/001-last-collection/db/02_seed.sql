BEGIN;
INSERT INTO depots SELECT i, 'Depot ' || lpad(i::text,2,'0') FROM generate_series(1,32) i;
INSERT INTO merchants
SELECT i, 'Merchant ' || i, 35 + 5 * (i % 8) FROM generate_series(1,800) i;

INSERT INTO pickup_windows (depot_id, starts_at, parcel_limit, base_cents)
SELECT d, '2030-09-16 14:00+00'::timestamptz + s * interval '2 hours',
       4000, 350 + 50 * s
FROM generate_series(1,32) d CROSS JOIN generate_series(0,3) s
ORDER BY d, s;

INSERT INTO bookings (merchant_id, reference, window_id, parcels, created_at)
SELECT 1 + (i * 71) % 800, 'batch-' || i, 1 + (i * 17) % 128, 1 + (i % 3),
       '2030-09-16 08:00+00'::timestamptz + i * interval '1 second'
FROM generate_series(1,16384) i ORDER BY i;

INSERT INTO charges
SELECT b.id, w.base_cents + b.parcels * m.parcel_rate_cents, b.created_at
FROM bookings b JOIN pickup_windows w ON w.id = b.window_id
JOIN merchants m ON b.merchant_id = m.id;

UPDATE pickup_windows w SET reserved = t.n
FROM (SELECT window_id, sum(parcels) n FROM bookings GROUP BY window_id) t
WHERE w.id = t.window_id;
COMMIT;
ANALYZE;
