# ch018 实测臂 A 回执——四跳关联结构静态走读（零运行时零 DB）

源仓=saas-identity-platform-go，tag=`v0.2.6-20261215`（commit `acd71a740df7769f710baa144d102078efb3d4be`），快照=`lab/ch018/saas-baseline/`（全新重建）。本臂零构建零运行时零 DB，全部读数=快照实件静态走读。

## §0 快照对拍

- 重建命令：`git -C <saas-go 仓> -c core.autocrlf=false archive v0.2.6-20261215 | tar -x`（lessons 第 9 条，autocrlf 禁转换）。
- 对拍引擎=`lab/ch018/verify_snapshot.py`（复用 ch017 版，仅改 REPO/TAG/SNAP 三常量，纯读零改写）。
- 读数：`go.mod tag_sha256 = 9074a1e6330a59a75f5f859d0a27df4a36ec8cf28b251656f4ad7d43c6aa411e` = `snap_sha256` 相等，`GOMOD_MATCH = PASS`；blob `ceec1bb1a0be0cebbcc02c33d5671a8c9c45084d` 双侧相等。
- 全树：`tree entries=152 match=152 missing=0 differ=0 extra=0`，`TREE_FAIL = 0`。**fail=0，继续走读**。
- 快照目录零构建零 `-mod=mod`（lessons 第 8 条），零文件改写。

## §1 fn 两绑定实码位（行号=快照实件行号）

### M04.F04.I08 当前用户有效菜单（四跳 join 主样本·查询）

| 面 | 实码位 | 逐字 |
|---|---|---|
| handler | internal/impl/api/me_impl.go:52-64 `func (s *Server) MeGetMyMenus` | 头注释 :51 `// MeGetMyMenus GET /api/v1/me/menus —— 有效菜单树（M04.F04.I08）。` |
| service | internal/impl/service/me_service.go:85-123 `func (s *MeService) GetMyMenus(userID string)` | 头注释 :82-84 逐字：`// GetMyMenus 当前用户有效菜单（M04.F04.I08）：member(全量)→member_role→role_menu→sys_menu→按 clientId 分组建树。根 parentId 零 UUID → 键剔除；孤儿（parent 不在授权集）提升为 root；仅根层按 sort_order 升序，子层不再排序。` |
| 路由 | internal/gen/api/gen_api.go:2550 | `m.HandleFunc(http.MethodGet+" "+options.BaseURL+"/api/v1/me/menus", wrapper.MeGetMyMenus)` |
| 接口声明 | gen_api.go:793（ServerInterface 成员）；参数型 gen_api.go:534-535 `MeGetMyMenusParams{ClientId *string}` | — |

**标注无对调**：impl 注释 I08 与 function-tree（docs/functions/function-tree.md）一致。quirk（写作可用）：handler :52 接收 `params` 但 :58 只传 `sub`——**契约面 `clientId` 过滤参数在实现中被忽略**，service 全量取回后按 `m.ClientId` 分组建树（me_service.go:114-117）；测试旁证 me_feature_test.go:5「menus 按 client 分组建树（根 parentId 零 UUID → 键剔除」。

### M00.F04.I02 角色已授权菜单查询（exec 定位=N+1 复现对照样本）

| 面 | 实码位 | 逐字 |
|---|---|---|
| handler | internal/impl/api/tenant_roles_impl.go:115-128 `func (s *Server) TenantRoleMenusListSysRoleMenus` | 头注释 :114 `// TenantRoleMenusListSysRoleMenus GET .../roles/{roleId}/menus —— 当前授权集（M00.F04.I03）。` |
| service | internal/impl/service/tenant_role_menus_service.go:40-59 `func (s *TenantRoleMenusService) List(tenantID, roleID string)` | 头注释 :39 `// List 当前授权集（menu_id 升序）。`；文件头 :3-5 `// tenant_role_menus_service.go — 角色菜单授权语义（镜像 rails TenantRoleMenusController，M00.F04.I02/I03/I04）。聚合视图 RoleMenuGrant：{ roleId, tenantId, menuIds(升序), updatedAt(=sys_role.updated_at) }。` |
| 路由 | gen_api.go:2572-2574 三行 | `DELETE/GET/PUT .../api/v1/tenants/{tenantId}/roles/{roleId}/menus` → `TenantRoleMenusClearSysRoleMenus` / `TenantRoleMenusListSysRoleMenus` / `TenantRoleMenusSetSysRoleMenus` |
| 接口声明 | gen_api.go:859/862/865 | — |

