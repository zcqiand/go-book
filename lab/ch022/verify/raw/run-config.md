# ch022 B 臂实测 run-config（可复跑口径）

## 环境

- 本机 PG：127.0.0.1:54321（postgres/postgres），隔离库 `x029_ch022_verify`（首跑自动 CREATE DATABASE，复跑幂等 DROP/CREATE 表）
- Go 工具链 1.27.3（两仓 go.mod 口径 1.26.0，verify 工程 go.mod 同钉 `go 1.26.0`）
- 依赖：gorm.io/gorm v1.31.2 / gorm.io/driver/postgres v1.6.3（version-lock tech_stack 口径）+ github.com/DATA-DOG/go-sqlmock v1.5.2（仅 verify 工程，不进两仓冻结依赖）
- 两仓真实测试形态：saas-baseline `internal/testsupport/db.go` = 真 PG + DATABASE_URL + WithTx 回滚；仓内无 mock 路线 → mock 对照按卡上回退口径取 go-sqlmock v1.5.2 标准形态（罐头行 + 查询文本正则松匹配，不做 SQL 形状断言）

## 被测链

- `chain.go` List：逐句移植 saas-identity-platform-go v0.2.6-20261215 `TenantMembersService.List`（tenant 过滤 + status 过滤 DB 级 + Count + Order created_at DESC,id ASC + Limit/Offset + user IN 回查 + 缺行滤除），两表级最小口径（视图装配去 roles 化，真仓 FlatUserView 另查 tenant_member_role）
- 缺陷变体：`ListD1..ListD4`（各为 List 全量拷贝 + 单点注入，注入点以 `[Dn]` 注释标出）

## 用例面（两路线同一断言面）

- t1_normal_pagination / t2_tenant_filter / t3_empty_result / t4_combined_status_page / t5_order_tiebreak / t6_second_page
- fixture：租户 A 四行（含孤儿 member 行 ghost：user_id 无对应 sys_user 行）+ 租户 B 一行；tiebreak 同 created_at 两行定 id ASC

## 复跑命令（verify 工程根）

```bash
# 基线（两路线）
CH022_SUT=base CH022_RUN=base-real go test -count=1 -run TestRealSuite .
CH022_SUT=base CH022_RUN=base-mock go test -count=1 -run TestMockSuite .
# 缺陷注入（n=1..4；real/mock 各一遍）
CH022_SUT=dn CH022_RUN=dn-real go test -count=1 -run TestRealSuite .
CH022_SUT=dn CH022_RUN=dn-mock go test -count=1 -run TestMockSuite .
# race
go test -race -count=1 ./...
```

## 产出

- `raw/results-<run>.jsonl`：逐用例 {run, suite, sut, case, pass, dur_us, detail, utc}（原值，dur_us 为进程内 time.Since 实测；mock 路线亚微秒用例 dur_us 记 0 为原值如实保留）
- `raw/results-dev.jsonl`：race 检测跑（`go test -race -count=1 ./...`，base × 两路线 12 用例全 pass；run 标签默认 dev）留痕
- `raw/out-<sut>-<rt>.txt`：逐次 go test 全输出（exit code 在本表外，捕获判定以 jsonl pass/fail 为准）
- `raw/defects-diff.md`：四类缺陷注入点与真仓基线 diff 说明
