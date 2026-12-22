package gormdemo

import (
	"log"
	"time"

	"gorm.io/gorm"
)

// hookProbe 演示模型：struct 标签声明 ORM 映射规则（列名、主键、长度）。
// 形态取自 ch011 verify-b 实测工程的独立表 hook_probe（测毕即删，不碰种子表）。
type hookProbe struct {
	Code      string    `gorm:"column:code;primaryKey;size:64"`
	Name      string    `gorm:"column:name;size:128"`
	SortOrder int32     `gorm:"column:sort_order"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName 目标表名不符合 GORM 缺省复数蛇形约定时显式声明（本表名为单数）。
func (hookProbe) TableName() string { return "hook_probe" }

// BeforeCreate 先于 INSERT 执行：此处改写过的字段值就是最终落库值，
// 实测验证改写确实进库（sort_order 1 改 7700、name 追加后缀均与库复核一致）。
func (p *hookProbe) BeforeCreate(tx *gorm.DB) error {
	p.SortOrder = 7700
	p.Name = p.Name + "-hooked"
	return nil
}

// BeforeUpdate 先于 UPDATE 执行：SetColumn 对 struct 与 map 两种更新形态都生效，
// 直接改 receiver 字段只覆盖 struct 形态，跨形态复用的写法必须走 SetColumn。
func (p *hookProbe) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.SetColumn("sort_order", int32(88))
	return nil
}

// AfterCreate 在 INSERT 之后执行：只安排副作用收尾（审计、通知），不再改字段。
// 影响行数要在操作返回后读 db.RowsAffected，钩子内读不到可靠值（实测恒为 0）。
func (p *hookProbe) AfterCreate(tx *gorm.DB) error {
	log.Printf("hook_probe inserted code=%s", p.Code)
	return nil
}