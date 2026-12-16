# ch022 B 臂缺陷注入 diff 说明（对照真仓 List v0.2.6-20261215）

每类缺陷 = List 全量拷贝为 ListDn + 单点注入，注入点在 chain.go 以 `[Dn]` 注释标出。真仓基线行号参照 receipt-a §5（saas svc List L48-L94）。

| 缺陷 | 卡上候选 | 注入点（真仓原句 → 缺陷句） | 链层语义 |
|---|---|---|---|
| D1 跨租户泄漏 | ①WHERE 漏租户过滤 | `q := db.Where("tenant_id = ?", tenantID)` → `q := db`（count 与 window 同漏） | 查询形状缺陷（WHERE 丢失） |
| D2 孤儿行未滤除 | ②NULL/缺行比较语义（无 SQL join 的应用侧关联语义） | `user, ok := byID[...]; if !ok { continue }` → `user := byID[...]`（缺行以空视图混入） | 应用层逻辑缺陷（不在 SQL 里） |
| D3 count 口径不一致 | ③分页 count 与 limit 口径不一致 | total 在含 status 过滤的 q 上 Count → `db.Where("tenant_id = ?").Count`（漏 status 过滤） | 查询形状缺陷（计数 WHERE 丢失） |
| D4 分页 Offset 错位 | （卡上候选④时区偏差无链上宿主——List 链无任何时间比较/时区语义，硬造 feature 属杜撰链语义，故以分页口径缺陷补位） | `Offset(page*pageSize)` → `Offset(page)` | 查询形状缺陷（参数口径） |

## 候选取舍留痕

- 候选②按「NULL/缺行比较语义」落位在 D2：saas 链无 SQL join，缺行滤除是应用侧 map 关联 + continue，NULL/缺行语义正是该层。预测=两路线均捕获（逻辑在内存，不依赖 DB 行为），实测=双双捕获（见 receipt-b 矩阵）。
- 候选⑤软删除过滤遗漏未采用：两仓 gen/entity 实体无 gorm.DeletedAt 字段（tenant_member.go / sys_user.go 实测），软删除不在真实链上，注入即杜撰。
- 候选④时区偏差未采用：List 链无时间比较宿主（receipt-a §5 SQL 形态纪要同证：无时间条件）。

## mock 罐头行忠实口径

罐头窗口行 = 真库该场景窗口的确定行集（ testCase.windowIDs，含未被应用侧滤除的孤儿行 ghost；t4=[bob,alice,ghost]、t6=[alice,ghost]），罐头 count 行 = 真库确定 total。罐头数据不随缺陷变体变化——缺陷只改链，不改「真库会返回什么」，两路线差异因此只来自承载层（真 PG 执行 SQL vs 罐头行绕过 SQL 执行）。
