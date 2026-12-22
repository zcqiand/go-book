package main

import (
	"errors"
	"fmt"
)

// errNotFound 哨兵错误：调用方判断「是不是找不到」只认这个值，
// 不必关心错误链在中间被包装过多少层。
var errNotFound = errors.New("record not found")

// ErrQuota 自定义错误类型：除「什么错」之外还携带结构化上下文，
// 调用方用 errors.As 解包后直接读字段，不必解析错误文案字符串。
type ErrQuota struct {
	Limit int
}

func (e *ErrQuota) Error() string {
	return fmt.Sprintf("quota exceeded: limit %d", e.Limit)
}

// createRecord 三分支的第一支：包装。%w 把底层错误包进新错误，
// 上层加语境（哪个业务动作失败），底层保真（具体原因原样保留）。
func createRecord(used, limit int, id string) error {
	if used >= limit {
		return fmt.Errorf("create record %s: %w", id, &ErrQuota{Limit: limit})
	}
	return fmt.Errorf("create record %s: %w", id, errNotFound)
}

// check 三分支的后两支：errors.Is 做相等性匹配，errors.As 做类型解包。
func check(err error) {
	var quota *ErrQuota
	switch {
	case errors.Is(err, errNotFound):
		// Is 沿错误链逐层比对，命中哨兵即真，调用方无须知道包装发生在哪一层。
		fmt.Println("Is 命中哨兵:", err)
	case errors.As(err, &quota):
		// As 沿错误链找指定类型，找到即解包进 quota，结构化字段随之可用。
		fmt.Println("As 解包类型: 配额上限", quota.Limit)
	default:
		// 两道判断都不命中：按不透明错误处理，只透传不猜测，
		// 避免对错误文案做脆弱的字符串匹配。
		fmt.Println("未知错误，原样上报:", err)
	}
}

func main() {
	check(createRecord(10, 10, "r-1")) // 超配额：链上是 ErrQuota
	check(createRecord(0, 10, "r-2"))  // 未命中：链上是哨兵 errNotFound
}