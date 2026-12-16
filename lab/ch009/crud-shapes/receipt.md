# ch009 实测臂 B2 合同 CRUD 参数形态递进实测回执（2026-12-16）

## 环境摘要

- 冻结源：lab-management-system-go @ tag v0.2.6-20261210（commit b6b2d7f），baseline 只读检出（git status 干净）→ 拷贝件 `lab/ch009/crud-shapes/_run/baseline-copy`（临时区，不入库）`go build ./cmd/server` 出 `lab-server-ch009.exe`（go1.27.3）
- PG 127.0.0.1:54321 隔离库 `x029_ch009_verify`：shared `0000_target_ddl.sql`（26 表）+ 合同种子 2 行（seed-a=active / seed-b=archived，中文文本）
- 入口 env 全集 15 键（.env.example 键全集照抄，仅 SERVER_PORT=5212 错开 + DATABASE_URL 换隔离库名）；access token 按 `token_service.go` IssueAccess 同 claim 形状本地铸造（login 链需 saas IdP localhost:5101 未起，如实记录）
- 服务进程已停净（PID 37312 taskkill，端口 5212 已释放）；隔离库数据保留待批末收口

## 结论（150 字内）

四接口全通（18 例 18 过）：I01 列表 query 四键（keyword 大小写不敏感 LIKE/code+project_name、status 枚举过滤、page/pageSize 回显不切片）+ 两层 400 形态（非法枚举=业务 JSON 信封、page=abc=生成层**纯文本**非 JSON）；I02 path 寻址 tenant+id、未知 404；I03 body 必填恰 6 项（400 报全清单）、status 缺省 active；I04 path+body PATCH 组合，**contractCode 契约漂移实锤**（schema properties 有此字段且描述「仅传字段更新」，实现静默忽略不可变，200 返回原值）；空串跳过=必填列不可清空。中文文件体落库完好（0 U+FFFD）。稳态 1.2-5.4ms。

## 契约声明↔生成签名对应表（共享仓 openapi.yaml ↔ baseline internal/gen/api/gen_api.go）

| 接口 | OpenAPI 契约声明 | 生成签名/绑定 | 实现行为（实测） |
|------|----------------|--------------|----------------|
| I01 Contracts_listContracts | GET /api/contracts；query 4 键全可选 explode:false：page/pageSize(int32)、keyword(string)、status(ContractStatus: active\|archived)；200 信封 {items,page,pageSize,total} | `ContractsListContractsParams{Page,PageSize *int32; Keyword,Status *string}`，BindQueryParameterWithOptions form 绑定（gen_api.go L3666）；路由 L6412 | keyword：`LOWER(contract_code) LIKE OR LOWER(project_name) LIKE`（大小写不敏感双列）；status：精确等值+handler 层枚举校验 400；page/pageSize：缺省 1/20，**仅回显不切片**，total=len(items) |
| I03 Contracts_createContract | POST /api/contracts；requestBody required：CreateContractRequest（required 恰 6 项=contractCode/clientUnit/projectName/constructionUnit/witnessUnit/witness，17 属性，status 可选枚举） | `CreateContractRequest` 6 个非指针 string 必填 + 11 *string 可选（gen_api.go L808） | service 六必填校验 400 报全清单；status 缺省 active；非法枚举 400 |
| I02 Contracts_getContract | GET /api/contracts/{id}；path id required string | handler `id string` 参数（gen_api.go L6415 路由） | tenant+id 双键寻址；未知 id 404 `NOT_FOUND: Contract not found` |
| I04 Contracts_updateContract | PUT /api/contracts/{id}；path id required + requestBody required：UpdateContractRequest（**无 required**，17 属性全可选=PATCH 语义，properties 含 contractCode，描述「仅传字段更新，未传字段保持不变」） | `UpdateContractRequest` 17 字段全 *string（gen_api.go L1582） | nil 跳过；**空串亦跳过**（必填列不可清空）；status 传则校验枚举；updatedAt 恒刷；**contractCode 静默忽略**（service 注释「contractCode 不可变」，handler 不传递该字段） |

## 实测读数（19 例，逐例原文落 _run/captures/，读数汇总 results.json）

