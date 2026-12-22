-- 文件：drizzle/0000_target_ddl.sql（关键段摘录）
-- ……（建表段前段略：oauth_access_token 与 oauth_client 的 CREATE TABLE）
CREATE TABLE IF NOT EXISTS "sys_user" (
	"id" uuid PRIMARY KEY DEFAULT uuid_generate_v4() NOT NULL,
	"username" varchar(64) NOT NULL,
	"password" varchar(255) NOT NULL,
	"email" varchar(128),
	"mobile" varchar(32),
	"status" smallint DEFAULT 1 NOT NULL,
	"created_at" timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
	"updated_at" timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);
--> statement-breakpoint
-- 2026-09-13 修复：client_id 被 6 表 FK 引用（42830），必须是 UNIQUE CONSTRAINT 且
-- 须在 FK ALTER 段之前建（此前在文件尾部且是 CREATE UNIQUE INDEX 形态，从零 replay 必炸）。
ALTER TABLE "oauth_client" ADD CONSTRAINT "uk_oauth_client_id" UNIQUE ("client_id");--> statement-breakpoint
-- ……（其余 CREATE TABLE 段略）
DO $$ BEGIN
 ALTER TABLE "sys_role" ADD CONSTRAINT "sys_role_tenant_id_tenant_id_fk" FOREIGN KEY ("tenant_id") REFERENCES "public"."tenant"("id") ON DELETE cascade ON UPDATE no action;
EXCEPTION
 WHEN duplicate_object THEN null;
END $$;
--> statement-breakpoint
-- ……（外键段其余 20 条 DO 块略）
CREATE UNIQUE INDEX IF NOT EXISTS "uk_tenant_user" ON "tenant_member" USING btree ("tenant_id","user_id");--> statement-breakpoint
CREATE INDEX IF NOT EXISTS "idx_tenant_member_tenant_id" ON "tenant_member" USING btree ("tenant_id");
-- ……（索引段其余条目略）

-- 文件：drizzle/0001_colorful_sugar_man.sql（全文）
-- 2026-09-13 no-op：本迁移原为 uk_oauth_client_id 的 INDEX→CONSTRAINT 换形。
-- 0000 已直接以 UNIQUE CONSTRAINT 形态建该列（且必须先于 FK ALTER 段，见 0000 内注释），
-- 从零 replay 时本迁移的两条语句会 2BP01（约束 backing index 不可 DROP INDEX）。
-- 改写时无任何库 apply 过 journal（saas_dev/test 皆 push 建，无 __drizzle_migrations）。

-- 文件：drizzle/0002_typical_reaper.sql（全文）
ALTER TABLE "sys_user" ADD COLUMN "failed_attempts" integer DEFAULT 0 NOT NULL;--> statement-breakpoint
ALTER TABLE "sys_user" ADD COLUMN "locked_until" timestamp with time zone;