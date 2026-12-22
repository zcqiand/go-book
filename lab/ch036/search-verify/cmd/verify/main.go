// ch036 B2 实测 runner：应用侧 bigram 分词搜索接入真测。
//
// 用途：复用 B1 隔离库 x029_ch036_verify，四步实测——
//   面1 Go stdlib bigram 分词器（单测在 internal/bigram，本 runner 另做全表对拍）
//   面2 中文命中恢复（bigram tsvector 生成列 + GIN，命中数对齐 LIKE 地面真值）
//   面3 耗时（bigram tsquery GIN vs LIKE 基线，EXPLAIN ANALYZE 3 轮含索引冷首轮）
//   附  单字查询降级路由演示
// 输入：127.0.0.1:54321 的 x029_ch036_verify（postgres/postgres），B1 灌数勿重建。
// Output：out/run_log.txt（全量转录）+ out/timings.json（读数汇总）。
// 确定性：语料与 DDL 固定，读数受缓存态影响（冷/热如实标注）。
// 复用提示：重跑先看 README.md；零 git commit（随书仓 commit 候用户）。
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"search-verify/internal/bigram"
)

const dsn = "postgres://postgres:postgres@127.0.0.1:54321/x029_ch036_verify"

type kwCase struct {
	domain  string // 域名（log 标签）
	table   string
	col     string
	tsvCol  string
	kw      string // 中文关键词（LIKE 基线 = LOWER(col) LIKE '%kw%'）
	index   string // GIN 索引名
}

var cases = []kwCase{
	{"samples", "samples", "sample_name", "sample_name_tsv", "混凝土", "idx_samples_name_bigram"},
	{"samples", "samples", "sample_name", "sample_name_tsv", "试块", "idx_samples_name_bigram"},
	{"contracts", "contracts", "project_name", "project_name_tsv", "住宅", "idx_contracts_project_name_bigram"},
	{"receipts", "sample_receipts", "remark", "remark_tsv", "检测报告", "idx_receipts_remark_bigram"},
}

var (
	logLines []string
	execRe   = regexp.MustCompile(`Execution Time:\s*([\d.]+) ms`)
	tsvRe    = regexp.MustCompile(`'([^']*)'(?::([\d,]+))?`)
)

func logf(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	logLines = append(logLines, line)
	fmt.Println(line)
}

func flushLog() {
	path := filepath.Join("out", "run_log.txt")
	if err := os.MkdirAll("out", 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(logLines, "\n")+"\n"), 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("run_log written: %s\n", path)
}

func mustExec(db *sql.DB, q string, args ...any) sql.Result {
	res, err := db.Exec(q, args...)
	if err != nil {
		logf("EXEC FAILED: %s | err=%v", q, err)
		flushLog()
		os.Exit(1)
	}
	return res
}

func queryInt(db *sql.DB, q string, args ...any) int {
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		logf("QUERY FAILED: %s | err=%v", q, err)
		flushLog()
		os.Exit(1)
	}
	return n
}

// explainAnalyze 跑一条 EXPLAIN (ANALYZE) 语句，返回全部计划行与 Execution Time(ms)。
func explainAnalyze(db *sql.DB, q string) ([]string, float64) {
	rows, err := db.Query(q)
	if err != nil {
		logf("EXPLAIN FAILED: %s | err=%v", q, err)
		flushLog()
		os.Exit(1)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			logf("EXPLAIN SCAN FAILED: err=%v", err)
			flushLog()
			os.Exit(1)
		}
		lines = append(lines, l)
	}
	ms := -1.0
	if len(lines) > 0 {
		if m := execRe.FindStringSubmatch(lines[len(lines)-1]); m != nil {
			ms, _ = strconv.ParseFloat(m[1], 64)
		}
	}
	return lines, ms
}

func tsqueryFor(kw string) string {
	return bigram.TsqueryText(bigram.Tokenize(kw))
}

func expectedTsv(s string) map[string][]int {
	toks := bigram.Tokenize(s)
	m := make(map[string][]int, len(toks))
	for i, t := range toks {
		lex := strings.ToLower(t.Text)
		m[lex] = append(m[lex], i+1)
	}
	return m
}

func parseTsv(s string) map[string][]int {
	m := make(map[string][]int)
	for _, mm := range tsvRe.FindAllStringSubmatch(s, -1) {
		lex := mm[1]
		if mm[2] == "" {
			m[lex] = append(m[lex], 0)
			continue
		}
		for _, p := range strings.Split(mm[2], ",") {
			n, _ := strconv.Atoi(p)
			m[lex] = append(m[lex], n)
		}
	}
	return m
}

type timingRecord struct {
	Domain   string    `json:"domain"`
	Keyword  string    `json:"keyword"`
	Tsquery  string    `json:"tsquery"`
	LikeMs   []float64 `json:"like_ms_warm"`
	BigramMs []float64 `json:"bigram_ms_r1_index_cold_then_warm"`
	LikeHits int       `json:"like_hits_ground_truth"`
	BigramHits int     `json:"bigram_hits"`
	LikeOnly int       `json:"setdiff_like_only"`
	TsvOnly  int       `json:"setdiff_tsv_only"`
	IndexBuildMs float64 `json:"index_build_wall_ms"`
}

