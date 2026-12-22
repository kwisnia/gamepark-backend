-- Enable trigram similarity/ILIKE acceleration
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Composite primary keys on join/vote/completion tables (safe if already present)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'review_helpfuls'::regclass AND contype = 'p') THEN
        ALTER TABLE review_helpfuls ADD PRIMARY KEY (review_id, user_id);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'discussion_scores'::regclass AND contype = 'p') THEN
        ALTER TABLE discussion_scores ADD PRIMARY KEY (discussion_id, user_id);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'post_scores'::regclass AND contype = 'p') THEN
        ALTER TABLE post_scores ADD PRIMARY KEY (post_id, user_id);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'followings'::regclass AND contype = 'p') THEN
        ALTER TABLE followings ADD PRIMARY KEY (user_id, followed);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'achievement_completions'::regclass AND contype = 'p') THEN
        ALTER TABLE achievement_completions ADD PRIMARY KEY (user_id, achievement_id);
    END IF;
END $$;

-- Secondary lookup indexes on composite PK tables
CREATE INDEX IF NOT EXISTS idx_review_helpfuls_user_id ON review_helpfuls(user_id);
CREATE INDEX IF NOT EXISTS idx_discussion_scores_user_id ON discussion_scores(user_id);
CREATE INDEX IF NOT EXISTS idx_post_scores_user_id ON post_scores(user_id);
CREATE INDEX IF NOT EXISTS idx_followings_followed ON followings(followed);
CREATE INDEX IF NOT EXISTS idx_achievement_completions_achievement_id ON achievement_completions(achievement_id);

-- IGDB child foreign-key indexes
CREATE INDEX IF NOT EXISTS idx_covers_game_id ON covers(game_id);
CREATE INDEX IF NOT EXISTS idx_screenshots_game_id ON screenshots(game_id);
CREATE INDEX IF NOT EXISTS idx_artworks_game_id ON artworks(game_id);
CREATE INDEX IF NOT EXISTS idx_game_videos_game_id ON game_videos(game_id);
CREATE INDEX IF NOT EXISTS idx_involved_companies_game_id ON involved_companies(game_id);
CREATE INDEX IF NOT EXISTS idx_involved_companies_company_id ON involved_companies(company_id);
CREATE INDEX IF NOT EXISTS idx_release_dates_game_id ON release_dates(game_id);
CREATE INDEX IF NOT EXISTS idx_release_dates_platform_id ON release_dates(platform_id);
CREATE INDEX IF NOT EXISTS idx_external_games_game_id ON external_games(game_id);
CREATE INDEX IF NOT EXISTS idx_game_age_ratings_game_id ON game_age_ratings(game_id);

-- Reverse index for similar games UNION ALL lookup
CREATE INDEX IF NOT EXISTS idx_game_similar_games_reverse ON game_similar_games(similar_game_id, game_id);

-- Games search, filter, and sort indexes
CREATE INDEX IF NOT EXISTS idx_games_name_lower_trgm ON games USING GIN (LOWER(name) gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_games_category_id ON games(category_id);
CREATE INDEX IF NOT EXISTS idx_games_agg_rating_sort ON games(aggregated_rating DESC, aggregated_rating_count DESC, id ASC);
CREATE INDEX IF NOT EXISTS idx_games_rating_sort ON games(rating DESC, rating_count DESC, id ASC);
CREATE INDEX IF NOT EXISTS idx_games_first_release_date ON games(first_release_date DESC, aggregated_rating_count DESC, id ASC);

-- Application table indexes
CREATE INDEX IF NOT EXISTS idx_game_reviews_game_created ON game_reviews(game, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_game_reviews_creator_created ON game_reviews(creator, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_game_discussions_game_created ON game_discussions(game, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_game_discussions_creator_created ON game_discussions(creator_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_discussion_posts_disc_orig_created ON discussion_posts(discussion_id, original_post_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_discussion_posts_orig_created ON discussion_posts(original_post_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_user_activities_user_created ON user_activities(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_messages_sender_receiver_created ON messages(sender_id, receiver_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_messages_receiver_sender_created ON messages(receiver_id, sender_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_profiles_user_id ON user_profiles(user_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_game_lists_owner ON game_lists(owner);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_lower ON users(LOWER(username)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_username_lower_trgm ON users USING GIN (LOWER(username) gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_achievements_condition_type ON achievements(condition_type);
