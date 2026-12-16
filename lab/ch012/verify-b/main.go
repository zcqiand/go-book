// Command verifyb — ch012 实测 B 臂起服入口。
//
// 叠加链（外→内）：logmw.RequestLogger（教学片段，最外层）→ probe outer →
// probe inner → harness.Assemble(db)（saas 仓实码：withCORS → ServeMux）。
// 与 A 臂洋葱序探针同款 probeLayer（打印格式一致，时序读数可对照）。
// 教学片段与仓内实码分层标注：probe/probe/logmw 均教学片段；harness.Assemble
// 是仓内实码（tag v0.2.6-20261215，只读快照）。
package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"saas-identity-platform-go/internal/impl/harness"
	"saas-identity-platform-go/verifyb/logmw"
)

// probeLayer — A 臂同款观测探针（教学片段口径）。
func probeLayer(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Printf("[probe] %-5s IN  %s %s\n", name, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		fmt.Printf("[probe] %-5s OUT %s %s layer=%v total=%v\n",
			name, r.Method, r.URL.Path, time.Since(start), time.Since(start))
	})
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL required")
	}
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		log.Fatal("SERVER_PORT required")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	real := harness.Assemble(db) // 仓内实码装配链：withCORS → ServeMux
	stack := logmw.RequestLogger(slog.Default(),
		probeLayer("outer", probeLayer("inner", real)))
	addr := ":" + port
	slog.Info("listening", "addr", addr)
	log.Fatalf("verifyb exit: %v", http.ListenAndServe(addr, stack))
}
