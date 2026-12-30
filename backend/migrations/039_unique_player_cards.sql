-- 039_unique_player_cards.sql
-- Consolidate any duplicate (account_id, card_id, foil_level, is_tradeable) rows
-- by summing quantity into the earliest row before enforcing a unique bucket index.

WITH ranked AS (
    SELECT id,
           FIRST_VALUE(id) OVER (
               PARTITION BY account_id, card_id, foil_level, is_tradeable
               ORDER BY obtained_at ASC, id ASC
           ) AS keep_id,
           SUM(quantity) OVER (
               PARTITION BY account_id, card_id, foil_level, is_tradeable
           ) AS total_qty,
           MAX(card_xp) OVER (
               PARTITION BY account_id, card_id, foil_level, is_tradeable
           ) AS max_xp,
           MAX(trade_locked_until) OVER (
               PARTITION BY account_id, card_id, foil_level, is_tradeable
           ) AS max_lock,
           COUNT(*) OVER (
               PARTITION BY account_id, card_id, foil_level, is_tradeable
           ) AS bucket_cnt
    FROM player_cards
),
updated AS (
    UPDATE player_cards pc
    SET quantity = r.total_qty,
        card_xp = r.max_xp,
        trade_locked_until = r.max_lock
    FROM ranked r
    WHERE pc.id = r.id
      AND r.id = r.keep_id
      AND r.bucket_cnt > 1
    RETURNING pc.id
)
DELETE FROM player_cards pc
USING ranked r
WHERE pc.id = r.id
  AND r.id <> r.keep_id;

CREATE UNIQUE INDEX IF NOT EXISTS uq_player_cards_bucket
    ON player_cards (account_id, card_id, foil_level, is_tradeable);
