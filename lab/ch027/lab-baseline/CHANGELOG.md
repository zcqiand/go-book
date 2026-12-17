# 更新日志

格式照 `v<MAJOR>.<MINOR>.<PATCH>-<YYYYMMDD>`（tag 即放行：全量回归绿后打 tag）。

## [Unreleased]

- fix(ci): Schema bootstrap 摘 `0001_early_quasimodo.sql` 死行（2026-12-10 shared
  全量 re-baseline 4bd07fc 随批）——该文件在 shared master 已不存在（404），curl -f
  失败被 psql 管道尾吞成长期静默单件态（只应用 0000）；re-baseline 后 drizzle/ 仅剩
  单件 0000_target_ddl.sql（已追上 0002-0016 全部形态），本仓 CI 建库快照过旧挂账
  #13（parameter create 500×8）随 shared 刷新解挂。

- fix(auth+summary): **1.B⑯ 三缺陷批② refresh 租户保留链（2026-12-10，六仓回放收官仓，
  nextjs 6517279 / rails c2e263b / fastapi 03aad82 / springboot 060d87a / aspnetcore 1844e5c /
  laravel f6e5d88 镜像）+ todayTestCount test_start_date 桶时区窗翻案**——
  ①保留链：修前 RT 不嵌 tenant_id（`IssueRefresh` 两参，claim 恒缺）+ refresh 只读 RT
  claim 且无快照校验——每次刷新静默重置（switch-tenant 已选租户被冲掉）。四面修复：
  `IssueRefresh` 增 tenantID 可变参（非空嵌 RT claim，两参旧形存量兼容）+ `Verify`/`VerifyTyp`
  增 ignoreExpiration 可变参（exp 检查包裹跳过，签名/iss/typ 仍验）+ `AuthService.Refresh`
  增 authzHeader 参（`retainedTenant`：链①头链 access claim ignoreExpiration 验签，陈旧/
  异签/伪造静默跳过 → 链②RT claim；`refreshCurrent` 在 `hydrateAndSession` 非 callback
  分支做链③快照校验 ∉ 弃用落首租户，空快照 claim 仍生效，无 claim 落首租户=④兜底）+
  `session()` 发 RT 即嵌已选租户（login/callback/switch/refresh 全路径）；controller
  `Authorization` 头透传（go refresh handler 只做 nil 防御不做 guard 校验，头不被中间件层
  吃掉——无 springboot BearerTokenResolver 特有件）。②summary：`todayTestCount` 比较基准
  与渲染同钟——created_at 存 UTC 配 UTC 今日（原已正确），test_start_date 业务日历日改配
  本机今日；修前两串都配 UTC，+0800 机器 00:00-08:00 窗内 test_start_date=本机今日的单必漏计
  （窗内红例 `TestSummaryTodayTestCountTestStartDateLocalCalendarDay` 窗内实红目击
  before=1→after=0 在册）。TDD：signer 合并例 + 保留链三例编译红目击（variadic 未支持
  too many arguments）→ 整门 L0-L5 exit 0（含既有 refresh/me/sso 例零回归）。

- fix(consumer-stale): 八波 shared 摘列镜像回放——rails 正典对齐（2026-12-09 --all 真红修复批，
  laravel ffd4dba 同批先行）：
  ① 0013 参数三键摘列 + 0007 对象↔专项链表（Objects 去 inspection_specialty_code 列写读，
  list 过滤/specialtyOf 走 junction；dto 改方法注入）+ ReportNames 去 ext_fields（0007）；
  ② 2026-11-09 六裁定：Catalog 全域去 tenant（DTO tenantId 恒 null → normalize 摘键）+
  TechnicalRequirement 平台级无租户；
  ③ 0002/0004 参数接口：create 必填仅 code、version 服务端常量 1、DTO 去
  componentPath/sortOrder/isOfficial、list 排序 code asc；link 契约 4 键（去 config、补
  inspection_standard_code——gen 层 ParamInterfaceLink 仍旧契约，handler 局部 struct 解码，
  gen-shared 再生挂账账 item ⑨ 另批）；
  ④ V018 计算方法三键 PK：create 必填 testingStandardCode（400 禁兜底）、撞三键 400 禁
  merge、get=族首行 testing_standard_code ASC、delete=删整族、list 三过滤、DTO 去
  reportNameCode/specimenCount（0011/0012）；
  ⑤ V020/0016 techreq 九列复合 PK：变体族 where 补 conditions=''（0016 第 4 键）、
  create 六变体 nil 归一 ''、update PK 列（六变体）出列；
  ⑥ 0008 样品摘列：samples 去 curing_condition/age（DTO/create/update 三处）；
  ⑦ 0002 test_records 去 requirement_code（requirement 收纯文本）+ ext 契约响应必带
  （ADR-0056，create 未传落 {}——gen 层请求缺 ext 同局部 struct 解码）；
  ⑧ summary todayTestCount time.Time 修复：created_at 是 timestamptz，gorm 读回
  time.Time 而 strVal 只认 string → 恒 0——镜像 rails `.to_s` UTC 前缀判定。
  Tests 对应镜像 rails 集成用例（全量 `go test ./...` 绿）；gate L0-L5 EXIT=0。
  同批兄弟仓：lab-laravel ffd4dba（五波）、rails 本批正典无需改。

