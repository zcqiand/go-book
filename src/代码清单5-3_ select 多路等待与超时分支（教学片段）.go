// select 多路等待与超时分支：同时等两个 channel，超时放弃（教学片段，可直接 go run）
package main

import (
	"fmt"
	"time"
)

// produce 模拟慢上游：延迟 delay 后向 out 投出一个值
func produce(name string, delay time.Duration, out chan<- string) {
	time.Sleep(delay)
	out <- name
}

func main() {
	fast := make(chan string, 1) // 缓冲 1：produce 投递后即可退出，不依赖主协程及时接
	slow := make(chan string, 1)
	go produce("fast", 30*time.Millisecond, fast)
	go produce("slow", 500*time.Millisecond, slow)

	// 循环两轮：第一轮 fast 先就绪被选中；第二轮只剩 slow（500ms 晚到），
	// 超过 100ms 上限，超时分支胜出，演示 select 的放弃语义
	for i := 0; i < 2; i++ {
		select {
		case v := <-fast:
			// 分支语义：多个 case 同时就绪时 Go 伪随机挑选一个，
			// 目的是避免固定顺序导致某个 channel 永远排不上（饥饿）
			fmt.Println("收到", v)
		case v := <-slow:
			fmt.Println("收到", v)
		case <-time.After(100 * time.Millisecond):
			// 超时分支：100ms 内没有任何 case 就绪则走这里。
			// time.After 返回一个一次性 channel，到点后自身成为可接收，从而参与竞速
			fmt.Println("超时，放弃本轮等待")
		}
	}
}