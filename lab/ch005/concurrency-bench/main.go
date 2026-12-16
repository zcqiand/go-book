// main.go — ch005 报告汇总聚合：串行 vs goroutine worker pool 并发压测（一次性实测件）
//
// 用途:   以 M05.F01.I06 仪表盘统计（summary_service.DashboardStats）真实四查询
//         聚合为场景，实测串行 vs worker pool 各档吞吐 + goroutine 成本量化
// 输入:   隔离库 x029_ch005_verify（db_setup.py 已灌 8000 接样行）
// Output: stdout 各档读数（人工誊入 results.json）；校验和串行/并发一致才有效
// 确定性: 查询结果确定性（校验和比对）；耗时为实测值每次会浮动
// 复用提示: 换库改 DSN 常量；换并发档改 workerTiers
package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const dsn = "host=127.0.0.1 port=54321 user=postgres password=postgres dbname=x029_ch005_verify sslmode=disable"

const tenantID = "TENANT-001"
const nRuns = 50       // 每档正式计时次数
const warmups = 3      // 预热不计入
const maxOpenConns = 20 // 连接池上限 > 最大并发档 16，池非瓶颈

// receiptRow summaryScope 实际取回的列（镜像 DashboardStats 消费面）
type receiptRow struct {
	CommissionCode string
	CategoryCode   string
	ProjectName    string
	FlowStatus     string
	Result         *string
	ReportCode     *string
	CreatedAt      time.Time
	TestStartDate  *string
}

// aggResult 一次聚合的确定性校验和（供串行/并发一致性比对）
type aggResult struct {
	receipts     int
	contracts    int
	samples      int
	bucketSum    int // 三桶 + pending + todayTest 之和
	rateDenomSum int // 三材料 total 之和
}

// runAggregation 镜像 summary_service.DashboardStats：4 条独立查询 + 内存归约。
func runAggregation(db *gorm.DB) (aggResult, error) {
	var rows []receiptRow
	if err := db.Table("sample_receipts").
		Select(`commission_code, category_code, project_name, flow_status, result,
			report_code, created_at, test_start_date`).
		Where("tenant_id = ?", tenantID).
		Order("commission_date desc, commission_code asc").
		Find(&rows).Error; err != nil {
		return aggResult{}, err
	}
	var contractCount, sampleCount int64
	if err := db.Table("contracts").Where("tenant_id = ?", tenantID).
		Count(&contractCount).Error; err != nil {
		return aggResult{}, err
	}
	if err := db.Table("samples").Where("tenant_id = ?", tenantID).
		Count(&sampleCount).Error; err != nil {
		return aggResult{}, err
	}
	type rnRow struct{ Code, SummaryName string }
	var rnRows []rnRow
	if err := db.Table("inspection_report_names").
		Select(`code, COALESCE(summary_name, '') AS "summary_name"`).
		Find(&rnRows).Error; err != nil {
		return aggResult{}, err
	}
	summaryNameByCode := map[string]string{}
	for _, r := range rnRows {
		summaryNameByCode[r.Code] = r.SummaryName
	}
	// 内存归约（镜像 bucket/countIf/qualifiedRate 的消费逻辑，压缩为计数和）
	res := aggResult{
		receipts:  len(rows),
		contracts: int(contractCount),
		samples:   int(sampleCount),
	}
	bucket := map[string]bool{
		"receiving": true, "task_assignment": true, "data_entry": true,
		"review": true, "approval": true, "issuance": true, "archived": true,
	}
	total := map[string]int{}
	for _, r := range rows {
		if bucket[r.FlowStatus] {
			res.bucketSum++
		}
		mat := materialOf(r.CategoryCode, summaryNameByCode)
		if mat != "" {
			total[mat]++
		}
	}
	for _, m := range []string{"concrete", "rebar", "sand"} {
		res.rateDenomSum += total[m]
	}
	return res, nil
}

var materialKeywords = map[string][]string{
	"concrete": {"混凝土", "水泥"},
	"rebar":    {"钢筋", "钢材", "焊接", "机械连接", "连接"},
	"sand":     {"砂", "碎（卵）石", "轻集料", "颗粒级配"},
}

