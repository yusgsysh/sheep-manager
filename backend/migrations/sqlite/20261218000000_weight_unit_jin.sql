-- 20261218000000_weight_unit_jin.sql
-- Unify weight quantities on jin (500g). Existing kilogram rows are converted
-- exactly: quantity * 2 and unit price / 2 (rounded half up to the cent).
UPDATE economic_transactions
   SET quantity_milli = quantity_milli * 2,
       unit_price_cents = CASE
           WHEN unit_price_cents > 0 THEN (unit_price_cents + 1) / 2
           ELSE unit_price_cents
       END,
       quantity_unit = 'jin'
 WHERE quantity_unit IN ('kg', '公斤');

-- Very early records may have used grams; 1 jin = 500 g.
UPDATE economic_transactions
   SET quantity_milli = (quantity_milli + 250) / 500,
       unit_price_cents = CASE
           WHEN unit_price_cents > 0 THEN unit_price_cents * 500
           ELSE unit_price_cents
       END,
       quantity_unit = 'jin'
 WHERE quantity_unit IN ('g', '克');
