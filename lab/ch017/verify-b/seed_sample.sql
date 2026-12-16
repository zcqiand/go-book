-- seed_sample.sql — ch017 B 臂回滚演练样本行（固定可读 UUID，家族 seed-db.mjs 口径）
--
-- 用途：数据保全对拍底料——回滚 0002 前后行数与存活列值逐一对拍。
-- 注意：failed_attempts / locked_until 是 0002 加列，回滚（DROP COLUMN）后
--       其列值随列消失属预期回滚语义；保全对拍对象 = 存活表行数与存活列。
INSERT INTO "oauth_client" ("client_id","client_secret","client_name","grant_types","redirect_uris") VALUES
  ('lab-management', 'drill-secret-not-real', 'ch017 drill client', 'client_credentials', 'http://localhost/callback');--> statement-breakpoint
INSERT INTO "tenant" ("id","tenant_key","name") VALUES
  ('11111111-1111-4111-8111-111111111101', 'ch017-acme', 'ACME ch017 drill'),
  ('11111111-1111-4111-8111-111111111102', 'ch017-globex', 'Globex ch017 drill');--> statement-breakpoint
INSERT INTO "sys_user" ("id","username","password","email","failed_attempts","locked_until") VALUES
  ('22222222-2222-4222-8222-222222222101', 'ch017-alice', 'pw-drill-alice', 'alice@ch017 drill.invalid', 2, NULL),
  ('22222222-2222-4222-8222-222222222102', 'ch017-bob',   'pw-drill-bob',   NULL,                     0, NULL),
  ('22222222-2222-4222-8222-222222222103', 'ch017-carol', 'pw-drill-carol', 'carol@ch017 drill.invalid', 5, '2026-12-16T15:30:00Z');--> statement-breakpoint
INSERT INTO "sys_role" ("id","tenant_id","client_id","role_code","role_name","is_preset") VALUES
  ('33333333-3333-4333-8333-333333333101', '11111111-1111-4111-8111-111111111101', 'lab-management', 'admin', 'ch017 drill admin', true);
