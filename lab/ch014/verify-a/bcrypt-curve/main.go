// main.go — bcrypt 成本因子-耗时实测曲线（ch014 verify-a，exec 独有素材要求 cost 8-14）。
// 用途：x/crypto v0.58.0 GenerateFromPassword/CompareHashAndPassword 逐成本计时；
//       同时输出 cost=10 hash 供起服实录 bcrypt 分支（灌库用）。
// 输入：无（固定口令 dev123456=家族 dev 种子口令）。
// 输出：stdout 逐行 cost 读数 + HASH10=<hash>（由调用方 tee 进 raw/）。
// 确定性：非严格确定（计时受机器负载影响），量级与翻倍规律稳定。
// 复用提示：改 cost 区间只动循环界；零网运行（GOPROXY=off，模块缓存已有 v0.58.0）。
package main

import (
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func medianOf(n int, f func()) time.Duration {
	ds := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		t0 := time.Now()
		f()
		ds = append(ds, time.Since(t0))
	}
	// 插入排序取中位（n 很小）
	for i := 1; i < len(ds); i++ {
		for j := i; j > 0 && ds[j] < ds[j-1]; j-- {
			ds[j], ds[j-1] = ds[j-1], ds[j]
		}
	}
	return ds[len(ds)/2]
}

func main() {
	const pw = "dev123456"
	fmt.Println("bcrypt-curve: x/crypto v0.58.0, pw=dev123456")

	hash10, err := bcrypt.GenerateFromPassword([]byte(pw), 10)
	if err != nil {
		fmt.Println("ERR gen10:", err)
		return
	}
	fmt.Println("HASH10=" + string(hash10))

	fmt.Println("cost\thash_len\tgen_median_ms\tverify_median_ms")
	for cost := 8; cost <= 14; cost++ {
		h, err := bcrypt.GenerateFromPassword([]byte(pw), cost)
		if err != nil {
			fmt.Printf("ERR\tcost=%d\t%v\n", cost, err)
			continue
		}
		gen := medianOf(3, func() { _, _ = bcrypt.GenerateFromPassword([]byte(pw), cost) })
		ver := medianOf(5, func() { _ = bcrypt.CompareHashAndPassword(h, []byte(pw)) })
		fmt.Printf("%d\t%d\t%.1f\t%.1f\n", cost, len(h),
			float64(gen.Microseconds())/1000.0, float64(ver.Microseconds())/1000.0)
	}
}