### §6 前置裁决——impl 注释 fn-ID 标注对调坐实（function-tree.md 为权威）

handoff function_tree（handoff/saas-identity-platform-go.json）逐字：`[27] M00.F04.I02 角色已授权菜单查询 已上线`、`[28] M00.F04.I03 整批设置角色菜单 已上线`、`[71] M04.F04.I08 当前用户有效菜单 已上线`。function-tree.md:132-133 逐字同向：I02=「查看角色当前已分配的菜单 ID 列表（用于 UI 勾选回显；`tenant-role-menus.tsp:9`）」、I03=「用菜单 ID 集合覆盖角色菜单授权（PUT 全量替换；`tenant-role-menus.tsp:17`）」。

**对调实况**：快照 impl 注释（tenant_roles_impl.go:114/130）把 List(GET 查询) 标成 I03、Set(PUT 全量替换) 标成 I02——与 function-tree.md 相反。ch017 判例口径同向：exec `name` 为真（「角色已授权菜单查询」绑定 I02 与 function-tree 一致）；**仓内 impl 注释自身标注对调**，正文引 fn-ID 以 function-tree.md 为准、引实码行号照抄快照（实码错标不改写，写作标注「快照实件注释标注与 function-tree 对调」即可）。M00.F04.I04=Clear（tenant_roles_impl.go:152-164 注释 :151「幂等 204（M00.F04.I04）」，此条 impl 标注与 function-tree.md:134 一致）。

## §2 四跳关联结构 + 现行查询形态裁决

### 四表桩（internal/gen/entity/，DB-First 生成件逐字要点）

| 跳 | 实体 | 关键列 | 备注 |
|---|---|---|---|
| 1 | TenantMember（tenant_member.go:16-25） | Id/TenantId/UserId/MemberName*/IsOwner/Status(int16)/CreatedAt/UpdatedAt | TableName 显式钉死 `tenant_member`（:28） |
| 2 | TenantMemberRole（tenant_member_role.go:15-18） | 仅两列 MemberId+RoleId，**复合主键** | 桩头 :9-10「复合主键（member_id + role_id）：GORM 多 primaryKey 字段即联合主键；手写层 upsert/delete 按两列定位」 |
| 3 | SysRoleMenu（sys_role_menu.go:15-18） | 仅两列 RoleId+MenuId，**复合主键** | 同上（:9-10） |
| 4 | SysMenu（sys_menu.go:16-29） | Id/ClientId/**ParentId(uuid)**/Title/Type(int16)/Path*/Component*/Perms*/Icon*/SortOrder(int32)/Status/CreatedAt | 无 UpdatedAt；无层级物化字段 |

（旁涉 SysRole 桩：Id/TenantId/ClientId/RoleCode/RoleName/Description*/IsPreset/Status/双时间戳——locateRole 用。）

### sys_menu 树形态裁决

- **邻接表形态**：`parent_id` 单列自引用，根=`rootMenuID` 常量 `"00000000-0000-0000-0000-000000000000"`（me_service.go:20-21，注释「rails SysMenu::ROOT_MENU_ID 同值：零 UUID」）。
- **零层级物化**：无 depth/level/path/ancestors 列——整棵子树关系只存在于内存装配（buildMenuTree me_service.go:146-171：nodes map 两次遍历；孤儿 `parent, ok := nodes[m.ParentId]; if !ok` 提升为 root :158-162；仅根层 `sort.SliceStable` 按 sort_order :165-169，**子层不排序**）。
- client_id 分组键在 SysMenu 行内（ClientId 列），menu 本身不带租户维度（全局菜单池，授权才可见）。

### 现行查询形态裁决（本臂头号结论）

