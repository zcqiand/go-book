package ch011verifyb

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// modelRow — scan target for the raw database/sql side (same 7 columns).
type modelRow struct {
	Code                 string
	InspectionObjectCode sql.NullString
	Name                 string
	Remark               sql.NullString
	SortOrder            int32
	CreatedAt            sql.NullTime
	UpdatedAt            sql.NullTime
}

type aggRow struct {
	InspectionObjectCode string `gorm:"column:inspection_object_code"`
	N                    int64  `gorm:"column:n"`
}

// ormVsRawPhase — three query groups, ORM (GORM, repo-style map DTO) vs raw
// database/sql (pgx stdlib driver, struct scan). Same DB, same seed, same machine.
func ormVsRawPhase(t *testing.T) []stats {
	t.Helper()

	ormDB, ormLog, err := openGormWithLogger()
	if err != nil {
		t.Fatalf("open gorm: %v", err)
	}
	rawDB, err := sql.Open("pgx", verifyDSN)
	if err != nil {
		t.Fatalf("open raw: %v", err)
	}
	defer rawDB.Close()

	const code = "C30"
	var out []stats

	// ---- Q1: full list + ordering (98 rows, repo List semantics) ----
	q1orm := func() (int, error) {
		var rows []map[string]any
		if err := ormDB.Table("inspection_models").
			Order("sort_order asc, code asc").Find(&rows).Error; err != nil {
			return 0, err
		}
		return len(rows), nil
	}
	q1raw := func() (int, error) {
		rs, err := rawDB.Query(q1Raw)
		if err != nil {
			return 0, err
		}
		defer rs.Close()
		n := 0
		for rs.Next() {
			var m modelRow
			if err := rs.Scan(&m.Code, &m.InspectionObjectCode, &m.Name, &m.Remark, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt); err != nil {
				return 0, err
			}
			n++
		}
		return n, rs.Err()
	}
	s1o := measure("Q1 list+order (98 rows)", "ORM gorm.Table.Find map DTO", 300, 20, q1orm)
	s1r := measure("Q1 list+order (98 rows)", "raw database/sql struct scan", 300, 20, q1raw)
	out = append(out, s1o, s1r)
	if s1o.ReturnedRows != 98 || s1r.ReturnedRows != 98 {
		t.Fatalf("Q1 rows mismatch orm=%d raw=%d want 98", s1o.ReturnedRows, s1r.ReturnedRows)
	}

	// ---- Q2: single row by code ----
	q2orm := func() (int, error) {
		var rows []map[string]any
		if err := ormDB.Table("inspection_models").
			Where("code = ?", code).Find(&rows).Error; err != nil {
			return 0, err
		}
		return len(rows), nil
	}
	q2raw := func() (int, error) {
		var m modelRow
		err := rawDB.QueryRow(q2Raw, code).
			Scan(&m.Code, &m.InspectionObjectCode, &m.Name, &m.Remark, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt)
		if err != nil {
			return 0, err
		}
		return 1, nil
	}
	s2o := measure("Q2 single row by code", "ORM gorm.Table.Where.Find map DTO", 300, 20, q2orm)
	s2r := measure("Q2 single row by code", "raw database/sql struct scan", 300, 20, q2raw)
	out = append(out, s2o, s2r)
	if s2o.ReturnedRows != 1 || s2r.ReturnedRows != 1 {
		t.Fatalf("Q2 rows mismatch orm=%d raw=%d want 1", s2o.ReturnedRows, s2r.ReturnedRows)
	}

	// ---- Q3: aggregate GROUP BY on inspection_grades (14 groups) ----
	q3orm := func() (int, error) {
		var rows []aggRow
		if err := ormDB.Table("inspection_grades").
			Select("inspection_object_code, count(*) AS n").
			Group("inspection_object_code").
			Order("inspection_object_code").Scan(&rows).Error; err != nil {
			return 0, err
		}
		return len(rows), nil
	}
	q3raw := func() (int, error) {
		rs, err := rawDB.Query(q3Raw)
		if err != nil {
			return 0, err
		}
		defer rs.Close()
		n := 0
		for rs.Next() {
			var obj string
			var cnt int64
			if err := rs.Scan(&obj, &cnt); err != nil {
				return 0, err
			}
			n++
		}
		return n, rs.Err()
	}
	s3o := measure("Q3 aggregate GROUP BY (14 groups)", "ORM gorm.Table.Select.Group.Scan", 300, 20, q3orm)
	s3r := measure("Q3 aggregate GROUP BY (14 groups)", "raw database/sql struct scan", 300, 20, q3raw)
	out = append(out, s3o, s3r)
	if s3o.ReturnedRows != 14 || s3r.ReturnedRows != 14 {
		t.Fatalf("Q3 groups mismatch orm=%d raw=%d want 14", s3o.ReturnedRows, s3r.ReturnedRows)
	}

	// Verbatim SQL texts: each group runs exactly 20 warmup + 300 measured ops,
	// all through the same logger, in order -> indices 0 / 320 / 640.
	all := ormLog.allSQL()
	if len(all) < 960 {
		t.Fatalf("expected >=960 captured SQL statements, got %d", len(all))
	}
	writeRaw("sql-orm-q1.txt", all[0]+"\n")
	writeRaw("sql-orm-q2.txt", all[320]+"\n")
	writeRaw("sql-orm-q3.txt", all[640]+"\n")

	// SQL counts per op (empirical): fresh delta read around one re-run per ORM op.
	ormOps := []struct {
		name string
		op   func() (int, error)
		idx  int // index into out for the ORM-side stat
	}{
		{"Q1", q1orm, 0}, {"Q2", q2orm, 2}, {"Q3", q3orm, 4},
	}
	for _, oo := range ormOps {
		before := ormLog.count()
		rows, err := oo.op()
		if err != nil {
			t.Fatalf("sql count re-run %s: %v", oo.name, err)
		}
		_ = rows
		out[oo.idx].SQLCountPerOp = ormLog.count() - before
	}
	for i := range out {
		if out[i].Impl[0:3] != "ORM" {
			out[i].SQLCountPerOp = 1
			out[i].Note = "single Query/QueryRow call, count=1 by construction (one statement)"
		}
	}
	writeRaw("sql-rawside-q1.txt", q1Raw+"\n")
	writeRaw("sql-rawside-q2.txt", q2Raw+"\n")
	writeRaw("sql-rawside-q3.txt", q3Raw+"\n")
	fmt.Printf("ORM-vs-raw done: %d stats entries\n", len(out))
	return out
}
