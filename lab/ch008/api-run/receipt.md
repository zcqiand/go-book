# ch008 真实入口 5211 型号 CRUD 四接口实测回执（2026-12-16）

## 环境摘要

- baseline 检出（tag v0.2.6-20261210，commit b6b2d7f，工作树零改动）→ 隔离复制件 `lab/ch001/toolchain-baseline/_run_ch008/baseline-copy`（临时区，不入库）`go build ./cmd/server` 出 `lab-server-ch008.exe`
- PG 127.0.0.1:54321 隔离库 `x029_ch008_verify`：shared `0000_target_ddl.sql`（26 表）+ 种子 3 行（inspection_objects 1 + inspection_models 2）
- 入口 env 全集 15 键 fail-fast（.env.example 键全集照抄，仅 DATABASE_URL 换隔离库名）；access token 按仓内 `token_service.go` IssueAccess 同 claim 形状本地铸造（login 链需 saas IdP 出站 localhost:5101 未起，如实记录）

## 结论（150 字内）

四接口全通：I01 列表 200 信封 `{items,page,pageSize,total}`（page 缺省 1、pageSize=items.size 回显不切页）；I02 创建 200 全字段回显；I03 PUT 部分更新 nil 跳过、updatedAt 恒刷；I04 删除 204 无体；删后库终态复核闭合。路由=Go 1.22 ServeMux 方法+路径模式（gen_api.go L6404-6407）。异常分支 401/400/404 三例全命中，错误信封统一 `{code,message}`。热链路稳态 2-3ms。踩坑留档：curl 命令行中文被 GBK 转码落库（b64 原文留档，文件体修复）。

## 实测读数

| 例 | 请求 | 状态 | 耗时 ms | 关键读数 |
|----|------|------|---------|----------|
| e401_notoken | GET /api/catalog/models 无头 | 401 | 1.42 | `{"code":"INVALID_CREDENTIALS",...}` |
| i01_list_all | GET /api/catalog/models | 200 | 86.23（冷） | items 2 行、page=1、pageSize=total=2 |
| i01_list_keyword | GET ?keyword=mdl-ch008-a | 200 | 578.46（冷刺） | 过滤 2→1 行，pageSize 回显 1 |
| i02_create | POST JSON（GBK 首跑留档） | 200 | 95.64 | 全字段回显；中文名 GBK 劣化（b64 留档） |
| i02_create_v2 | POST --data-binary @文件 | 200 | 3.02 | 中文完好，psycopg2 查库一致 |
| i03_update_v2 | PUT /models/mdl-ch008-c | 200 | 3.40 | 只动 name+sortOrder，remark/objectCode 保留 |
| e400_missing_name | POST 缺 name | 400 | 24.32 | `BAD_REQUEST: code and name are required` |
| e404_update_missing | PUT 未知 code | 404 | 1.75 | `NOT_FOUND: record not found` |
| i04_delete | DELETE /models/mdl-ch008-c | 204 | 545.26（冷）/ 2.40（热） | 无体；库终态复核仅剩 2 行种子 |
| i01_list_after_delete | GET 复列表 | 200 | 1.74 | CRUD 链闭合 |

## 实测踩坑（留档）

- **curl 命令行中文 GBK 坑**：Git Bash 调 curl.exe，`-d` 内嵌中文 → Windows ANSI 代码页转换落库（脚本文件本身 UTF-8 完好，python 读回实锤非显示层伪象）。修复=请求体落 UTF-8 文件 + `--data-binary @file`。Windows 带中文请求体的 HTTP 实测一律走文件体。
- **写盘体检误报**：results.json 曾以字面 backslash-u 转义文本记录乱码字符（文本含 "ufffd" 字样），被 write_verify 按文本误计为 9 处替换字符 → 改存 `response_verbatim_b64`（响应原文 base64，机器可回放验证）。教训：交付件里勿写字面 Unicode 转义序列文本，乱码原文用 base64 载体。

## 遗留与收口

- 服务进程已停净（见下），隔离库 `x029_ch008_verify` 保留待批末收口
- `_run_ch008/`（复制件+脚本+captures）为临时区，未入库；go-book `.gitignore` 未加忽略行（卡面限定 git add 仅限 lab/ch008/，留待后续批收口）
