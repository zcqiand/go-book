#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""count_dup.py — ch015 重构对照实验四量纲计数器（确定性：同输入同输出）。

用途：对 di-lab 的 before.go / after.go 逐字统计四量纲，产出量化 JSON，
供 receipt-b.md 与 case-anchor-report.md 逐字引用（禁手估）。
输入：本脚本同目录的 before.go、after.go。
Output：stdout 打印 JSON，并写 dup-metrics.json（同目录）。
是否确定性：是（纯正则+括号深度扫描，无随机、无外部依赖）。
复用提示：换实验对象时改 FILES 与 PATTERNS 两个常量即可。

量纲定义（与任务卡一致）：
  1. 依赖获取语句出现次数：四类装配调用（SaasIDP/gormlite.Open/NewHTTPClient/
     NewSnapshotCache）在非注释代码行中的出现次数，before vs after 逐类计数。
  2. 重复装配行数：装配语句总出现次数 − 去重文本数（同一语句文本在第 2+ 次
     出现均计重复）。
  3. 可注入点数：`var _ 接口 = (*实现)(nil)` 编译期断言数（接口缝数）；
     before 侧无任何接口缝=0，after 侧以 fake_test.go 真实注入为行为证据。
  4. 构造链长度：装配一个完整服务的获取/装配语句行数——before 按函数体拆列
     （分散），after 按组合根函数体整列（集中）。
"""
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
FILES = {"before": os.path.join(HERE, "before.go"), "after": os.path.join(HERE, "after.go")}
PATTERNS = {
    "SaasIDP": re.compile(r"SaasIDP\("),
    "gormlite.Open": re.compile(r"gormlite\.Open\("),
    "NewHTTPClient": re.compile(r"NewHTTPClient\("),
    "NewSnapshotCache": re.compile(r"NewSnapshotCache\("),
}
ASSERTION_RE = re.compile(r"var _ \w+ = \(\*[\w.]+\)\(nil\)")
FUNC_RE = re.compile(r"^func\s+(?:\([^)]*\)\s*)?(\w+)\s*\(")


def code_lines(path):
    """读源码并剥离注释行（行级 // 注释；本实验源码无 /* */ 块注释、
    且模式均带左括号，字符串字面量不含模式文本，行级剥离已足够确定性）。"""
    out = []
    with open(path, encoding="utf-8") as f:
        for lineno, raw in enumerate(f, 1):
            stripped = raw.strip()
            if stripped.startswith("//"):
                continue
            code = raw.split("//", 1)[0]
            if code.strip():
                out.append((lineno, code.rstrip("\n")))
    return out


def functions(lines):
    """按括号深度切函数体：返回 [(函数名, [(行号, 行文本), ...]), ...]。"""
    funcs, cur_name, cur_body, depth, in_func = [], None, [], 0, False
    for lineno, text in lines:
        if not in_func:
            m = FUNC_RE.match(text)
            if m:
                in_func, cur_name, cur_body, depth = True, m.group(1), [], 0
                depth += text.count("{") - text.count("}")
                if depth <= 0 and "{" in text:
                    funcs.append((cur_name, cur_body))
                    in_func = False
                continue
        else:
            depth += text.count("{") - text.count("}")
            cur_body.append((lineno, text))
            if depth <= 0:
                cur_body.pop()  # 收尾的 "}" 不算函数体内容
                funcs.append((cur_name, cur_body))
                in_func, cur_body = False, []
    return funcs


def measure():
    result = {"files_scanned": sorted(os.path.basename(p) for p in FILES.values())}
    # 量纲 1：逐依赖类获取语句计数
    dim1 = {}
    totals = {"before": 0, "after": 0}
    for side, path in FILES.items():
        lines = [t for _, t in code_lines(path)]
        for name, pat in PATTERNS.items():
            n = sum(len(pat.findall(t)) for t in lines)
            dim1.setdefault(name, {})[side] = n
            totals[side] += n
    dim1["before_total"] = totals["before"]
    dim1["after_total"] = totals["after"]
    result["dimension_1_acquisition_calls"] = dim1

    # 量纲 2：重复装配行数（总出现次数 − 去重文本数）
    dim2 = {}
    for side, path in FILES.items():
        lines = [t.strip() for _, t in code_lines(path)]
        asm = [t for t in lines if any(p.search(t) for p in PATTERNS.values())]
        dim2[side] = {
            "assembly_statement_occurrences": len(asm),
            "unique_statements": len(set(asm)),
            "duplicate_lines": len(asm) - len(set(asm)),
        }
    result["dimension_2_duplicate_assembly_lines"] = dim2

    # 量纲 3：接口缝（编译期断言）数量
    dim3 = {}
    for side, path in FILES.items():
        lines = [t for _, t in code_lines(path)]
        dim3[side] = sum(len(ASSERTION_RE.findall(t)) for t in lines)
    result["dimension_3_injection_points"] = {
        "before": dim3["before"],
        "after": dim3["after"],
        "evidence": "fake_test.go 经 NewSnapshotService 注入 4 个 fake（fakeIDP/fakeStore/fakeHTTP/fakeCache）",
    }

    # 量纲 4：构造链长度（装配/获取语句按函数体分布）
    dim4 = {}
    for side, path in FILES.items():
        per_func = {}
        for fname, body in functions(code_lines(path)):
            n = sum(len(p.findall(t)) for _, t in body for p in PATTERNS.values())
            if n:
                per_func[fname] = n
        dim4[side] = {
            "functions_with_acquisition": len(per_func),
            "lines_per_function": per_func,
            "total_acquisition_lines": sum(per_func.values()),
        }
    result["dimension_4_construction_chain"] = dim4
    return result


def main():
    data = measure()
    out_path = os.path.join(HERE, "dup-metrics.json")
    with open(out_path, "w", encoding="utf-8") as f:
        json.dump(data, f, ensure_ascii=False, indent=2)
    print(json.dumps(data, ensure_ascii=False, indent=2))
    print("# written: %s" % out_path)
    return 0


if __name__ == "__main__":
    sys.exit(main())
