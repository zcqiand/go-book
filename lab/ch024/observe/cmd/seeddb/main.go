// Command seeddb — ch024 定位演练隔离库准备 CLI。
// 用法（隔离库只准 127.0.0.1:54321）：
//
//	go run ./cmd/seeddb
//
// 行为：确认 x029_ch024_verify 存在（缺失则 CREATE）→ DROP 全表重建 → 固定键种子
// → 打印种子结果 JSON（tenant_a/b 等，演练脚本对账用）。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"x029-ch024-observe/seeder"
)

func main() {
	adminDSN := flag.String("admin",
		"postgresql://postgres:postgres@127.0.0.1:54321/postgres",
		"admin 连接串（只能指向隔离实例 127.0.0.1:54321）")
	dbname := flag.String("db", "x029_ch024_verify", "演练库名")
	dsn := flag.String("dsn",
		"postgresql://postgres:postgres@127.0.0.1:54321/x029_ch024_verify",
		"演练库连接串")
	flag.Parse()

	if err := seeder.EnsureDatabase(*adminDSN, *dbname); err != nil {
		fmt.Fprintf(os.Stderr, "seeddb: %v\n", err)
		os.Exit(1)
	}
	res, err := seeder.Reset(*dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "seeddb: %v\n", err)
		os.Exit(1)
	}
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))
}
