package main

import "fmt"

// 这是语言规范层的方法集规则，与具体业务类型无关的通用口径：
// 值接收者方法同时进入 T 与 *T 的方法集；指针接收者方法只进入 *T 的方法集。
type Counter struct {
	n int
}

// Add 用值接收者是安全的：只做读取运算，不需要回写原值，改动也不外泄副本。
func (c Counter) Add(step int) int {
	return c.n + step
}

// Adder 只含值接收者方法形态的接口，按方法集规则，值与指针两种类型都能满足它。
type Adder interface {
	Add(step int) int
}

type Setter struct {
	v string
}

// Set 必须用指针接收者，否则写入只发生在方法局部副本里，等于静默失效。
func (s *Setter) Set(v string) {
	s.v = v
}

// ValueSetter 只能由 *Setter 满足：指针接收者方法不在值类型的方法集里。
type ValueSetter interface {
	Set(v string)
}

var _ Adder = Counter{}       // 值接收者：值类型本身满足
var _ Adder = &Counter{}      // 值接收者：指针经自动解引用同样满足
var _ ValueSetter = &Setter{} // 指针接收者：只有指针满足
// var _ ValueSetter = Setter{} // 取消注释即编译报错，含义一句话：
// Setter does not implement ValueSetter (method Set has pointer receiver)

func main() {
	c := Counter{n: 1}
	var r Adder = c
	// 值接收者等价于只读操作，接口变量承接值类型不引入别名副作用
	fmt.Println(r.Add(4)) // 5，参与运算的是副本
	fmt.Println(c.n)      // 1，原值未被触碰

	s := Setter{v: "old"}
	var vs ValueSetter = &s
	vs.Set("new")
	// 指针接收者的写入落在原值，所以这里读到 new 而不是 old
	fmt.Println(s.v)
}