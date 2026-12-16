// schema_diff.mjs — 两份 ch017_drill.mjs state JSON 逐字段对拍
//
// 用途：回滚后 schema 对拍（S4 vs S2）、重放后对拍（S5 vs S3）。
// 输入：两个 state JSON 路径。
// 输出：stdout 差异清单；JSON.stringify 等值比对（captured_at/label 剔除）。
// 确定性：是。exit 0 = 逐字段一致；exit 1 = 有差异；exit 2 = 用法/IO 错。
// 用法：node schema_diff.mjs <a.json> <b.json> [A名 B名]

import { readFileSync } from "node:fs";

const argv = process.argv.slice(2);
let mode = "full"; // full | schema-only | counts-only
while (argv[0]?.startsWith("--")) { mode = argv.shift().replace(/^--/, ""); }
const [aPath, bPath, aName = "A", bName = "B"] = argv;
if (!aPath || !bPath) {
  console.error("usage: node schema_diff.mjs [--schema-only|--counts-only] <a.json> <b.json> [A名 B名]");
  process.exit(2);
}
const strip = (o) => {
  const { captured_at, label, ...rest } = o;
  if (mode === "schema-only") delete rest.row_counts;
  if (mode === "counts-only") return { row_counts: o.row_counts };
  return rest;
};
const a = strip(JSON.parse(readFileSync(aPath, "utf8")));
const b = strip(JSON.parse(readFileSync(bPath, "utf8")));

const ja = JSON.stringify(a);
const jb = JSON.stringify(b);
console.log(`DIFF_SCOPE: tables+columns_by_table+constraints_by_table+row_counts（剔除 captured_at/label）`);
console.log(`A=${aPath} B=${bPath}`);
if (ja === jb) {
  console.log(`SCHEMA_DIFF_RESULT: IDENTICAL（${aName} === ${bName}，逐字段一致）`);
  process.exit(0);
}
// 差异定位：表集合（counts-only 模式只对拍行数）
const ta = new Set(a.tables), tb = new Set(b.tables);
for (const t of [...ta, ...tb]) {
  const inA = ta.has(t), inB = tb.has(t);
  if (inA !== inB) { console.log(`TABLE_ONLY_IN_${inA ? aName : bName}: ${t}`); continue; }
  if (mode === "counts-only") {
    const ra = a.row_counts?.[t], rb = b.row_counts?.[t];
    if (ra !== rb) console.log(`  row_count: ${aName}=${ra} ${bName}=${rb}`);
    continue;
  }
  const ca = a.columns_by_table[t] ?? [], cb = b.columns_by_table[t] ?? [];
  if (JSON.stringify(ca) !== JSON.stringify(cb)) {
    console.log(`COLUMNS_DIFF_IN_TABLE: ${t}`);
    const mapA = new Map(ca.map((c) => [c.name, c]));
    const mapB = new Map(cb.map((c) => [c.name, c]));
    for (const c of new Set([...mapA.keys(), ...mapB.keys()])) {
      const va = JSON.stringify(mapA.get(c)), vb = JSON.stringify(mapB.get(c));
      if (va !== vb) console.log(`  column ${c}: ${aName}=${va ?? "<absent>"} ${bName}=${vb ?? "<absent>"}`);
    }
  }
  const ra = a.row_counts?.[t], rb = b.row_counts?.[t];
  if (ra !== rb) console.log(`  row_count: ${aName}=${ra} ${bName}=${rb}`);
}
console.log(`SCHEMA_DIFF_RESULT: DIFFERS（${aName} !== ${bName}）`);
process.exit(1);