- fix(deploy): deploy 脚本 CORS 补 lab-angular origin（2026-12-07 lab-angular prod 上线 CORS
  勘误批镜像，rails 392077b / springboot 8fb205e 同批）——三处：bootstrap printf 缺省值 +
  append_if_missing 缺省值 + **安装 origin 级 reconcile loop**（rails 正典形状：存量 go.env
  缺哪个 origin 补哪个，不整值覆盖，运维手工 origin 保留）。本仓 prod CORS 真源=本脚本
  （.env.production 不入库，rails .env.production 入库姿态不同），故本批仅动脚本一处文件。
  dev 表（.env.example/.env.test）不涉：家族 dev 表四后端一致不含 angular dev origin。
  兄弟仓同步清单：lab-laravel / lab-fastapi 同款待落（switcher 同步总账债②③）。

- fix(tech-req): tech_req PK 扩维收链（账 11，V020 shared 0010_red_surge 镜像）——本仓技术要求写面
  是 raw Table() SQL（生成 entity 无人消费）。四处镜像：① `CreateTechReq` 五变体 `derefStrVal`
  nil 归一 ''（'' 哨兵=不限维度，写 NULL 即 23502 → 500）；② find/merge/Update/Delete 四处三键
  WHERE 追加 `brand/model/spec/grade/sieve = ''`（三键 API=精确命中变体族 '' 行，spring IdClass
  同裁定）；③ list ORDER BY 追加变体族稳定序。**验证推迟**：L4 全 feature 测试被预存漂移族阻断
  （`inspection_objects.inspection_specialty_code` 42703——DB 已撤该列，对象种子 500 在上游），
  本批前后失败集等量 21 条（零新增红）；写面行为验证随漂移族修复批收口（挂账）。

## v0.2.0-20261027 (2026-10-27)

REQ-2026-004 lab-go 全量业务切片——骨架态推到全量业务面（配方照 REQ-2026-003 saas-go，语义源换 lab rails 同门）：

- auth 代理链（Task 3-5）：账密校验代理 saas IdP（4xx→401 INVALID_CREDENTIALS / 5xx→502 SAAS_UNAVAILABLE）、lab 自签 JWT 无 aud、refresh 7d rotate-once、服务账号快照 UserDirectory/SaasMenuMapper
- 检测能力字典面（Task 6-9）：inspection_* 20 表 CRUD + 树/枚举/级联/关联面（字典主键=业务 code）
- 样品全流程面（Task 10-11）：samples/test-records 12 端点 + receipts CRUD/七段 act 状态机/5.57 三态 filter/assignTask + summary 汇总/仪表盘（stats 键 raw 不 camel，rails render json: 镜像）+ frontend-bind 404 占位
- 全量 route-parity：shared openapi 64 path / 120 op 全挂接（allowlist 仅 GET /health）
- 验收：gate L0-L5 全绿 + strict 幂等 PASS + rails L4 交叉绿 + lab CT live 2-way（springboot,go）394/394 收敛 + live 探针 native-login→me→menus→samples→stats 全 200

## v0.1.1-20261026 (2026-10-26)

REQ-2026-002 进 prod deploy 链（ktor/laravel 先例五件套）：

- deploy 五件套：Dockerfile（golang:1.27-alpine builder + CGO_ENABLED=0 静态二进制，alpine:3 runtime）+ .dockerignore + ci.yml（fmt/vet/build/test + 镜像装配冒烟 build+run+/health+405 守卫；deploy job tag 触发）+ deploy/ 脚本 + nginx vhost 模板 + setup-vps.sh
- 绑定地址 `127.0.0.1` → `:port`（容器可达；ktor Netty 默认 0.0.0.0 先例）
- `https://{domain}` 上线（X13={port}，host=container 单层映射，ADR-0018）

## v0.1.0-20261026 (2026-10-26)

REQ-2026-001 健康检查 + 端口装配最小切片——骨架可跑首航：

- `internal/config`：`SERVER_PORT` fail-fast 装配（缺键/非数字/超范围报错，禁默认值兜底）
- `internal/server`：`GET /health` → `{"ok":true,"mode":"go"}`（家族探活契约形状）+ 405 守卫
- `cmd/server`：组合根 `New(addr)`（实机指纹：http.Server 零值 Addr 落默认 :80，必须显式传地址）
- 删 `internal/harness` 空仓锚点包（首个装配包落地）
- live 验收：GET 200 / POST 405 / 缺 env exit 1；门禁 L0-L5 全绿（16 条目 0 软告警）

## [Unreleased]

- chore(rename): 系统显示名统一（suite 全家族批）——「实验室管理系统」→「建筑工程实验室管理系统」；「身份平台」名称位（标题/品牌/包描述/UI 标签）→「SaaS 多租户多应用身份平台」，行文短称保留。同批兄弟仓同节奏提交。
