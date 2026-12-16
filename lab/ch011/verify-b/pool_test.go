package ch011verifyb

import (
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"
)

// poolPhase — concurrent-read comparison on the same DB/machine:
// tier 1 = repo reality (zero pool config -> database/sql defaults),
// tier 2 = explicit pool (teaching snippet: SetMaxOpenConns(8)/SetMaxIdleConns(8)
// + SetConnMaxLifetime(30m); rationale: open=worker count, idle=open avoids
// reconnect churn, lifetime bounds stale conns).
// Scenario: 8 goroutines x 25 single-row queries = 200 ORM ops per round.
func poolPhase(t *testing.T) map[string]any {
	t.Helper()

	buildHandle := func(pinned bool) *gorm.DB {
		db, _, err := openGormWithLogger()
		if err != nil {
			t.Fatalf("open gorm: %v", err)
		}
		if pinned {
			sqlDB, err := db.DB()
			if err != nil {
				t.Fatalf("db.DB: %v", err)
			}
			sqlDB.SetMaxOpenConns(8)
			sqlDB.SetMaxIdleConns(8)
			sqlDB.SetConnMaxLifetime(30 * time.Minute)
		}
		return db
	}

	runScenario := func(db *gorm.DB) int64 {
		var wg sync.WaitGroup
		st := time.Now()
		for w := 0; w < 8; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 25; i++ {
					var rows []map[string]any
					if err := db.Table("inspection_models").
						Where("code = ?", "C30").Find(&rows).Error; err != nil {
						panic(err)
					}
					if len(rows) != 1 {
						panic(fmt.Sprintf("pool scenario rows=%d want 1", len(rows)))
					}
				}
			}()
		}
		wg.Wait()
		return time.Since(st).Milliseconds()
	}

	defaultDB := buildHandle(false)
	pinnedDB := buildHandle(true)

	// warmup one round each (connection establishment etc.)
	runScenario(defaultDB)
	runScenario(pinnedDB)

	// 3 rounds alternating to cancel machine drift
	type round struct {
		Tier string `json:"tier"`
		Ms   int64  `json:"ms"`
	}
	var rounds []round
	for r := 0; r < 3; r++ {
		rounds = append(rounds, round{"default", runScenario(defaultDB)})
		rounds = append(rounds, round{"pinned_8_8_30m", runScenario(pinnedDB)})
	}

	dDef := []int64{rounds[0].Ms, rounds[2].Ms, rounds[4].Ms}
	dPin := []int64{rounds[1].Ms, rounds[3].Ms, rounds[5].Ms}
	med := func(v []int64) int64 {
		c := append([]int64(nil), v...)
		sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
		return c[len(c)/2]
	}
	fmt.Printf("pool default rounds=%v pinned rounds=%v\n", dDef, dPin)

	writeRaw("pool-rounds.txt",
		"scenario: 8 goroutines x 25 ORM single-row queries = 200 ops/round\n"+
			"tier default  = gorm.Open(&gorm.Config{}) zero pool config (repo reality; database/sql defaults MaxIdleConns=2, MaxOpenConns unlimited, lifetime infinite)\n"+
			"tier pinned   = SetMaxOpenConns(8) + SetMaxIdleConns(8) + SetConnMaxLifetime(30m) (teaching snippet)\n"+
			fmt.Sprintf("rounds default: r1=%dms r2=%dms r3=%dms median=%dms\n", dDef[0], dDef[1], dDef[2], med(dDef))+
			fmt.Sprintf("rounds pinned : r1=%dms r2=%dms r3=%dms median=%dms\n", dPin[0], dPin[1], dPin[2], med(dPin)))

	return map[string]any{
		"scenario":        "8 goroutines x 25 ORM single-row queries = 200 ops/round; warmup 1 round each; 3 alternating rounds",
		"tier_default":    map[string]any{"config": "zero pool config (repo reality, &gorm.Config{})", "underlying": "database/sql defaults: MaxIdleConns=2, MaxOpenConns=0 (unlimited), ConnMaxLifetime=0", "rounds_ms": dDef, "median_ms": med(dDef)},
		"tier_pinned":     map[string]any{"config": "SetMaxOpenConns(8)+SetMaxIdleConns(8)+SetConnMaxLifetime(30m) (teaching snippet; rationale: open=worker count, idle=open avoids reconnect churn, lifetime bounds stale conns)", "rounds_ms": dPin, "median_ms": med(dPin)},
		"rounds_detail":   rounds,
		"stat_method":     "3 alternating rounds per tier; median of 3; unit=ms wall clock per 200-op round",
	}
}
