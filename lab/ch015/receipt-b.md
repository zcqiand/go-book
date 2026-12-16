# ch015 实测回执 B 臂：重构前后重复代码量化对照实验（2026-12-16）

任务卡：chapters/_work/_ch015_measure_card_B.md（唯一事实源）。
工程：`code/go-book/lab/ch015/di-lab/`（独立可运行，零外部依赖、零 DB、零网络；go.mod 仅 module+go 1.22 两行，`-mod=readonly` 下构建/测试零改写）。
工具链：go 1.27.3 windows/amd64（实测；书稿版本面仍按 version-lock go 1.26.0 口径，两口径分标禁混写，同 ch014 判例⑩）。

## 实验形态说明（写作面不直接引用，仅供核查）

- before 臂（before.go）：模拟 lab 仓真实痛点形态——服务不持有依赖实例，仅持配置原语；Create/Get/Ping 三个业务方法各自在函数体内现取四类依赖（cfg.SaasIDP / gormlite.Open≈gorm.Open / saas.NewHTTPClient / auth.NewSnapshotCache）。依赖组件为纯内存模拟件（internal/{saas,auth,gormlite,config}），签名照 lab-baseline v0.2.6 快照实件形态（NewHTTPClient 五参；gormlite 保留 gorm.Open「每次调用新建连接」语义，故 before 臂跨调用状态不共享，fake_test.go 有行为对照实证）。
- after 臂（after.go）：同一业务逻辑逐字对齐，仅依赖来源不同——四个出站端口收窄为 interface（IDP/Store/HTTPClient/Cache），各带 `var _ 接口 = (*实现)(nil)` 编译期满足断言（照快照 auth_service.go:39-49 SaasAPI 形态）；装配语句从 3 个函数体收敛到唯一组合根 NewSnapshotServiceFromConfig；业务方法体内零获取语句。
- 计数器：di-lab/count_dup.py（确定性：纯正则+括号深度扫描函数体，剥注释行后计数；同输入同输出）。输出 stdout JSON + dup-metrics.json。
- 公平性：两臂业务体（Create/Get/Ping + snapshotValue + 错误判定）一字对齐，差异仅依赖获取方式；计数只扫 before.go/after.go 两文件，模拟组件定义文件（internal/*）不参与计数（其中每个装配函数定义体只出现一次，混入会污染「重复」语义）。

## 四量纲真值表（全部脚本实产，源=count_dup.py 输出，禁手估）

| 量纲 | before | after | 差值 |
|---|---|---|---|
| ① 依赖获取语句次数（合计） | 12（SaasIDP 3 / Open 3 / NewHTTPClient 3 / NewSnapshotCache 3） | 4（每类 1，全部在组合根） | −8（−66.7%） |
| ② 重复装配行数（出现次数−去重文本数） | 8（12 次出现 / 4 种文本） | 0（4 次出现 / 4 种文本） | −8（清零） |
| ③ 可注入点数（`var _ 接口 = (*实现)(nil)` 接口缝） | 0（依赖焊死为实现类型，无缝） | 4（IDP/Store/HTTPClient/Cache） | +4；fake 注入测试真实跑过（3/3 PASS） |
| ④ 构造链长度（装配一个完整服务的获取语句行数） | 12 行分散在 3 个函数体（各 4 行） | 4 行集中于 1 个组合根（NewSnapshotServiceFromConfig） | 分散→集中；每次调用的隐式重装配消除 |

行为对照（fake_test.go，非量纲但入回执）：TestBeforeForm_StateNotSharedAcrossCalls 证明 before 臂每次调用新开连接、Create 写入在 Get 不可见；TestAfterFromConfig_Roundtrip 证明 after 臂组合根持有同一连接、roundtrip 命中；TestAfterService_AcceptsFakes 证明 4 个 fake 全部经构造函数注入并真实接管调用（fake 计数/写入路径断言）。

## count_dup.py 输出原文

```json
{
  "files_scanned": [
    "after.go",
    "before.go"
  ],
  "dimension_1_acquisition_calls": {
    "SaasIDP": {
      "before": 3,
      "after": 1
    },
    "gormlite.Open": {
      "before": 3,
      "after": 1
    },
    "NewHTTPClient": {
      "before": 3,
      "after": 1
    },
    "NewSnapshotCache": {
      "before": 3,
      "after": 1
    },
    "before_total": 12,
    "after_total": 4
  },
  "dimension_2_duplicate_assembly_lines": {
    "before": {
      "assembly_statement_occurrences": 12,
      "unique_statements": 4,
      "duplicate_lines": 8
    },
    "after": {
      "assembly_statement_occurrences": 4,
      "unique_statements": 4,
      "duplicate_lines": 0
    }
  },
  "dimension_3_injection_points": {
    "before": 0,
    "after": 4,
    "evidence": "fake_test.go 经 NewSnapshotService 注入 4 个 fake（fakeIDP/fakeStore/fakeHTTP/fakeCache）"
  },
  "dimension_4_construction_chain": {
    "before": {
      "functions_with_acquisition": 3,
      "lines_per_function": {
        "Create": 4,
        "Get": 4,
        "Ping": 4
      },
      "total_acquisition_lines": 12
    },
    "after": {
      "functions_with_acquisition": 1,
      "lines_per_function": {
        "NewSnapshotServiceFromConfig": 4
      },
      "total_acquisition_lines": 4
    }
  }
}
```

（JSON 同步落 di-lab/dup-metrics.json。量纲 3 首跑曾误读 after=0：正则 `\(\*\w+\)` 不匹配包名限定类型 `(*saas.IDPClient)`，修正为 `\(\*[\w.]+\)` 后复跑得 4——计数以本版脚本为准。）

## go test 输出原文

`go vet ./...` 零输出（干净）。`go test -mod=readonly ./...`：

```
ok  	dilab	0.010s
?  	dilab/internal/auth	[no test files]
?  	dilab/internal/config	[no test files]
?  	dilab/internal/gormlite	[no test files]
?  	dilab/internal/saas	[no test files]
```

`go test -mod=readonly -v ./...`：

```
=== RUN   TestAfterService_AcceptsFakes
--- PASS: TestAfterService_AcceptsFakes (0.00s)
=== RUN   TestAfterFromConfig_Roundtrip
--- PASS: TestAfterFromConfig_Roundtrip (0.00s)
=== RUN   TestBeforeForm_StateNotSharedAcrossCalls
--- PASS: TestBeforeForm_StateNotSharedAcrossCalls (0.00s)
PASS
ok  	dilab	0.010s
?  	dilab/internal/auth	[no test files]
?  	dilab/internal/config	[no test files]
?  	dilab/internal/gormlite	[no test files]
?  	dilab/internal/saas	[no test files]
```

## 纪律核对

- 零 DB：全程未连接任何 PG 实例（依赖组件纯内存模拟），隔离库零新建，批末清理挂账无。
- 零外呼、零外部依赖（go.mod 无 require 块）；`-mod=readonly` 全程。
- 案例仓工作树零触碰（A 臂快照 lab-baseline 只读参照 SaasAPI/NewHTTPClient 形态）。
- 数字全部脚本实产；实验形态说明只入本回执，不进正文。

交付位置：code/go-book/lab/ch015/di-lab/（before.go / after.go / fake_test.go / count_dup.py / dup-metrics.json / internal×4 / go.mod）+ 本回执。
