-- The private status endpoint polls by author even if they have never
-- submitted anything. The existing queue index starts with reviewer state.
CREATE INDEX idx_review_updates_author ON p_review_task(author_id, state, id) INCLUDE(kind);
