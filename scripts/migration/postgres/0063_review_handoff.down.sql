-- Keep pending escalations subject to review when reverting the policy.
UPDATE p_review_task SET ai_required=true, handoff_reason='', assignee_id=0, assigned_on=0, deadline_on=0
 WHERE handoff_reason<>'' AND NOT ai_discussion AND state='pending';
UPDATE p_review_task SET ai_required=false, ai_lease_token='', ai_retry_on=0 WHERE ai_discussion;
ALTER TABLE p_review_task DROP CONSTRAINT ck_review_handoff, DROP COLUMN handoff_reason, DROP COLUMN ai_discussion;
