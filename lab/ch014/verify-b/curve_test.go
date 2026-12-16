// 用途：ch014 实测任务卡 B——bcrypt 成本因子-耗时实测曲线（cost 8-14 三值实测）。
// 输入：无外部输入；固定密码样本 + golang.org/x/crypto/bcrypt（v0.58.0，对照 saas-baseline go.mod 实锚）。
// Output：raw/<pass>/measure.log（逐样本逐字耗时行）、raw/<pass>/samples.json（原始样本）、
//
//	raw/<pass>/summary.json（avg 聚合，禁 median/P95——ch011 计时粒度判例）。
//
// 是否确定性：否（计时实测）；同机器同负载量级可复现，单值不可复现。
// 复用提示：MEASURE_PASS=cold|warm 区分冷/热身遍；改密码样本或轮数需同步 receipt.md 口径。
package verifyb

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// 卡面口径：cost=8..14；轮数——cost 8-12 每值 7 轮采样，cost 13/14 单值秒级、每值 3 轮；
// 全部取 avg（ch011 判例：median/P95 禁引，本机计时粒度）。
var (
	measureCosts = []int{8, 9, 10, 11, 12, 13, 14}
	// 密码样本：正确/错误同长度（仅末位差 1 字符），对照恒时面。
	passwordOK  = "measurement-password-014"
	passwordBad = "measurement-password-015"
)

func roundsFor(cost int) int {
	if cost >= 13 {
		return 3
	}
	return 7
}

type sampleRow struct {
	Cost   int    `json:"cost"`
	Phase  string `json:"phase"`
	Sample int    `json:"sample"`
	Ns     int64  `json:"ns"`
	Ms     string `json:"ms"`
}

type summaryTier struct {
	Cost                int     `json:"cost"`
	Rounds              int     `json:"rounds"`
	GenerateAvgMs       float64 `json:"generate_avg_ms"`
	CompareCorrectAvgMs float64 `json:"compare_correct_avg_ms"`
	CompareWrongAvgMs   float64 `json:"compare_wrong_avg_ms"`
}

type summaryDoc struct {
	Pass  string        `json:"pass"`
	Costs []summaryTier `json:"tiers"`
}

func avgNs(v []int64) float64 {
	var s int64
	for _, x := range v {
		s += x
	}
	return float64(s) / float64(len(v))
}

func TestBcryptCostCurve(t *testing.T) {
	pass := os.Getenv("MEASURE_PASS")
	if pass == "" {
		pass = "warm"
	}
	dir := filepath.Join("raw", pass)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir raw: %v", err)
	}
	logFile, err := os.Create(filepath.Join(dir, "measure.txt"))
	if err != nil {
		t.Fatalf("create measure.log: %v", err)
	}
	defer logFile.Close()
	fmt.Fprintf(logFile, "# pass=%s password_ok=%q password_bad=%q len=%d\n", pass, passwordOK, passwordBad, len(passwordOK))

	var allRows []sampleRow
	var tiers []summaryTier

	for _, cost := range measureCosts {
		n := roundsFor(cost)
		pw := []byte(passwordOK)
		pwBad := []byte(passwordBad)
		var genNs, okNs, badNs []int64

		for i := 1; i <= n; i++ {
			// 1) GenerateFromPassword
			t0 := time.Now()
			hash, err := bcrypt.GenerateFromPassword(pw, cost)
			el := time.Since(t0)
			if err != nil {
				t.Fatalf("cost=%d generate err: %v", cost, err)
			}
			genNs = append(genNs, int64(el))
			row := sampleRow{Cost: cost, Phase: "generate", Sample: i, Ns: int64(el), Ms: fmt.Sprintf("%.3f", float64(el)/1e6)}
			allRows = append(allRows, row)
			fmt.Fprintf(logFile, "cost=%d phase=generate sample=%d ns=%d ms=%s\n", cost, i, int64(el), row.Ms)

			// 2) CompareHashAndPassword 正确密码（必须 err==nil）
			t1 := time.Now()
			err = bcrypt.CompareHashAndPassword(hash, pw)
			el1 := time.Since(t1)
			if err != nil {
				t.Fatalf("cost=%d 正确密码被拒: %v", cost, err)
			}
			okNs = append(okNs, int64(el1))
			row1 := sampleRow{Cost: cost, Phase: "compare_correct", Sample: i, Ns: int64(el1), Ms: fmt.Sprintf("%.3f", float64(el1)/1e6)}
			allRows = append(allRows, row1)
			fmt.Fprintf(logFile, "cost=%d phase=compare_correct sample=%d ns=%d ms=%s\n", cost, i, int64(el1), row1.Ms)

			// 3) CompareHashAndPassword 错误密码（必须 err!=nil；恒时面对照）
			t2 := time.Now()
			err2 := bcrypt.CompareHashAndPassword(hash, pwBad)
			el2 := time.Since(t2)
			if err2 == nil {
				t.Fatalf("cost=%d 错误密码被接受", cost)
			}
			badNs = append(badNs, int64(el2))
			row2 := sampleRow{Cost: cost, Phase: "compare_wrong", Sample: i, Ns: int64(el2), Ms: fmt.Sprintf("%.3f", float64(el2)/1e6)}
			allRows = append(allRows, row2)
			fmt.Fprintf(logFile, "cost=%d phase=compare_wrong sample=%d ns=%d ms=%s\n", cost, i, int64(el2), row2.Ms)
		}

		tiers = append(tiers, summaryTier{
			Cost:                cost,
			Rounds:              n,
			GenerateAvgMs:       avgNs(genNs) / 1e6,
			CompareCorrectAvgMs: avgNs(okNs) / 1e6,
			CompareWrongAvgMs:   avgNs(badNs) / 1e6,
		})
	}

	sj, _ := json.MarshalIndent(summaryDoc{Pass: pass, Costs: tiers}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "summary.json"), sj, 0o644); err != nil {
		t.Fatalf("write summary.json: %v", err)
	}
	rj, _ := json.MarshalIndent(allRows, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "samples.json"), rj, 0o644); err != nil {
		t.Fatalf("write samples.json: %v", err)
	}
}
