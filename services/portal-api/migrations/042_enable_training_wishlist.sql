-- 042_enable_training_wishlist.sql
-- Fase A: Memperluas target bookmark (Koleksi Saya) untuk mendukung Wishlist Pelatihan (training_program).
ALTER TABLE engagement_bookmarks
    DROP CONSTRAINT IF EXISTS engagement_bookmarks_target_type_check;

ALTER TABLE engagement_bookmarks
    ADD CONSTRAINT engagement_bookmarks_target_type_check
    CHECK (target_type IN ('knowledge', 'microlearning', 'training_program'));