**全仓非测试 Go 代码 `Preload`/`Joins(` 零命中**（grep 全 internal/ 实测，含 api/service/auth/render/errors/ids 全层）——「谁已在用 Preload/Joins」答案=**无人在用**。两 fn 现行形态：

1. **M04.F04.I08 GetMyMenus = 固定 4 条分段查询（Pluck→Pluck→Distinct Pluck→Find）**，逐段逐字：
   - :87-88 `s.DB.Model(&entity.TenantMember{}).Where("user_id = ?", userID).Pluck("id", &memberIDs)`
   - :95-96 `s.DB.Model(&entity.TenantMemberRole{}).Where("member_id IN ?", memberIDs).Pluck("role_id", &roleIDs)`
   - :103-104 `s.DB.Model(&entity.SysRoleMenu{}).Where("role_id IN ?", roleIDs).Distinct().Pluck("menu_id", &menuIDs)`
   - :111 `s.DB.Where("id IN ?", menuIDs).Find(&menus)`
   - 每跳一次 DB 往返、每跳间空集短路返回空 map（:91/99/107）。**条数恒 4，不随数据量增长——非教科书 N+1，是「常数条多查询」形态**（教学定位：四跳四查可合并为单条四跳 join 或 Preload 链，往返与过滤后置仍省）。
2. **M00.F04.I02 List = 固定 2 条**：locateRole :26 `Where("id = ?", roleID).First(&role)` + :46-47 `Where("role_id = ?", role.Id).Order("menu_id").Pluck("menu_id", &menuIDs)`。**非 N+1**；且返回形状是 menu_ids 扁平数组（RoleMenuGrant 聚合视图），不建树。

**逐行循环=N+1 现状样本的真实落位（两处，均不在 I02 查询路径）**：

- **M00.F04.I03 Set（写路径，tenant_role_menus_service.go:87-98）**：`for _, mid := range requested` 循环体内每 menu 一条 COUNT（:89-90 `Where("role_id = ? AND menu_id = ?", locked.Id, mid).Count(&n)`）+ 命中零才 INSERT（:94）——N 个待设菜单≈2N 条 SQL，教科书 N+1 形态；事务包裹（:72 Transaction）+ role 行锁（:74 `clause.Locking{Strength: "UPDATE"}`）。
- **MeService.ListMyTenants（me_service.go:65-80，非绑定 fn，whoami 同族）**：`for i := range members` 循环调 `family.Membership(s.DB, &members[i])`（:72-73），内部每 member 一条 `RoleIds` Pluck（family/member_views.go:14-26）——1+N 形态；同构循环还在 MembershipsFor（member_views.go:46-60，Whoami 消费）。

**对 exec 的含义（候 planner，详 §6）**：exec 将 I02 定位为「N+1 复现对照样本」，但 I02(List) 实码是固定 2 条非 N+1；若「N+1 复现清单」须锚绑定 fn 实码，可用的 N+1 现状样本=I03(Set 逐行循环，绑定文件内) 或 ListMyTenants（非绑定）；或以 GetMyMenus 四跳四查为「往返放大」样本（教学上可如实定位为「固定 4 条、未用 join/预加载、树在内存拼」——不是「上百条 SQL」）。exec `dopamine_hook`「一条菜单树查询发了上百条 SQL」与快照实码不符——GetMyMenus 恒 4 条；上百条形态只能来自 Set 逐行循环（菜单数大时）或 ListMyTenants（member 数大时），写作叙事锚须换。

## §3 改造候选面侦察

