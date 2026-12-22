// 教学片段：写作期引入示例，演示 text[] 列经 pq.StringArray 的读路径；
// lib/pq 冻结 tag go.mod 未引入，写路径禁用；表名与列均为虚构示意
package sample

import "github.com/lib/pq"

type Document struct {
	Id   string         `gorm:"column:id;type:uuid;primaryKey"`
	Tags pq.StringArray `gorm:"column:tags;type:text[]"`
}

// 读路径一：整行扫描，Tags 自动映射为 []string
var row Document
db.Where("id = ?", id).First(&row)

// 读路径二：数组包含查询，条件推给 PostgreSQL，仍是一条 SQL
var matched []Document
db.Where("? = ANY(tags)", "go").Find(&matched)