-- Complete the existing published Microlearning rating feature without changing
-- historical ratings, actor isolation, one-rating-per-user, or value bounds.
ALTER TABLE engagement_ratings
    DROP CONSTRAINT engagement_ratings_target_type_check;
ALTER TABLE engagement_ratings
    ADD CONSTRAINT engagement_ratings_target_type_check
    CHECK (target_type IN ('knowledge', 'microlearning'));
