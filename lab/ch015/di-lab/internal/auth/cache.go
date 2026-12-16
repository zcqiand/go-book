// Package auth — 模拟 lab 仓 auth.SnapshotCache（进程内 TTL 快照缓存）。
//
// 每次 NewSnapshotCache 新建一份独立缓存实例——这正是 before 形态
// 「函数体内现取」导致跨调用状态丢失的根因之一。
package auth

import "time"

// SnapshotCache 进程内快照缓存。
type SnapshotCache struct {
	ttl     time.Duration
	entries map[string]string
}

// NewSnapshotCache 构造（签名与 lab-baseline 的 auth.NewSnapshotCache 对齐）。
func NewSnapshotCache(ttl time.Duration) *SnapshotCache {
	return &SnapshotCache{ttl: ttl, entries: map[string]string{}}
}

// TTL 缓存存活时长。
func (c *SnapshotCache) TTL() time.Duration { return c.ttl }

// Put 写入快照条目。
func (c *SnapshotCache) Put(key, value string) { c.entries[key] = value }
