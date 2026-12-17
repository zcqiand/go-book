package oauth

// token_race_test.go — 5.123①② 竞态机制钉（tracker：rails 先行定形状，go 同形镜像）：
// ① code claim 原子性：输家在赢家提交后 claim 必须 deleted=0 → 拒签（不再 read-then-delete
//   裸删照签）。用 PG 行锁造确定性交错：tx1 FOR UPDATE 锁行 → 输家读完行后在 claim DELETE
//   上阻塞（pg_locks 探到 not granted 才放行）→ tx1 删行提交 → 输家醒来删 0 行。
// ② refresh 轮换原子性：签发段故障必须回滚恢复旧行（禁止「旧废新未落」半态）。
//   GORM 回调对 refresh 行 insert 注错，随后同一 refresh 必须可再次轮换。
// 两测均挂 I02（go 树 I03 已并入 I02，token 双 grant 同锚）。

import (
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"saas-identity-platform-go/internal/gen/entity"
	"saas-identity-platform-go/internal/impl/ids"
	"saas-identity-platform-go/internal/testsupport"
)

// fn: M04.F03.I02
func TestCodeClaimLoserGetsZeroRows(t *testing.T) {
	// 种子与 code 行落 autocommit 连接（须对赢家/输家两条独立连接可见），
	// cleanup 手工清污（防 saas_test 残留）；输家写入走独立事务整体回滚。
	seed := testsupport.DB(t)
	fx := testsupport.SeedAuth(t, seed)
	code := "ac_race_" + ids.NewUUID()[:8]
	redirect := "http://localhost/callback"
	row := entity.OauthCode{
		Id:          ids.NewUUID(),
		Code:        code,
		ClientId:    fx.Client.ClientId,
		UserId:      fx.User.Id,
		TenantId:    fx.Tenant.Id,
		RedirectUri: &redirect,
		ExpiresAt:   time.Now().Add(5 * time.Minute),
		CreatedAt:   time.Now(),
	}
	if err := seed.Create(&row).Error; err != nil {
		t.Fatalf("造 code 行失败: %v", err)
	}
	t.Cleanup(func() {
		_ = seed.Where("code = ?", code).Delete(&entity.OauthCode{})
		_ = seed.Where("client_id = ?", fx.Client.ClientId).Delete(&entity.OauthClient{})
		_ = seed.Where("id = ?", fx.Member.Id).Delete(&entity.TenantMember{})
		_ = seed.Where("id = ?", fx.User.Id).Delete(&entity.SysUser{})
		_ = seed.Where("id = ?", fx.Tenant.Id).Delete(&entity.Tenant{})
	})

	// 赢家：独立事务锁行（未提交）
	tx1 := seed.Begin()
	t.Cleanup(func() { _ = tx1.Rollback() })
	var locked entity.OauthCode
	if err := tx1.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("code = ?", code).First(&locked).Error; err != nil {
		t.Fatalf("赢家锁行失败: %v", err)
	}

	// 输家：独立事务（读到已提交行；claim DELETE 阻塞在 tx1 行锁上）
	ldb := testsupport.DB(t)
	loserTx := ldb.Begin()
	t.Cleanup(func() { _ = loserTx.Rollback() })

	loser := &TokenService{
		DB: loserTx, GrantType: "authorization_code",
		ClientID: fx.Client.ClientId, Code: code, RedirectURI: redirect,
	}
	resCh := make(chan error, 1)
	go func() {
		_, err := loser.Call()
		resCh <- err
	}()

	// 等输家阻塞在 claim DELETE 的行锁上（交错前提），超时即前提不成立
	deadline := time.Now().Add(5 * time.Second)
	blocked := false
	for time.Now().Before(deadline) {
		var n int64
		if err := seed.Raw("SELECT count(*) FROM pg_locks WHERE NOT granted").Scan(&n).Error; err != nil {
			t.Fatalf("pg_locks 探测失败: %v", err)
		}
		if n > 0 {
			blocked = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !blocked {
		t.Fatal("输家未在行锁上阻塞——确定性交错前提不成立")
	}

	// 赢家删行并提交 → 输家醒来 claim 删 0 行
	if err := tx1.Where("code = ?", code).Delete(&entity.OauthCode{}).Error; err != nil {
		t.Fatalf("赢家删行失败: %v", err)
	}
	if err := tx1.Commit().Error; err != nil {
		t.Fatalf("赢家提交失败: %v", err)
	}

	select {
	case err := <-resCh:
		var fe *familyE
		if !errors.As(err, &fe) || fe.Code != "INVALID_GRANT" {
			t.Fatalf("deleted=0 的输家必须拒签 INVALID_GRANT（并发双花），得 %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("输家未在赢家提交后返回（锁等待未释放？）")
	}

	var issued int64
	if err := loserTx.Model(&entity.OauthAccessToken{}).Count(&issued).Error; err != nil {
		t.Fatalf("统计签发对失败: %v", err)
	}
	if issued != 0 {
		t.Fatalf("输家不得再签 token 对，实签 %d", issued)
	}
}

// fn: M04.F03.I02
func TestRefreshRotationFailureRestoresOldToken(t *testing.T) {
	db := testsupport.Tx(t)
	fx := testsupport.SeedAuth(t, db)
	now := time.Now()
	access := entity.OauthAccessToken{
		Id: ids.NewUUID(), TokenId: "at_" + ids.NewUUID(), AccessToken: "n/a",
		ClientId: fx.Client.ClientId, UserId: &fx.User.Id, TenantId: &fx.Tenant.Id,
		TokenType: "Bearer", ExpiresAt: now.Add(time.Hour), Revoked: false, CreatedAt: now,
	}
	if err := db.Create(&access).Error; err != nil {
		t.Fatalf("造 access 行失败: %v", err)
	}
	rt := "rt_race_" + ids.NewUUID()[:8]
	if err := db.Create(&entity.OauthRefreshToken{
		Id: ids.NewUUID(), RefreshToken: rt, AccessTokenId: access.Id,
		ClientId: fx.Client.ClientId, UserId: &fx.User.Id, TenantId: &fx.Tenant.Id,
		ExpiresAt: now.Add(30 * 24 * time.Hour), Revoked: false, CreatedAt: now,
	}).Error; err != nil {
		t.Fatalf("造 refresh 行失败: %v", err)
	}

	// 注错：refresh 行 insert 中断（签发段故障）
	svcDB := db.Session(&gorm.Session{})
	fail := func(tx *gorm.DB) {
		if tx.Statement.Table == "oauth_refresh_token" {
			_ = tx.AddError(errors.New("db fault mid-rotation"))
		}
	}
	if err := svcDB.Callback().Create().Before("gorm:create").Register("test:fail_refresh_insert", fail); err != nil {
		t.Fatalf("注册注错回调失败: %v", err)
	}
	failing := &TokenService{DB: svcDB, GrantType: "refresh_token", ClientID: fx.Client.ClientId, RefreshToken: rt}
	if _, err := failing.Call(); err == nil {
		t.Fatal("签发段注错后必须失败")
	}
	// callback 挂在共享 config 上：重试前必须摘除，否则注错会波及 retry
	_ = db.Callback().Create().Remove("test:fail_refresh_insert")

	// 轮换段事务回滚：旧行 revoked 已还原 → 同一 refresh 可再次轮换
	retry := &TokenService{DB: db, GrantType: "refresh_token", ClientID: fx.Client.ClientId, RefreshToken: rt}
	out, err := retry.Call()
	if err != nil {
		t.Fatalf("签发段失败后旧 refresh 必须仍可用（回滚恢复），得 %v", err)
	}
	if out["access_token"] == "" || out["refresh_token"] == "" {
		t.Fatalf("重试轮换应签出新对，得 %v", out)
	}
}
