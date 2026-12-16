# ch002 M04 四域校验失败注入实测回执（2026-12-16）

## 环境摘要

- baseline @ v0.2.6-20261210（沿用 ch001 检出，工作树 clean，`go build -o` 二进制落 probe 目录，baseline 零改动）
- 服务：cmd/server 真进程，端口 5211，DATABASE_URL→隔离库 `x029_ch002_verify`（shared DDL 4bd07fc 建表 26 张 + 镜像 catalogSeed 的 specialty/object/link 种子行）
- token：手签 HS256（claims 形状镜像 `auth.TokenService.IssueAccess`：sub/iat/exp/typ=access/iss/tenant_id，无 aud），/health 200 后开始注入
- 接口：`POST /api/catalog/{models|specs|grades|brands}` = M04.F06/F07/F08/F09.I02

## 实测读数（20 脏 + 4 基线，四域完全同构）

| 组 | 行为 | 状态码 | 响应体关键字段 |
|----|------|--------|----------------|
| L 基线×4 | 合法 payload（FK 指向种子对象） | **200**（非 201） | 完整 DTO 回显 |
| D1 必填缺失×4 | 只带 code 无 name | **400** | `{"code":"BAD_REQUEST","message":"code and name are required"}` |
| D2 超长×4 | name 1000 字符（text 列无上限） | **200 误收** | 正常建行回显 |
| D3 格式不符×4 | code 含空格/特殊字符 | **200 误收** | 正常建行回显 |
| D4 重复码×4 | 撞已建行 PK 违例 | **500** | `{"code":"INTERNAL","message":"internal error"}` |
| D5 FK 悬空×4 | inspection_object_code 不存在 | **500** | `{"code":"INTERNAL","message":"internal error"}` |

## 结论

四域拒收率 3/5（D1/D4/D5 拒，D2/D3 误收）。校验风格=**应用层仅一集中判断**（service.Create 只查 code/name 非空→400），超长与格式零校验、重复码与 FK 全靠 PG 约束兜底；状态码风格偏粗：约束违例一律 500 INTERNAL 泛化（不泄露 PG 细节、无 409/422 语义分型），合法创建回 200 非 201。
