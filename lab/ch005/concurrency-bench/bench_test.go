// bench_test.go — -race 实操载体：worker pool 并发聚合跑 -race 检测器（一次性实测件）
package main

import "testing"

// TestWorkerPoolRace 用 go test -race 跑：channel 派发 + channel 归约的
// worker pool 各自持局部结果，无共享变量写入——预期干净通过。
func TestWorkerPoolRace(t *testing.T) {
	if testing.Short() {
		t.Skip("short 模式跳过")
	}
	db := connectDB()
	_, serial := benchWorkers(db, 8)
	if serial <= 0 {
		t.Fatal("duration must be positive")
	}
}
