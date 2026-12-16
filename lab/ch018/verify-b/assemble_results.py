# -*- coding: utf-8 -*-
# 用途: ch018 B 臂读数汇总——合并六实现 primary+repeat JSON，直除算前后倍数（禁约数），逐字导出语句清单
# 输入: verify-b/results-<impl>.json 与 results-repeat-<impl>.json（bench 二进制产出）
# Output: results.json（全读数结构化）+ raw/12-stmt-dump.txt（各实现首轮语句逐字清单）
# 是否确定性: 是（纯读+纯计算）
# 复用提示: 换章节改 IMPLS 清单；倍数一律 avg_ns 直除保留全精度
import json, os

BASE = os.path.dirname(os.path.abspath(__file__))
IMPLS = ["set_n1", "cure_preload", "cure_raw", "avoid_i08", "avoid_i02", "list_my_tenants"]

def load(tag):
    out = {}
    for name in IMPLS:
        p = os.path.join(BASE, f"{tag}-{name}.json")
        with open(p, encoding="utf-8") as f:
            out[name] = json.load(f)
    return out

primary = load("results")
repeat = load("results-repeat")

def div(a, b):
    return a / b

ratios = {
    "stmt_count_n1_over_preload": div(primary["set_n1"]["stmt_count"], primary["cure_preload"]["stmt_count"]),
    "stmt_count_n1_over_raw": div(primary["set_n1"]["stmt_count"], primary["cure_raw"]["stmt_count"]),
    "stmt_count_n1_over_i08": div(primary["set_n1"]["stmt_count"], primary["avoid_i08"]["stmt_count"]),
    "avg_ns_n1_over_preload": div(primary["set_n1"]["avg_ns"], primary["cure_preload"]["avg_ns"]),
    "avg_ns_n1_over_raw": div(primary["set_n1"]["avg_ns"], primary["cure_raw"]["avg_ns"]),
    "avg_ns_n1_over_i08": div(primary["set_n1"]["avg_ns"], primary["avoid_i08"]["avg_ns"]),
    "avg_ns_n1_over_i02": div(primary["set_n1"]["avg_ns"], primary["avoid_i02"]["avg_ns"]),
    "avg_ns_n1_over_list_my_tenants": div(primary["set_n1"]["avg_ns"], primary["list_my_tenants"]["avg_ns"]),
    "repeat_avg_ns_n1_over_preload": div(repeat["set_n1"]["avg_ns"], repeat["cure_preload"]["avg_ns"]),
    "repeat_avg_ns_n1_over_raw": div(repeat["set_n1"]["avg_ns"], repeat["cure_raw"]["avg_ns"]),
}

results = {
    "chapter": 18,
    "arm": "B",
    "db": "x029_ch018_verify @ 127.0.0.1:54321 (postgres/postgres)",
    "measure_method": "GORM logger Trace 逐条计数（gorm v1.31.2 processor.Execute 恰一次/语句，Begin/Commit 不经 Trace）+ 每轮语句条数断言；耗时口径=热身后 avg（warmup 5 + measured 50），median/P95 禁引",
    "anchor_note": "A 臂 receipt-a 改锚：主复现对象=I03 Set 写路径 N+1（仓内实码形态逐行 count+create）；I08/I02=仓内已规避 N+1 的实码面参照；ListMyTenants=1+N 对照样本",
    "primary": primary,
    "repeat_stability": repeat,
    "ratios_full_precision": ratios,
}

out_path = os.path.join(BASE, "results.json")
with open(out_path, "w", encoding="utf-8") as f:
    json.dump(results, f, ensure_ascii=False, indent=1)
print("written:", out_path)

# 语句清单逐字导出（实录禁手抄：从 JSON sample 全量提取）
dump_path = os.path.join(BASE, "raw", "12-stmt-dump.txt")
with open(dump_path, "w", encoding="utf-8", newline="\n") as f:
    for name in IMPLS:
        r = primary[name]
        f.write(f"=== {name} stmts={r['stmt_count']} (expect {r['stmt_count_expected']}) first_run_dump ===\n")
        for i, s in enumerate(r["sql_sample_first_run"], 1):
            f.write(f"[{i:03d}] {s}\n")
        f.write("\n")
print("written:", dump_path)

# 控制台摘要（receipt §4 对照表底稿）
for k, v in ratios.items():
    print(f"{k} = {v}")
