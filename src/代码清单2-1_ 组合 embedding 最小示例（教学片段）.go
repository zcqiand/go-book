// Audit 四域码表共用的审计列，承载两个公共时间戳字段。
type Audit struct {
    CreatedAt time.Time
    UpdatedAt time.Time
}

// Grade 以等级域为例：按类型名嵌入，不写字段名。
type Grade struct {
    Audit
    Code   string
}