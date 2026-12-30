-- A group item may name one of the app's standard amal (fajr, tilawah, ...),
-- so phones link it to the item they already have instead of adding a
-- second one. Category places items without a key in the phone's list.
ALTER TABLE amal_items
    ADD COLUMN key text CHECK (key IS NULL OR key ~ '^[a-z][a-z0-9_]{0,39}$'),
    ADD COLUMN category text NOT NULL DEFAULT 'tazkiyah'
        CHECK (category IN ('fard_salah', 'jumuah', 'sunnah_salah', 'quran', 'dhikr', 'ilm_huquq', 'tazkiyah'));
