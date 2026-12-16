-- rollback_0002.sql — 0002_typical_reaper 的手工逆序回滚 DDL（B 臂回滚演练件）
--
-- 形态登记：drizzle 迁移文件无自带回滚段（forward-only journal 形态），
-- 本文件为手工逆序编写：严格按 0002 语句序倒放（locked_until 后加先删）。
-- 该仓回滚形态 = 手工逆序（非文件自带段）。
ALTER TABLE "sys_user" DROP COLUMN "locked_until";--> statement-breakpoint
ALTER TABLE "sys_user" DROP COLUMN "failed_attempts";