| 例 | 参数形态 | 请求 | 状态 | 耗时 ms | 关键读数 |
|----|---------|------|------|--------|----------|
| e401_notoken | （前置对照）无 token | GET /api/contracts | 401 | 2.90 | `INVALID_CREDENTIALS` |
| l01_list_noquery | query 无参 | GET /api/contracts | 200 | 18.54（冷） | items=2、page=1、pageSize=20（缺省信封） |
| l02_list_keyword | query 单键 | ?keyword=ht-ch009-a | 200 | 3.74 | 过滤 2→1，命中 seed-a（小写命中大写 code=大小写不敏感） |
| l03_list_status | query 单键枚举 | ?status=archived | 200 | 1.82 | 1 行全 archived |
| l04_list_keyword_status | query 双键组合 | ?keyword=ht-ch009-b&status=archived | 200 | 3.75 | 1 行 seed-b（AND 语义） |
| l05_list_page_shapes | query 分页形态 | ?page=2&pageSize=1 | 200 | 1.91 | page=2/pageSize=1 **回显**，items 仍 2 行=不切片，no_slice=true |
| e400_status_bogus | query 非法枚举 | ?status=bogus | 400 | 2.85 | JSON 信封 `BAD_REQUEST: unexpected status 'bogus'`（handler 层） |
| e400_page_abc | query 非法整型 | ?page=abc | 400 | 1.20 | **纯文本非 JSON**：`Invalid format for parameter page: strconv.ParseInt: parsing "abc"`（生成层绑定错误不走错误信封——形态不统一实锤） |
| d01_get_seed_a | path 已知 | /api/contracts/ctr-ch009-seed-a | 200 | 3.53 | 20 字段全回显，中文完好 |
| e404_get_unknown | path 未知 | /api/contracts/ctr-ch009-nope | 404 | 1.66 | `NOT_FOUND: Contract not found` |
| e400_create_missing | body 必填缺失 | POST 缺 witnessUnit/witness | 400 | 3.03 | `contractCode/clientUnit/projectName/constructionUnit/witnessUnit/witness are required`（报全清单非首错即停） |
| e400_create_bad_status | body 非法枚举 | POST status=terminated | 400 | 1.75 | `BAD_REQUEST: unexpected status 'terminated'` |
| c01_create_ok | body 全必填+可选+中文 | POST --data-binary @文件 | 200 | 4.54 | 全字段回显，status 缺省 **active**，中文完好 |
| u01_update_partial | path+body PATCH | PUT {创建 id} 改 projectName/status/projectLocation | 200 | 5.16 | 三字段更新生效（中文完好），status→archived，updatedAt 刷新 |
| u02_update_contractcode_field | path+body 漂移探测 | PUT body.contractCode=HT-TRY-CHANGE | 200 | 5.40 | **contractCode 仍 HT-CH009-C（change_accepted=false）**——schema 可传、实现静默忽略；同请求 contactPerson 正常更新 |
| u03_update_empty_clientunit | path+body 空串 | PUT body.clientUnit="" | 200 | 4.92 | clientUnit 保持原值（空串跳过，必填列不可清空） |
| e404_update_unknown | path 未知+body | PUT ctr-ch009-nope | 404 | 1.51 | `NOT_FOUND: Contract not found` |
| l06_list_final | 闭链对照 | GET /api/contracts | 200 | 1.77 | items=3（2 种子+1 创建） |

DB 终态复核（psycopg2 直查）：3 行，创建行中文 `ch009实测项目C-改`/`ch009实测联系人C-二改` 落库完好（读回断言相等，U+FFFD=0）；seed-a `contact_person` NULL（未传字段保持 NULL，与契约一致）。

## 口径区分声明

本卡读数只覆盖**参数形态递进**（query→path→body）与契约↔生成↔实现三层对拍；合同域脏注入读数归 ch002、型号域 CRUD 归 ch008，未复述旧章数字。契约漂移拦截实测归 B1 臂（drift-lab/），本卡仅记录 u02 一例作为参数形态侧证。

## 踩坑与判例

- 生成层 400（BindQueryParameter 形态校验失败）响应体为**纯文本**，业务层 400 为 `{code,message}` JSON 信封——同一接口同一状态码两种错误形态，写稿时需区分「生成层绑定错误」与「业务校验错误」。
- PUT body 的 contractCode 属**契约漂移**：OpenAPI properties 声明可传且描述「仅传字段更新」，实现静默忽略返回 200——调用方无任何错误信号。已留档供 B1 臂与正文引用。
- robocopy 经 Git Bash 传 Windows 路径参数会被搅坏（usage 报错），复制目录用 `cp -r`。

## 遗留与收口

- `_run/`（拷贝件+脚本+captures+exe+log）为临时区，未入库（go-book `.gitignore` 未加忽略行，沿 ch008 惯例留批末收口）；正式件=本回执+results.json
- 隔离库 `x029_ch009_verify` 保留待批末统一清理；服务进程已停净
