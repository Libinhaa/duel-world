-- =============================================
-- 020_card_i18n_texts.sql
-- Store official localized Yu-Gi-Oh! card names & effect descriptions
-- in Portuguese (PT-BR) and Spanish (ES), while preserving canonical English
-- in cards.name / cards.description for backend battle rule resolution.
-- =============================================

ALTER TABLE cards
    ADD COLUMN IF NOT EXISTS name_pt        VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS name_es        VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS description_pt TEXT         NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS description_es TEXT         NOT NULL DEFAULT '';
