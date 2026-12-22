package main

// dbsetup.go — 隔离库 x029_ch035_verify 建表 + 种子数据（ch020 verify dbsetup.go 逐字承接，
// 隔离库常量已在 store.go 具名，本文件不重复声明）。
// 段二b 交接件：tenantUUID/roleUUID 助手按 receipt-b1-seg2a.md 交接面落在本文件。
// 隔离库纪律：禁碰共享实例；默认只验计数不重灌（段一已由 _work/scripts/seed_ch035_db.py
// 灌种并留痕）；计数不符才走 TRUNCATE+重灌幂等路径（同种子纯函数，结果与段一逐字一致）。

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

// 种子拓扑常量（ch020 dbsetup.go 逐字承接）。
const (
	tenantN   = 4
	rolesPerT = 5
	menuN     = 20
	sigN      = 10
	usersPerT = 40
)

func tenantUUID(t int) string {
	return fmt.Sprintf("a0000000-0000-0000-0000-00000000000%d", t+1)
}

func roleUUID(t, r int) string {
	return fmt.Sprintf("b0000000-0000-0000-0000-00%d%d00000000", t+1, r+1)
}

func menuUUID(m int) string {
	return fmt.Sprintf("c0000000-0000-0000-0000-%08d0000", m+1)
}

// missingRoleUUID 穿透实测用：保证不在种子集内的合法 UUID 形态角色 id。
const missingRoleUUID = "f0000000-0000-0000-0000-000000000001"

// sigOfRole 角色所属菜单集签名。
func sigOfRole(t, r int) int { return (t*rolesPerT + r) % sigN }

// sigMenus 签名 s 的菜单下标集合（4 个，各签名互不重）。
func sigMenus(s int) []int {
	a := (3*s + 7) % sigN
	return []int{s, s + sigN, a, a + sigN}
}

// menuIDsOfRole 角色的菜单 uuid 列表（升序，与 baseline List 口径一致）。
func menuIDsOfRole(t, r int) []string {
	ids := make([]string, 0, 4)
	for _, m := range sigMenus(sigOfRole(t, r)) {
		ids = append(ids, menuUUID(m))
	}
	return ids
}

// seedCountsMatch 只读校验：隔离库种子计数与段一留痕口径一致则不重灌。
func seedCountsMatch(ctx context.Context) (bool, string, error) {
	conn, err := pgxConnect(ctx, verifyDSN)
	if err != nil {
		return false, "", fmt.Errorf("连接隔离库失败(库可能未建): %w", err)
	}
	defer conn.Close(ctx)
	var roles, links int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM sys_role").Scan(&roles); err != nil {
		return false, "", err
	}
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM sys_role_menu").Scan(&links); err != nil {
		return false, "", err
	}
	sum := fmt.Sprintf("sys_role=%d sys_role_menu=%d", roles, links)
	return roles == tenantN*rolesPerT && links == tenantN*rolesPerT*4, sum, nil
}

// setupDB 建隔离库（幂等）+ 计数校验；计数不符才重灌种子（TRUNCATE 先清后插），
// 实际执行的种子 SQL 写回 rawDir/seed.sql 留痕（ch020 同形态）。
func setupDB(ctx context.Context, rawDir string) (*Store, error) {
	admin, err := pgxConnect(ctx, adminDSN)
	if err != nil {
		return nil, fmt.Errorf("连接 PG admin 库失败: %w", err)
	}
	var exists bool
	if err := admin.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=$1)", verifyDB).Scan(&exists); err != nil {
		admin.Close(ctx)
		return nil, err
	}
	if !exists {
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+verifyDB); err != nil {
			admin.Close(ctx)
			return nil, fmt.Errorf("建库 %s 失败: %w", verifyDB, err)
		}
	}
	admin.Close(ctx)

	schema, err := os.ReadFile(rawDir + "/schema.sql")
	if err != nil {
		return nil, err
	}
	conn, err := pgxConnect(ctx, verifyDSN)
	if err != nil {
		return nil, fmt.Errorf("连接隔离库失败: %w", err)
	}
	defer conn.Close(ctx)
	// schema.sql 按分号切分逐条执行（文件内无函数体，安全；服务器侧可处理前导注释——
	// 段一新坑判例：不能按「首行 -- 跳块」切块，全块执行）
	for _, stmt := range strings.Split(string(schema), ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := conn.Exec(ctx, stmt); err != nil {
			return nil, fmt.Errorf("执行 schema 语句失败: %w\n语句: %s", err, stmt)
		}
	}

	ok, sum, err := seedCountsMatch(ctx)
	if err != nil {
		return nil, err
	}
	if ok {
		fmt.Println("种子计数一致，跳过重灌(只读消费):", sum)
		store, err := newStore(ctx, verifyDSN)
		if err != nil {
			return nil, err
		}
		return store, nil
	}

	// 重灌路径（幂等）：与 ch020 dbsetup.go 逐字同构；实际执行语句逐字留痕
	fmt.Println("种子计数不符，重灌:", sum)
	var log strings.Builder
	log.WriteString("-- 运行时生成于 setupDB（实际执行语句逐字留痕，复跑可对账）\n")
	if _, err := conn.Exec(ctx, "TRUNCATE sys_role_menu"); err != nil {
		return nil, err
	}
	if _, err := conn.Exec(ctx, "TRUNCATE sys_role"); err != nil {
		return nil, err
	}
	log.WriteString("TRUNCATE sys_role_menu;\nTRUNCATE sys_role;\n")

	batch := &pgx.Batch{}
	roleRows := 0
	for t := 0; t < tenantN; t++ {
		for r := 0; r < rolesPerT; r++ {
			name := fmt.Sprintf("role-t%d-r%d", t+1, r+1)
			batch.Queue("INSERT INTO sys_role (id, tenant_id, name) VALUES ($1,$2,$3)",
				roleUUID(t, r), tenantUUID(t), name)
			roleRows++
			log.WriteString(fmt.Sprintf("INSERT INTO sys_role (id, tenant_id, name) VALUES ('%s','%s','%s');\n",
				roleUUID(t, r), tenantUUID(t), name))
		}
	}
	linkRows := 0
	for t := 0; t < tenantN; t++ {
		for r := 0; r < rolesPerT; r++ {
			for _, mid := range menuIDsOfRole(t, r) {
				batch.Queue("INSERT INTO sys_role_menu (role_id, menu_id) VALUES ($1,$2)",
					roleUUID(t, r), mid)
				linkRows++
				log.WriteString(fmt.Sprintf("INSERT INTO sys_role_menu (role_id, menu_id) VALUES ('%s','%s');\n",
					roleUUID(t, r), mid))
			}
		}
	}
	if err := pgxRunBatch(ctx, conn, batch); err != nil {
		return nil, fmt.Errorf("灌种子失败: %w", err)
	}
	log.WriteString("COMMIT; -- 由 pgx SendBatch 事务提交\n")
	if err := os.WriteFile(rawDir+"/seed.sql", []byte(log.String()), 0o644); err != nil {
		return nil, err
	}
	fmt.Printf("重灌完成: sys_role=%d sys_role_menu=%d\n", roleRows, linkRows)

	store, err := newStore(ctx, verifyDSN)
	if err != nil {
		return nil, err
	}
	return store, nil
}

func pgxConnect(ctx context.Context, dsn string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		conn.Close(ctx)
		return nil, err
	}
	return conn, nil
}

func pgxRunBatch(ctx context.Context, conn *pgx.Conn, batch *pgx.Batch) error {
	br := conn.SendBatch(ctx, batch)
	defer br.Close()
	return br.Close()
}
