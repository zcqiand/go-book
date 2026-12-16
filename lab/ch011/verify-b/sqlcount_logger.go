package ch011verifyb

import (
	"context"
	"log"
	"sync"
	"time"

	gormlogger "gorm.io/gorm/logger"
)

// sqlCountLogger — GORM Logger implementation that counts every executed SQL
// statement and captures its text (variables inlined by GORM's ExplainSQL).
// This is the empirical SQL-statement counter required by the measure card:
// per-operation counts are read as counter deltas, never estimated.
type sqlCountLogger struct {
	mu   sync.Mutex
	n    int
	sqls []string
}

func newSQLCountLogger() *sqlCountLogger { return &sqlCountLogger{} }

func (l *sqlCountLogger) LogMode(gormlogger.LogLevel) gormlogger.Interface { return l }

func (l *sqlCountLogger) Info(context.Context, string, ...interface{})  {}
func (l *sqlCountLogger) Warn(context.Context, string, ...interface{})  {}
func (l *sqlCountLogger) Error(context.Context, string, ...interface{}) {}

func (l *sqlCountLogger) Trace(_ context.Context, _ time.Time, fc func() (string, int64), err error) {
	sql, _ := fc()
	l.mu.Lock()
	l.n++
	if len(l.sqls) < 2000 {
		l.sqls = append(l.sqls, sql)
	}
	l.mu.Unlock()
	if err != nil {
		log.Printf("SQL-ERR: %v sql=%s", err, sql)
	}
}

// count returns the statement count and resets nothing (delta-style reads).
func (l *sqlCountLogger) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n
}

// firstSQL returns the first captured SQL text (verbatim).
func (l *sqlCountLogger) firstSQL() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.sqls) == 0 {
		return ""
	}
	return l.sqls[0]
}

// allSQL returns a copy of every captured SQL text (verbatim, capped).
func (l *sqlCountLogger) allSQL() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.sqls))
	copy(out, l.sqls)
	return out
}