- **entity 桩零 GORM association 标签**：四桩逐字段核对，无 `foreignKey:`/`many2many:`/`preload:` 任何标签，仅 `column:/type:/primaryKey`——**Preload 路线在快照实体上无载体，须验证工程内定义增强实体**（同列名复合键+association 标签的教学片段级实体），或维持分段查询改单条手写 join。
- **桩头禁改硬门**（tenant_member.go:3-5 逐字）：「由 information_schema 反推生成——禁手改，L4.codegen.idempotent strict 复跑字节比对会暴露手改。手写 repository/常量/领域方法写在 internal/impl/ 层」→ 教学增强实体必须落在 impl 层或独立验证工程，禁回写 entity 桩。
- **手写 join 仓内旁证=零**：`Joins(`/`Raw(`/`Exec(` 非 test 零命中（Pluck/Distinct 有 6 处命中，见 §2）——手写 join 改造清单在绑定仓内无可旁照的既有 Joins 用法，实锚标注应为「仓内实码查询链 + 验证工程内教学片段级 join 示范」。
- **可用语义锚**：Distinct Pluck（:103-104）证明同链多值收集已有；Set 的 `clause.Locking`（:74）与 `clause.` 包导入（:13）证明手写构造子句在仓内属既有手法（写路径）；`buildMenuTree` 内存装配与「孤儿提升/仅根层排序」语义是 join 改造后必须逐字保留的行为面（防改坏回归判据）。

## §4 版本面（go.mod 逐字行号）

- `go 1.26.0`（go.mod:3）== exec version_refs ✓
- `gorm.io/driver/postgres v1.6.3`（go.mod:10）✓
- `gorm.io/gorm v1.31.2`（go.mod:11）✓
- `github.com/jackc/pgx/v5 v5.10.0 // indirect`（go.mod:23）✓
- tag 逐字 `v0.2.6-20261215`（§0 对拍通过即证）；与 version-lock.json tech_stack 无冲突。

## §5 禁锚核查

- **M01.F05.I01（用户列表·平台级，function-tree.md:206，已上线）全书禁锚**：本臂零触碰零摘录（admin-users 面未进入任何摘录）。
- **M01.F04.I02 废弃件**（function-tree.md:193，已废弃行）：零摘录；本回执此句为唯一申明句。
- **~~~~ 废弃行**：function-tree.md 另有 M00.F04.I01（:131，已废弃）属本章所在功能组的邻接废弃行——同样零摘录其描述；正文引用 M00.F04 时须注意 I01 已废弃、I02-I04 为现行三件。
- 排除面声明：本回执所有摘录均来自 M04.F04.I08 与 M00.F04.I02/I03/I04 绑定实件及 function-tree 现行行。

## §6 偏差与挂账（候 planner）

1. **exec `dopamine_hook`/deliverable 与实码不符（高优）**：「一条菜单树查询发了上百条 SQL」——快照 GetMyMenus 恒 4 条分段查询；「上百条」真形态在 I03 Set 逐行循环（≈2N）或 ListMyTenants（1+N，非绑定 fn）。章首叙事锚与「N+1 复现清单」的样本定位须改：建议按实况讲「四跳四查的往返成本 + 真逐行循环在写路径 Set」双样本，或扩绑 ListMyTenants。
2. **exec fn_bindings note 定位勘误（中优）**：I02 note「N+1 复现对照样本」与实码不符（I02=固定 2 条查询）；I03(Set) 才是 N+1 现状样本。name 全对（I02=角色已授权菜单查询/I03=整批设置角色菜单/I08=当前用户有效菜单，三方一致）。
3. **仓内 impl 注释 fn-ID 标注对调（写作面注意事项）**：tenant_roles_impl.go:114 List 错标 I03、:130 Set 错标 I02，与 function-tree.md:132-133 相反；正文引 ID 以 function-tree 为准，引实码可照抄行号但须加对调说明。
4. **Preload 路线载体缺失（写作面预置）**：entity 桩零 association 标签且禁手改——「预加载改造清单」的实码级落地须验证工程内教学片段级增强实体（impl 层/独立工程），source_annotation 不能标「仓内实码」；手写 join 同理（仓内 Joins 零旁证）。exec code_requirements.source_annotation 的「me_service/tenant_role_menus_service 面」对查询链走读成立、对两种根治改造实码不成立。
5. 快照 quirk（写作可用，非偏差）：MeGetMyMenus 的 clientId 契约参数实现侧被忽略（§1）；me_feature_test.go:87 title 断言旁证「记忆 saas-me-menus-title-not-name」。

交付位置：code/go-book/lab/ch018/（receipt-a.md + verify_snapshot.py + saas-baseline 152 件）。挂账：无隔离库（本臂零 DB）；§6 五件候 planner。
