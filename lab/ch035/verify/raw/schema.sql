-- ch035 缓存验证工程建库脚本（隔离库 x029_ch035_verify）
-- 口径：表结构对齐 ch020 verify（lab/ch020/verify/raw/schema.sql 同形态），
-- 镜像 saas-baseline DB-First 表集的最小子集（sys_role + sys_role_menu），
-- 列名与 saas-baseline/internal/gen/entity/sys_role.go / sys_role_menu.go 对齐。
-- 禁动 lab/ 下各章 saas-baseline / lab-baseline 冻结快照；本库独立，不共享 schema。
-- 段一（B1）由 _work/scripts/seed_ch035_db.py 执行；段二 Go 版 dbsetup 可复用本文件。

CREATE TABLE IF NOT EXISTS sys_role (
    id         uuid PRIMARY KEY,
    tenant_id  uuid NOT NULL,
    name       text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sys_role_menu (
    role_id uuid NOT NULL,
    menu_id uuid NOT NULL,
    PRIMARY KEY (role_id, menu_id)
);

CREATE INDEX IF NOT EXISTS idx_sys_role_tenant ON sys_role (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sys_role_menu_role ON sys_role_menu (role_id);
