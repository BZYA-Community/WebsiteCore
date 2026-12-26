-- IDs used by published material are stable. Hiding a label only affects new choices.
CREATE TABLE p_managed_label (
 id BIGSERIAL PRIMARY KEY,
 scope VARCHAR(16) NOT NULL CHECK(scope IN ('subject','article','program','project_tag','article_tag','topic','interest','skill')),
 code VARCHAR(40) NOT NULL,
 name VARCHAR(40) NOT NULL,
 english VARCHAR(80) NOT NULL DEFAULT '',
 sort INT NOT NULL DEFAULT 0 CHECK(sort BETWEEN 0 AND 9999),
 active BOOLEAN NOT NULL DEFAULT TRUE,
 revision INT NOT NULL DEFAULT 1 CHECK(revision>0),
 UNIQUE(scope,code)
);
CREATE UNIQUE INDEX p_managed_name ON p_managed_label(scope,lower(name));
CREATE SEQUENCE p_managed_subject_seq START 7 MAXVALUE 32767;
INSERT INTO p_managed_label (scope,code,name,english,sort) VALUES
 ('subject','1','智能体','Agents',10), ('subject','2','机器学习','Machine learning',20),
 ('subject','3','计算机视觉','Vision',30), ('subject','4','自然语言处理','Language',40),
 ('subject','5','人机交互','HCI',50), ('subject','6','游戏','Games',60),
 ('article','note','技术笔记','Tech notes',10), ('article','project','项目手记','Project journals',20),
 ('article','guide','学习指南','Guides',30), ('article','news','资讯访谈','News & interviews',40),
 ('article','essay','随笔','Essays',50),
 ('program','共学','共学','Study session',10), ('program','讨论','讨论','Discussion',20),
 ('program','老师分享','老师分享','Teacher talk',30), ('program','体验营','体验营','Camp',40),
 ('program','黑客松','黑客松','Hackathon',50);
INSERT INTO p_managed_label(scope,code,name,sort)
 SELECT DISTINCT 'program',category,category,90 FROM p_community_program ON CONFLICT DO NOTHING;
ALTER TABLE p_project DROP CONSTRAINT p_project_subject_check,
 ADD CONSTRAINT p_project_subject_check CHECK(subject>=0);
ALTER TABLE p_column DROP CONSTRAINT p_column_category_check;
ALTER TABLE p_column_submission DROP CONSTRAINT p_column_submission_category_check;

-- Orders store the accepted price. No shipping/child contact details or real API tokens.
CREATE TABLE p_reward_item (
 id BIGSERIAL PRIMARY KEY,
 name VARCHAR(80) NOT NULL,
 description VARCHAR(800) NOT NULL DEFAULT '',
 image TEXT NOT NULL DEFAULT '',
 category VARCHAR(16) NOT NULL CHECK(category IN ('merch','api','other')),
 cost INT NOT NULL CHECK(cost BETWEEN 1 AND 1000000),
 stock INT NOT NULL CHECK(stock BETWEEN 0 AND 1000000),
 per_user INT NOT NULL CHECK(per_user BETWEEN 1 AND 10000),
 active BOOLEAN NOT NULL DEFAULT FALSE,
 revision INT NOT NULL DEFAULT 1 CHECK(revision>0)
);
CREATE TABLE p_reward_order (
 id BIGSERIAL PRIMARY KEY,
 item_id BIGINT NOT NULL REFERENCES p_reward_item(id),
 user_id BIGINT NOT NULL REFERENCES p_user(id),
 request_key VARCHAR(64) NOT NULL,
 name VARCHAR(80) NOT NULL,
 cost INT NOT NULL CHECK(cost BETWEEN 1 AND 1000000),
 state VARCHAR(12) NOT NULL CHECK(state IN ('pending','fulfilled','cancelled')),
 created_on BIGINT NOT NULL,
 updated_on BIGINT NOT NULL,
 UNIQUE(user_id,request_key)
);
CREATE INDEX p_reward_order_member ON p_reward_order(user_id,item_id,state);
CREATE INDEX p_reward_order_pending ON p_reward_order(state,id DESC);
