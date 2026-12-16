# ch016 实测回执 A 臂：五表建模与隔离查询实码走读（静态零运行时）

- 日期：2026-12-16
- 执行：coder 实测臂 A（零构建、零运行时、零 DB 触达、零起服）
- 快照根：`D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch016\`
- 源 tag：saas-identity-platform-go@v0.2.6-20261215（本臂只走读 saas 仓；lab 仓非本臂对象）
- 本回执唯一事实源；案例仓工作树零触达（只 git archive/show/rev-parse/ls-tree 只读）
- 行号口径：全部=快照实件行号（对拍通过后快照即 tag 真值）

## 0. 快照重建与对拍（先于一切走读）

1. 全新重建（零复用 ch014/ch015 快照）：
   `git -C D:\qiand-life\1-projects\xr-code-suite\output\saas-identity-platform-go -c core.autocrlf=false archive v0.2.6-20261215 | tar -x -C saas-baseline`
   （`-c core.autocrlf=false` 前置，lessons/coder.md 第 9 条；快照目录零构建零改写，纯走读）
2. go.mod 对拍：tag `git show` sha256 = `9074a1e6330a59a75f5f859d0a27df4a36ec8cf28b251656f4ad7d43c6aa411e`，快照实件同值，PASS；blob hash 双侧 `ceec1bb1a0be0cebbcc02c33d5671a8c9c45084d`（= `git rev-parse v0.2.6-20261215:go.mod`），PASS。与 ch015 回执记录的 saas 值逐字一致（同 tag 复抽稳定性旁证）。
3. 全树 blob 对拍（`git ls-tree -r` 第 3 列 vs `git hash-object` 逐文件，脚本=ch016/verify_snapshot.py）：entries=152 match=152 missing=0 differ=0 extra=0，**TREE_FAIL=0**。
4. 结论：快照与 tag 树逐字节相等，快照内所有摘录即 tag 真值。

## 1. 五张核心表模型（真位=internal/gen/entity/，scaffold 生成件）

五件全部为 `scripts/scaffold-models.mjs` DB-First 生成（各文件头 :1-7 注释原文：schema SSOT=saas shared drizzle，本仓禁 migrate/seed；禁手改，L4.codegen.idempotent strict 复跑字节比对会暴露手改）。表名经 `TableName()` 显式钉死（各文件末行注释原文「默认蛇形复数会错，显式钉死」）。

### 1.1 sys_user（sys_user.go，struct :16-27，TableName :30）

| Go 字段 | Go 类型 | gorm 标签（逐字） | 实件行 |
|---|---|---|---|
| Id | string | `column:id;type:uuid;primaryKey` | :17 |
| Username | string | `column:username` | :18 |
| Password | string | `column:password` | :19 |
| Email | *string | `column:email` | :20 |
| Mobile | *string | `column:mobile` | :21 |
| Status | int16 | `column:status` | :22 |
| CreatedAt | time.Time | `column:created_at` | :23 |
| UpdatedAt | time.Time | `column:updated_at` | :24 |
| FailedAttempts | int32 | `column:failed_attempts` | :25 |
| LockedUntil | *time.Time | `column:locked_until` | :26 |

要点：uuid 列以 `string` 承载（`type:uuid` 标签声明列型，Go 侧无 uuid 库依赖）；可空列=指针类型（*string / *time.Time）；Status=int16；**无 tenant_id 列**（全局用户表）；failed_attempts/locked_until 为 ch014 失败锁定链的落表列。

### 1.2 tenant_member（tenant_member.go，struct :16-25，TableName :28）

| Go 字段 | Go 类型 | gorm 标签 | 实件行 |
|---|---|---|---|
| Id | string | `column:id;type:uuid;primaryKey` | :17 |
| TenantId | string | `column:tenant_id;type:uuid` | :18 |
| UserId | string | `column:user_id;type:uuid` | :19 |
| MemberName | *string | `column:member_name` | :20 |
| IsOwner | bool | `column:is_owner` | :21 |
| Status | int16 | `column:status` | :22 |
| CreatedAt | time.Time | `column:created_at` | :23 |
| UpdatedAt | time.Time | `column:updated_at` | :24 |

要点：租户归属列=`tenant_id`（uuid）+ 全局用户外联列 `user_id`——(tenant_id, user_id) 是成员寻址键（service :28 复合 Where 逐字印证）。

### 1.3 tenant_member_role（tenant_member_role.go，struct :15-18，TableName :21）

| Go 字段 | Go 类型 | gorm 标签 | 实件行 |
|---|---|---|---|
| MemberId | string | `column:member_id;type:uuid;primaryKey` | :16 |
| RoleId | string | `column:role_id;type:uuid;primaryKey` | :17 |

要点：**复合主键**（文件头 :9-10 注释原文「复合主键（member_id + role_id）：GORM 多 primaryKey 字段即联合主键；手写层 upsert/delete 按两列定位」）。RBAC 成员-角色=联结表逐行落表，非数组列。

### 1.4 sys_role（sys_role.go，struct :16-27，TableName :30）

| Go 字段 | Go 类型 | gorm 标签 | 实件行 |
|---|---|---|---|
| Id | string | `column:id;type:uuid;primaryKey` | :17 |
| TenantId | string | `column:tenant_id;type:uuid` | :18 |
| ClientId | string | `column:client_id` | :19 |
| RoleCode | string | `column:role_code` | :20 |
| RoleName | string | `column:role_name` | :21 |
| Description | *string | `column:description` | :22 |
| IsPreset | bool | `column:is_preset` | :23 |
| Status | int16 | `column:status` | :24 |
| CreatedAt | time.Time | `column:created_at` | :25 |
| UpdatedAt | time.Time | `column:updated_at` | :26 |

要点：租户归属列 tenant_id + 应用归属列 client_id（string code 非 uuid）。

### 1.5 tenant_application（tenant_application.go，struct :16-23，TableName :26）

| Go 字段 | Go 类型 | gorm 标签 | 实件行 |
|---|---|---|---|
| Id | string | `column:id;type:uuid;primaryKey` | :17 |
| TenantId | string | `column:tenant_id;type:uuid` | :18 |
| ClientId | string | `column:client_id` | :19 |
| Status | int16 | `column:status` | :20 |
| ExpireTime | *time.Time | `column:expire_time` | :21 |
| CreatedAt | time.Time | `column:created_at` | :22 |

要点：**无 updated_at 列**（五表中唯一）；租户归属 tenant_id + 应用锚 client_id。client_id 关联面=oauth_client.client_id（service Subscribe :62 先撞 `Where("client_id = ?", clientID)` 校验存在性→404；dup 预检 :73-74 复合 `tenant_id = ? AND client_id = ?`→400）。

### 1.6 数组语义列实况（写作硬口径判例）

- 五张核心表 **零数组语义列**：`gorm type:*[]*` 全树 grep 零命中；entity 包 `[]string` 等切片字段零命中。exec 预记的「text[]/uuid[] 列」在冻结 tag 五表实况**无实存列**。
- `roleIds` 数组语义的真实承载（逐字实锚）：`internal/impl/service/family/member_views.go:13-26` `RoleIds(db, memberID) ([]string, error)` —— `db.Model(&entity.TenantMemberRole{}).Where("member_id = ?", memberID).Order("role_id").Pluck("role_id", &ids)`，即 **tenant_member_role 联结表 + 读时 Pluck []string**。三处同源（:4-5 注释原文「members 视图 / login.availableTenants / me）：member_role join 原样，不按 sys_role.tenant_id 过滤——赋权端点负责只收本租户 role」）。
- 禁替写手编造：**现行承载=联结表+Pluck，非 pq.StringArray，非 text[] 列**。pq.StringArray 只能以「教学片段·写作期引入」名义出现（exec source_annotation 口径），禁以实码清单名义出现。

## 2. 三域查询实码位（fn 绑定禁另指，逐域隔离模式）

公共入口：api 层每 handler 先 `s.guardTenant(w, r)`（tenant_members_impl.go:31-42：`s.auth` 守卫 → `auth.WithClaims` 入 context → `auth.RequirePathTenant(r)`）；`RequirePathTenant`（auth/tenant_guard.go:60-70）逐字：`claims["tenant_id"]` vs `r.PathValue("tenantId")` 不一致 → 403（注释「镜像 rails verify_path_tenant!」）。即**中间件层做「路径租户=令牌租户」缝校验，查询层做数据过滤，两层缺一不可**。

### 2.1 成员域（M00.F02.I01 列表 / I03 详情）

- 实码位：api=internal/impl/api/tenant_members_impl.go（I01=:74-95 TenantMembersListTenantUsers，I03=:137-150 TenantMembersGetTenantUser）；service=internal/impl/service/tenant_members_service.go。
- 列表隔离（service List :48-49，逐字）：
  ```go
  q := s.DB.Where("tenant_id = ?", tenantID)
  ```
  total=过滤后 Count :54；窗口排序 `Order("created_at DESC, id ASC")` :58；member 无对应 user 行条目被滤掉 :47/:78-81。
- 详情隔离（locateMember :26-28，逐字）：
  ```go
  err := s.DB.Where("tenant_id = ? AND user_id = ?", tenantID, userID).First(&member).Error
  ```
  **复合 Where 一步定位**——查不到即 404，无跨租户漏判面（隔离条件在 SQL 内，非取回后比对）。
- 跨租户防泄实例：AssignRoles :213 `Where("tenant_id = ? AND id IN ?", tenantID, roleIDs).Pluck("id", &validIDs)`——外来/未知 roleId 静默忽略（:202 注释原文）。

### 2.2 角色域（M00.F03.I01 列表 / I03 详情）

- 实码位：api=internal/impl/api/tenant_roles_impl.go（I01=:15-33 TenantRolesListSysRoles，I03=:61-75 TenantRolesGetSysRole）；service=internal/impl/service/tenant_roles_service.go。
- 列表隔离（service List :55-56，逐字）：`q := s.DB.Where("tenant_id = ?", tenantID)`；无显式排序（Count+Limit/Offset）；clientId 参数被忽略（:54 注释原文）。
- 详情隔离=**第二形态：先按 id 取回、再内存比对**（locateRole :39-51，逐字）：
  ```go
  err := s.DB.Where("id = ?", roleID).First(&role).Error
  ...
  if role.TenantId != tenantID {
      return nil, familyerrors.ErrNotFound("role not in tenant")
  }
  ```
  文件头 :4 注释原文「role.tenant_id != path tenantId → 404（不泄露跨租户存在性）」——比不上（跨租户）与不存在同回 404。**这是与成员域「复合 Where 一步定位」并存的第二种隔离模式，正文可作两种写法的对照素材。**

### 2.3 租户应用域（M00.F05.I01 列出）

- 实码位：api=internal/impl/api/tenant_applications_impl.go（I01=:15-33 TenantApplicationsListTenantApplications；文件头 :2 注释原文「clientId 是 string code 非 UUID」——**应用域无 checkUUID**）；service=internal/impl/service/tenant_applications_service.go。
- 列表隔离（service List :36-37，逐字）：`q := s.DB.Where("tenant_id = ?", tenantID)`；无显式排序（:35 注释原文「rails render_paginated 镜像：无显式排序」——与成员域显式 Order 形成对照）。
- app_code/client_id 关联面：client_id 为业务 code（string），存在性锚=oauth_client（Subscribe :62）；(tenant_id, client_id) 复合定位贯穿 Subscribe dup 预检 :73-74 / Update :99 / Remove :130-131，逐字均为 `Where("tenant_id = ? AND client_id = ?", tenantID, clientID)`。

### 2.4 跨租户漏判核查结论

三域列表全部 `Where("tenant_id = ?")` 查询层隔离（隔离条件进 SQL）；详情两条路径（成员=SQL 内复合条件；角色=取回后比对同 404）均不泄露跨租户存在性；应用域复合 (tenant_id, client_id) 全链一致。**未发现跨租户漏判**。已知边界如实登记：member_views.go RoleIds join 不过滤 sys_role.tenant_id（:4-5 注释原文，防泄靠赋权端点只收本租户 roleId，见 2.1 AssignRoles）——写手引用时按原注释口径，禁改述为「join 已过滤」。

## 3. lib/pq 实况（exec 预记「未引入」，实证如下）

- 全树 grep `pq\.` 与 `lib/pq`（--include="*.go"）：**零命中**。
- go.mod 依赖行：仅 `gorm.io/driver/postgres v1.6.3`（:10）+ `gorm.io/gorm v1.31.2`（:11），无 lib/pq 行。
- version-lock.json lib_pq 条目（:62）：`"pinned": "github.com/lib/pq（版本未钉——冻结 tag go.mod 暂未引入）"`——与实况一致。
- 结论：冻结 tag 实况未引入 lib/pq；模型数组语义列现行承载=联结表+Pluck（见 1.6）。书稿禁冒述「已在用 pq.StringArray」。

## 4. 版本面（逐字）

- go.mod:3 `go 1.26.0` == version-lock tech_stack.go == exec version_refs。
- go.mod:10 `gorm.io/driver/postgres v1.6.3`、:11 `gorm.io/gorm v1.31.2` == version-lock gorm 条目 `gorm.io/gorm v1.31.2 + gorm.io/driver/postgres v1.6.3` == exec version_refs。
- 源 tag 逐字：`v0.2.6-20261215`。

## 5. 禁锚核查

- `M01.F05.I01`：全树 grep 零命中——全书禁锚零出现，PASS。
- `~~~~` 废弃行标记：全树 grep 零命中——无可废弃行混淆，PASS。

## 6. 纪律自检

- 案例仓工作树零读零改（全部经 git archive/show/rev-parse/ls-tree 只读对象）。
- 快照目录零构建零改写（未跑 go build/test/mod tidy；verify_snapshot.py 纯读）。
- 零运行时零 DB 零起服。
- 台账段=case-anchor-report.md「ch016 实测形态读数登记（A 臂）」（写作面摘要，本回执唯一事实源）。

交付位置：code/go-book/lab/ch016/（receipt-a.md + verify_snapshot.py + saas-baseline 152 件）。
