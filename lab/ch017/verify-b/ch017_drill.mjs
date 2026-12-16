// ch017_drill.mjs — ch017 B 臂隔离库迁移重放/回滚演练引擎
//
// 用途：隔离库 x029_ch017_verify 上的逐迁移重放（per-statement 实录）、
//       手工逆序回滚执行、样本行 seed、schema 状态快照导出。
// 输入：raw/migrations/ 下迁移 SQL（shared HEAD 逐字抽取件）；
//       pg 驱动借用 xr-code-suite saas-identity-platform-shared/node_modules/pg
//       （本仓无 node_modules，家族惯例同 scaffold-models.mjs 借 nextjs）。
// 输出：stdout 全程逐字实录（由调用方重定向到 raw/ 编号件）；
//       `state` 子命令输出 JSON（重定向到 schema-diff/<label>.json）。
// 确定性：是（同输入同输出；时间戳除外）。
// 复用提示：形态可复制到后续章实测臂；换库改 DSN、换迁移改文件路径。
//
// 用法：
//   node ch017_drill.mjs state <label>        # schema+行数快照 → stdout JSON
//   node ch017_drill.mjs preamble             # uuid-ossp 扩展前置（家族 ensureExtensions 同款）
//   node ch017_drill.mjs apply <sql 文件>     # 按 --> statement-breakpoint 分解逐条执行
//   node ch017_drill.mjs exec <sql 文件> <标签> # 回滚 DDL / seed 逐条执行（同实录粒度）

import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const requireFromShared = createRequire(
  "D:/qiand-life/1-projects/xr-code-suite/output/saas-identity-platform-shared/package.json",
);
const { Client } = requireFromShared("pg");

const DSN = "postgresql://postgres:postgres@127.0.0.1:54321/x029_ch017_verify";
const BREAKPOINT = "--> statement-breakpoint";

const now = () => new Date().toISOString();
const ts = () => Date.now();

function clientConnect() {
  const c = new Client({ connectionString: DSN, connectionTimeoutMillis: 10000 });
  return c.connect().then(() => c);
}

// schema 签名：tables + 每表全列（名/序/型/可空/默认）——不含行数
async function schemaSignature(client) {
  const tables = await client.query(`
    SELECT table_name FROM information_schema.tables
    WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
    ORDER BY table_name`);
  const cols = await client.query(`
    SELECT table_name, column_name, ordinal_position, data_type, udt_name,
           is_nullable, column_default
    FROM information_schema.columns
    WHERE table_schema = 'public'
    ORDER BY table_name, ordinal_position`);
  const cons = await client.query(`
    SELECT tc.table_name, tc.constraint_type, count(*)::int AS n
    FROM information_schema.table_constraints tc
    WHERE tc.table_schema = 'public'
    GROUP BY tc.table_name, tc.constraint_type
    ORDER BY tc.table_name, tc.constraint_type`);
  const byTable = {};
  for (const r of cols.rows) {
    (byTable[r.table_name] ??= []).push({
      name: r.column_name, pos: r.ordinal_position, type: r.data_type,
      udt: r.udt_name, nullable: r.is_nullable, default: r.column_default,
    });
  }
  const consByTable = {};
  for (const r of cons.rows) {
    (consByTable[r.table_name] ??= {})[r.constraint_type] = r.n;
  }
  return {
    captured_at: now(),
    tables: tables.rows.map((r) => r.table_name),
    columns_by_table: byTable,
    constraints_by_table: consByTable,
  };
}

async function rowCountByTable(client) {
  const tables = await client.query(`
    SELECT table_name FROM information_schema.tables
    WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
    ORDER BY table_name`);
  const out = {};
  for (const { table_name: t } of tables.rows) {
    const q = await client.query(
      `SELECT count(*)::int AS n FROM "public"."${t}"`);
    out[t] = q.rows[0].n;
  }
  return out;
}

// 对拍两份 schema 签名 → 受影响面清单（stdout 人读 + 结构化）
function diffSignatures(before, after) {
  const added = after.tables.filter((t) => !before.tables.includes(t));
  const removed = before.tables.filter((t) => !after.tables.includes(t));
  const colAdded = [], colRemoved = [], colChanged = [];
  for (const t of after.tables) {
    const b = before.columns_by_table[t];
    const a = after.columns_by_table[t];
    if (!b) continue; // 新表已在 added
    const bNames = new Set(b.map((c) => c.name));
    const aMap = new Map(a.map((c) => [c.name, c]));
    const bMap = new Map(b.map((c) => [c.name, c]));
    for (const c of a) if (!bNames.has(c.name)) colAdded.push(`${t}.${c.name}`);
    for (const c of b) {
      if (!aMap.has(c.name)) { colRemoved.push(`${t}.${c.name}`); continue; }
      const n = aMap.get(c.name);
      const attrs = ["type", "udt", "nullable", "default"];
      const changed = attrs.filter((k) => JSON.stringify(n[k]) !== JSON.stringify(c[k]));
      if (changed.length) colChanged.push(`${t}.${c.name} (${changed.join(",")})`);
    }
  }
  return { tables_added: added, tables_removed: removed, columns_added: colAdded, columns_removed: colRemoved, columns_changed: colChanged };
}

