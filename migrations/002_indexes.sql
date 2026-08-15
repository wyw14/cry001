CREATE INDEX IF NOT EXISTS idx_cards_workspace_status ON cards(workspace_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_cards_creator ON cards(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_cards_tags ON cards USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_card_time ON comments(card_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_workspace_time ON audit_events(workspace_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
