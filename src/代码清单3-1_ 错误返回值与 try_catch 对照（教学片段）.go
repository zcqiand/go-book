package main

import "fmt"

// Record 演示用最小记录结构，代表任意按 id 寻址的业务行。
type Record struct {
	ID    string
	Title string
}

// errNotFound 表示 id 没有对应记录。错误在这里是一个普通返回值：
// 运行时不会替调用方跳转控制流，失败与否完全由返回值决定。
var errNotFound = fmt.Errorf("record not found")

// findRecord 按 id 查找记录。命中返回记录与 nil，未命中返回 nil 与错误：
// 两个返回值合起来才是完整结果，调用方必须同时接住，少接一个编译不过。
func findRecord(id string) (*Record, error) {
	store := map[string]Record{
		"r-1": {ID: "r-1", Title: "基线记录"},
	}
	rec, ok := store[id]
	if !ok {
		// 返回 nil 而不是半成品数据：拿到 nil 的调用方无法继续读字段，
		// 错误成为唯一的失败通道，失败在类型层面就不可误用。
		return nil, errNotFound
	}
	return &rec, nil
}

func main() {
	rec, err := findRecord("r-1")
	if err != nil {
		// 失败分支紧贴调用点，是普通的 if 判断，不是运行时异常跳转。
		fmt.Println("未找到:", err)
		return
	}
	// 走到这里 err 已确认是 nil，rec 必然可用，成功分支内无须再判空。
	fmt.Println("命中:", rec.Title)
}

// 对照（Java 示意，非可编译代码）：同一场景在异常控制流下的形态。
//   try {
//       Record rec = repository.findById(id);   // 查不到时抛出 NotFoundException
//       System.out.println(rec.getTitle());
//   } catch (NotFoundException e) {
//       System.out.println("未找到: " + e.getMessage());
//   }
// 两种形态的实质差别：Java 的失败路径不写在方法签名里，
// 只看 findById 的声明无法知道它会以什么方式失败；Go 把失败写进返回值，
// 调用方读签名就能看到每一种失败可能。