func materialOf(categoryCode string, byCode map[string]string) string {
	name := byCode[categoryCode]
	for _, mat := range []string{"concrete", "rebar", "sand"} {
		for _, kw := range materialKeywords[mat] {
			if contains(name, kw) {
				return mat
			}
		}
	}
	return ""
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// benchSerial 串行：逐次执行聚合 N 次。
func benchSerial(db *gorm.DB) (aggResult, time.Duration) {
	ref, err := runAggregation(db)
	if err != nil {
		fail("serial warmup: %v", err)
	}
	start := time.Now()
	for i := 0; i < nRuns; i++ {
		r, err := runAggregation(db)
		if err != nil {
			fail("serial run %d: %v", i, err)
		}
		if r != ref {
			fail("serial run %d checksum mismatch: %+v vs %+v", i, r, ref)
		}
	}
	return ref, time.Since(start)
}

// benchWorkers goroutine worker pool：jobs 通道派发，results 通道归约。
func benchWorkers(db *gorm.DB, workers int) (aggResult, time.Duration) {
	ref, err := runAggregation(db)
	if err != nil {
		fail("workers warmup: %v", err)
	}
	jobs := make(chan int, nRuns)
	results := make(chan aggResult, nRuns)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				r, err := runAggregation(db)
				if err != nil {
					fail("worker run: %v", err)
				}
				results <- r
			}
		}()
	}
	start := time.Now()
	for i := 0; i < nRuns; i++ {
		jobs <- i
	}
	close(jobs)
	// 归约：主 goroutine 逐个收结果比对校验和
	go func() {
		wg.Wait()
		close(results)
	}()
	sum := 0
	for r := range results {
		if r != ref {
			fail("worker checksum mismatch: %+v vs %+v", r, ref)
		}
		sum += r.receipts
	}
	_ = sum
	return ref, time.Since(start)
}

// benchGoroutineCost 批量 spawn goroutines 的创建耗时与内存增量（runtime.MemStats 法）。
func benchGoroutineCost(n int) (create time.Duration, heapDeltaKB float64, peak int) {
	release := make(chan struct{})
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	base := runtime.NumGoroutine()
	start := time.Now()
	for i := 0; i < n; i++ {
		go func() { <-release }()
	}
	create = time.Since(start)
	peak = runtime.NumGoroutine() - base
	runtime.ReadMemStats(&after)
	heapDeltaKB = float64(after.HeapAlloc-before.HeapAlloc) / 1024.0
	close(release)
	runtime.GC()
	return
}

func fail(f string, args ...any) {
	fmt.Fprintf(os.Stderr, "FATAL: "+f+"\n", args...)
	os.Exit(1)
}

// connectDB 打开隔离库连接并配池上限（main 与 -race 测试共用）。
func connectDB() *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fail("connect: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		fail("sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxOpenConns)
	return db
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())
	db := connectDB()

	for i := 0; i < warmups; i++ {
		if _, err := runAggregation(db); err != nil {
			fail("warmup: %v", err)
		}
	}

	ref, serialDur := benchSerial(db)
	fmt.Printf("checksum: %+v\n", ref)
	fmt.Printf("serial  N=%d total_ms=%.1f mean_ms=%.3f throughput=%.2f ops/s\n",
		nRuns, ms(serialDur), ms(serialDur)/nRuns, float64(nRuns)/serialDur.Seconds())

	for _, w := range []int{4, 8, 16} {
		_, dur := benchWorkers(db, w)
		fmt.Printf("workers=%d N=%d total_ms=%.1f mean_ms=%.3f throughput=%.2f ops/s\n",
			w, nRuns, ms(dur), ms(dur)/nRuns, float64(nRuns)/dur.Seconds())
	}

	fmt.Printf("goroutine cost (NumCPU=%d, GOMAXPROCS=%d):\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))
	for _, n := range []int{1000, 10000} {
		create, heapKB, peak := benchGoroutineCost(n)
		fmt.Printf("spawn=%d create_ms=%.3f heap_delta_kb=%.1f peak_extra_goroutines=%d\n",
			n, ms(create), heapKB, peak)
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000.0 }