function affectedReport(before, after) {
  const d = diffSignatures(before, after);
  console.log("TABLES_ADDED:", JSON.stringify(d.tables_added));
  console.log("TABLES_REMOVED:", JSON.stringify(d.tables_removed));
  console.log("COLUMNS_ADDED:", JSON.stringify(d.columns_added));
  console.log("COLUMNS_REMOVED:", JSON.stringify(d.columns_removed));
  console.log("COLUMNS_CHANGED:", JSON.stringify(d.columns_changed));
  const tables = [...new Set([...d.tables_added, ...d.tables_removed,
    ...d.columns_added.concat(d.columns_removed).concat(d.columns_changed).map((s) => s.split(".")[0])])];
  console.log("AFFECTED_TABLES:", JSON.stringify(tables));
  return d;
}

function splitStatements(sqlText) {
  return sqlText.split(BREAKPOINT).map((s) => s.trim()).filter((s) => s.length > 0);
}

function executableRemainder(stmt) {
  // 去掉 -- 行注释与空行后是否还有可执行内容（0001 是纯注释 no-op 文件）
  const lines = stmt.split("\n").filter((l) => !l.trim().startsWith("--"));
  return lines.join("\n").trim();
}

async function runStatements(client, label, stmts) {
  for (let i = 0; i < stmts.length; i++) {
    const stmt = stmts[i];
    const exec = executableRemainder(stmt);
    const head = stmt.split("\n")[0].slice(0, 120);
    console.log(`[${label}] stmt#${i + 1}/${stmts.length} start=${now()} first_line="${head.replace(/"/g, "'")}"`);
    if (!exec) {
      console.log(`[${label}] stmt#${i + 1} SKIP comment-only（无可执行内容，no-op）`);
      continue;
    }
    const t0 = ts();
    try {
      const res = await client.query(stmt);
      console.log(`[${label}] stmt#${i + 1} OK duration_ms=${ts() - t0} command=${res.command} rowCount=${res.rowCount ?? "n/a"}`);
    } catch (e) {
      console.log(`[${label}] stmt#${i + 1} ERROR duration_ms=${ts() - t0} message=${JSON.stringify(e.message)}`);
      throw e;
    }
  }
}

async function main() {
  const [, , cmd, ...args] = process.argv;
  const client = await clientConnect();
  try {
    if (cmd === "state") {
      const label = args[0];
      const sig = await schemaSignature(client);
      const counts = await rowCountByTable(client);
      console.log(JSON.stringify({ label, ...sig, row_counts: counts }, null, 1));
    } else if (cmd === "preamble") {
      console.log(`[preamble] start=${now()} —— 迁移文件外前置步骤（家族 migrate-db.mjs ensureExtensions() 同款，ADR-0025 D5：drizzle-kit 不生成 CREATE EXTENSION）`);
      const t0 = ts();
      await client.query(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`);
      console.log(`[preamble] CREATE EXTENSION IF NOT EXISTS "uuid-ossp" OK duration_ms=${ts() - t0}`);
      const ext = await client.query("SELECT extname FROM pg_extension ORDER BY extname");
      console.log(`[preamble] extensions_after: ${JSON.stringify(ext.rows.map((r) => r.extname))}`);
    } else if (cmd === "apply" || cmd === "exec") {
      const file = resolve(args[0]);
      const label = args[1] ?? "apply";
      const text = readFileSync(file, "utf8");
      const stmts = splitStatements(text);
      console.log(`[${label}] file=${file}`);
      console.log(`[${label}] statements_total=${stmts.length} start=${now()}`);
      const before = await schemaSignature(client);
      await runStatements(client, label, stmts);
      const after = await schemaSignature(client);
      console.log(`[${label}] done=${now()} —— schema diff（before→after）`);
      affectedReport(before, after);
    } else {
      throw new Error(`unknown cmd: ${cmd}`);
    }
  } finally {
    await client.end();
  }
}

main().catch((e) => { console.error("FATAL:", e.message); process.exit(2); });