func main() {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		panic(err)
	}

	logf("# B2 runner start %s", time.Now().Format(time.RFC3339))
	var ver, enc string
	_ = db.QueryRow("select version()").Scan(&ver)
	_ = db.QueryRow("show server_encoding").Scan(&enc)
	logf("#1 env: %s | server_encoding=%s", ver, enc)

	// 幂等清理上一轮 B2 产物（列→索引→函数）
	logf("#2 cleanup previous B2 objects")
	for _, c := range []struct{ table, col string }{
		{"samples", "sample_name_tsv"},
		{"contracts", "project_name_tsv"},
		{"sample_receipts", "remark_tsv"},
	} {
		mustExec(db, fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s", c.table, c.col))
	}
	mustExec(db, "DROP FUNCTION IF EXISTS bigram_tsvector(text) CASCADE")
	mustExec(db, "DROP FUNCTION IF EXISTS bigram_tokens(text) CASCADE")

	// 装载 bigram 函数
	schemaSQL, err := os.ReadFile(filepath.Join("db", "bigram_schema.sql"))
	if err != nil {
		panic(err)
	}
	mustExec(db, string(schemaSQL))
	logf("#3 bigram functions installed (bigram_tokens + bigram_tsvector)")

	// 函数冒烟：与 Go 分词器样例对拍
	var smoke string
	_ = db.QueryRow("SELECT bigram_tsvector('C30混凝土试块')::text").Scan(&smoke)
	logf("#4 smoke bigram_tsvector('C30混凝土试块') = %s", smoke)

	// 面3a：LIKE 基线（warm，3 轮；B1 05 文件真 cold 读数回执引用）
	recs := make([]timingRecord, 0, len(cases))
	logf("#5 LIKE baseline EXPLAIN ANALYZE x3 (warm; B1 true-cold refs in receipt)")
	for _, c := range cases {
		q := fmt.Sprintf(
			"EXPLAIN (ANALYZE) SELECT id, %s FROM %s WHERE lower(%s) LIKE '%%%s%%'",
			c.col, c.table, c.col, c.kw)
		msList := []float64{}
		for r := 1; r <= 3; r++ {
			lines, ms := explainAnalyze(db, q)
			logf("#5-like/%s/%s/r%d %.3f ms", c.domain, c.kw, r, ms)
			if r == 1 {
				logf("#5-like/%s/%s/plan:\n  %s", c.domain, c.kw, strings.Join(lines, "\n  "))
			}
			msList = append(msList, ms)
		}
		recs = append(recs, timingRecord{Domain: c.domain, Keyword: c.kw, LikeMs: msList})
	}

	// 面2：bigram 生成列（表重写耗时如实记录）
	logf("#6 add generated tsvector columns")
	colDdl := []struct{ table, col, expr string }{
		{"samples", "sample_name_tsv", "bigram_tsvector(sample_name)"},
		{"contracts", "project_name_tsv", "bigram_tsvector(project_name)"},
		{"sample_receipts", "remark_tsv", "bigram_tsvector(remark)"},
	}
	for _, d := range colDdl {
		t0 := time.Now()
		mustExec(db, fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN %s tsvector GENERATED ALWAYS AS (%s) STORED",
			d.table, d.col, d.expr))
		logf("#6/%s %s added in %.3f s (table rewrite wall clock)", d.table, d.col, time.Since(t0).Seconds())
	}

	// planner 公平条件：生成列建好后刷新三表统计（首跑估算 rows=2 vs 实际 6000，无统计会干扰 GIN 选择判定）
	logf("#6b ANALYZE three tables (planner stats refresh)")
	for _, d := range colDdl {
		mustExec(db, fmt.Sprintf("ANALYZE %s", d.table))
	}

	// 面2+面3b：逐场景建索引（DROP+CREATE 后紧随首轮=索引冷）+ 命中恢复 + 集合对齐
	logf("#7 bigram GIN per scenario: cold r1 + warm r2/r3, hits, set equality")
	for i := range recs {
		c := cases[i]
		tsq := tsqueryFor(c.kw)
		recs[i].Tsquery = tsq
		t0 := time.Now()
		mustExec(db, fmt.Sprintf("DROP INDEX IF EXISTS %s", c.index))
		mustExec(db, fmt.Sprintf("CREATE INDEX %s ON %s USING gin (%s)", c.index, c.table, c.tsvCol))
		buildMs := float64(time.Since(t0).Milliseconds())
		recs[i].IndexBuildMs = buildMs
		logf("#7/%s/%s index %s built in %.0f ms (wall clock)", c.domain, c.kw, c.index, buildMs)

		q := fmt.Sprintf(
			"EXPLAIN (ANALYZE) SELECT id, %s FROM %s WHERE %s @@ to_tsquery('simple', $$%s$$)",
			c.col, c.table, c.tsvCol, tsq)
		msList := []float64{}
		for r := 1; r <= 3; r++ {
			lines, ms := explainAnalyze(db, q)
			tag := "warm"
			if r == 1 {
				tag = "index-cold"
			}
			logf("#7/%s/%s/r%d(%s) %.3f ms", c.domain, c.kw, r, tag, ms)
			logf("#7/%s/%s/r%d plan:\n  %s", c.domain, c.kw, r, strings.Join(lines, "\n  "))
			msList = append(msList, ms)
		}
		recs[i].BigramMs = msList

		// 命中恢复 + 集合对齐
		likeCnt := queryInt(db, fmt.Sprintf(
			"SELECT count(*) FROM %s WHERE lower(%s) LIKE '%%%s%%'", c.table, c.col, c.kw))
		tsvCnt := queryInt(db, fmt.Sprintf(
			"SELECT count(*) FROM %s WHERE %s @@ to_tsquery('simple', $$%s$$)", c.table, c.tsvCol, tsq))
		likeOnly := queryInt(db, fmt.Sprintf(
			"SELECT count(*) FROM (SELECT id FROM %s WHERE lower(%s) LIKE '%%%s%%' EXCEPT SELECT id FROM %s WHERE %s @@ to_tsquery('simple', $$%s$$)) d",
			c.table, c.col, c.kw, c.table, c.tsvCol, tsq))
		tsvOnly := queryInt(db, fmt.Sprintf(
			"SELECT count(*) FROM (SELECT id FROM %s WHERE %s @@ to_tsquery('simple', $$%s$$) EXCEPT SELECT id FROM %s WHERE lower(%s) LIKE '%%%s%%') d",
			c.table, c.tsvCol, tsq, c.table, c.col, c.kw))
		recs[i].LikeHits = likeCnt
		recs[i].BigramHits = tsvCnt
		recs[i].LikeOnly = likeOnly
		recs[i].TsvOnly = tsvOnly
		logf("#7/%s/%s hits: like=%d bigram=%d | setdiff like_only=%d tsv_only=%d",
			c.domain, c.kw, likeCnt, tsvCnt, likeOnly, tsvOnly)
	}

	// 面1b：全表对拍（Go 分词器 vs DB 函数，逐行 lexeme+位置级）
	logf("#8 full-table cross-check Go tokenizer vs DB bigram_tsvector")
	for _, d := range []struct{ table, col, tsvCol string }{
		{"samples", "sample_name", "sample_name_tsv"},
		{"contracts", "project_name", "project_name_tsv"},
		{"sample_receipts", "remark", "remark_tsv"},
	} {
		rows, err := db.Query(fmt.Sprintf(
			"SELECT %s, %s::text FROM %s", d.col, d.tsvCol, d.table))
		if err != nil {
			panic(err)
		}
		total, mismatch := 0, 0
		var examples []string
		for rows.Next() {
			var name, tsv sql.NullString
			if err := rows.Scan(&name, &tsv); err != nil {
				panic(err)
			}
			total++
			want := expectedTsv(name.String)
			got := parseTsv(tsv.String)
			if !mapsEqual(want, got) {
				mismatch++
				if len(examples) < 3 {
					examples = append(examples,
						fmt.Sprintf("name=%q db=%q go_tokens=%v", name.String, tsv.String, bigram.Tokenize(name.String)))
				}
			}
		}
		rows.Close()
		logf("#8/%s rows=%d mismatch=%d", d.table, total, mismatch)
		for _, e := range examples {
			logf("#8/%s example: %s", d.table, e)
		}
	}

	// 附：单字查询降级路由演示
	logf("#9 single-char fallback routing demo")
	kw := "土"
	logf("#9 kw=%q NeedsFallback=%v", kw, bigram.NeedsFallback(kw))
	if bigram.NeedsFallback(kw) {
		n := queryInt(db, "SELECT count(*) FROM samples WHERE lower(sample_name) LIKE '%土%'")
		logf("#9 kw=%q routed to LIKE, hits=%d", kw, n)
	}

	// 汇总 JSON
	logf("#10 summary")
	for _, r := range recs {
		logf("#10 %s/%s tsquery=%s like=%v bigram=%v like_hits=%d bigram_hits=%d setdiff=%d/%d idx_build=%.0fms",
			r.Domain, r.Keyword, r.Tsquery, r.LikeMs, r.BigramMs,
			r.LikeHits, r.BigramHits, r.LikeOnly, r.TsvOnly, r.IndexBuildMs)
	}
	by, _ := json.MarshalIndent(recs, "", "  ")
	_ = os.WriteFile(filepath.Join("out", "timings.json"), by, 0o644)
	logf("#11 timings.json written; runner done")
	flushLog()
}

func mapsEqual(a, b map[string][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || len(va) != len(vb) {
			return false
		}
		for i := range va {
			if va[i] != vb[i] {
				return false
			}
		}
	}
	return true
}
