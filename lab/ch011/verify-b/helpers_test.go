package ch011verifyb

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"gorm.io/gorm"
	gormpostgres "gorm.io/driver/postgres"
)

const verifyDSN = "postgres://postgres:postgres@127.0.0.1:54321/x029_ch011_verify?sslmode=disable"

const (
	q1Raw = "SELECT code, inspection_object_code, name, remark, sort_order, created_at, updated_at FROM inspection_models ORDER BY sort_order asc, code asc"
	q2Raw = "SELECT code, inspection_object_code, name, remark, sort_order, created_at, updated_at FROM inspection_models WHERE code = $1"
	q3Raw = "SELECT inspection_object_code, count(*) AS n FROM inspection_grades GROUP BY inspection_object_code ORDER BY inspection_object_code"
)

var rawDir string

func mustRawDir() string {
	if rawDir == "" {
		dir, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		rawDir = filepath.Join(dir, "raw")
		if err := os.MkdirAll(rawDir, 0o755); err != nil {
			panic(err)
		}
	}
	return rawDir
}

func writeRaw(name string, content string) {
	path := filepath.Join(mustRawDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		panic(err)
	}
}

// openGormWithLogger opens an isolated GORM handle with the counting logger.
// Each phase gets its own handle so SQL counts never cross phases.
func openGormWithLogger() (*gorm.DB, *sqlCountLogger, error) {
	l := newSQLCountLogger()
	cfg := &gorm.Config{Logger: l}
	db, err := gorm.Open(gormpostgres.Open(verifyDSN), cfg)
	if err != nil {
		return nil, nil, err
	}
	return db, l, nil
}

type stats struct {
	Phase         string    `json:"phase"`
	Impl          string    `json:"impl"`
	N             int       `json:"n"`
	Warmup        int       `json:"warmup"`
	AvgMs         float64   `json:"avg_ms"`
	MedianMs      float64   `json:"median_ms"`
	P95Ms         float64   `json:"p95_ms"`
	MinMs         float64   `json:"min_ms"`
	MaxMs         float64   `json:"max_ms"`
	SamplesMs     []float64 `json:"samples_ms"`
	SQLCountPerOp int       `json:"sql_count_per_op"`
	SQLText       string    `json:"sql_text"`
	ReturnedRows  int       `json:"returned_rows"`
	StatMethod    string    `json:"stat_method"`
	Note          string    `json:"note,omitempty"`
}

// measure runs warmup iterations (not counted), then N timed iterations.
// SQL per-op count = counting-logger delta across the N timed ops divided by N.
func measure(phase, impl string, n, warmup int, op func() (int, error)) stats {
	for i := 0; i < warmup; i++ {
		if _, err := op(); err != nil {
			panic(fmt.Sprintf("%s/%s warmup: %v", phase, impl, err))
		}
	}
	samples := make([]float64, 0, n)
	lastRows := 0
	for i := 0; i < n; i++ {
		st := time.Now()
		rows, err := op()
		if err != nil {
			panic(fmt.Sprintf("%s/%s iter %d: %v", phase, impl, i, err))
		}
		lastRows = rows
		samples = append(samples, float64(time.Since(st)) / float64(time.Millisecond))
	}
	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)
	sum := 0.0
	for _, v := range sorted {
		sum += v
	}
	p95Idx := int(math.Ceil(0.95*float64(len(sorted)))) - 1
	if p95Idx < 0 {
		p95Idx = 0
	}
	return stats{
		Phase: phase, Impl: impl, N: n, Warmup: warmup,
		AvgMs: round4(sum / float64(len(sorted))),
		MedianMs: round4(sorted[len(sorted)/2]),
		P95Ms: round4(sorted[p95Idx]),
		MinMs: round4(sorted[0]), MaxMs: round4(sorted[len(sorted)-1]),
		SamplesMs: samples,
		ReturnedRows: lastRows,
		StatMethod: "sorted samples; median=sorted[n/2]; p95=sorted[ceil(0.95*n)-1]; unit=ms wall clock per op (ns-resolution timer)",
	}
}

func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

func mustJSON(v interface{}) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(b)
}
