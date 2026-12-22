-- 教学片段——非仓内文件：迁移工具两条路线对照；手写侧为教学示例，工具侧对应清单 17-1 与清单 17-2 的实码面

-- 路线一：手写序列（教学示例）
-- V001__init.sql、V002__add_lock_columns.sql 自行编号、自行排序，
-- 每个迁移必须手工配对回滚段，漏写即留下不可回滚的演进位：
-- V002 up：
ALTER TABLE sys_user ADD COLUMN failed_attempts integer DEFAULT 0 NOT NULL;
ALTER TABLE sys_user ADD COLUMN locked_until timestamptz;
-- V002 down（手写维护，漏写则该演进位不可回滚）：
ALTER TABLE sys_user DROP COLUMN locked_until;
ALTER TABLE sys_user DROP COLUMN failed_attempts;

-- 路线二：drizzle 工具化（本书口径）
-- up 段由 drizzle-kit 对比 snapshot 与 schema.ts 自动 generate（0002 两语句）；
-- journal 自动记账（idx/when/tag/breakpoints），snapshot 逐位存证；
-- 不生成 down 段：回滚采用手工逆序（见 17.5 节演练形态）；
-- 契约面：扩展前置（uuid-ossp）、__drizzle_migrations tracking、
--          从零重放的约束建序（uk_oauth_client_id 须先于 FK ALTER 段）。