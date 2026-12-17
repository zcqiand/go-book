// 用途: ch027 四级质量门备料工程的工具链自检入口。
// 输入: 无参数; 打印本机钉版 lint 工具与 go 版本(与 version-lock.json 对拍)。
// Output: stdout 版本清单; 不做门控行为(门控运行见 run-gates.ps1 与 raw/)。
// 是否确定性: 是(同输入同输出, 仅读环境)。
// 复用提示: 后续章节备料可直接复制本工程并改 go.mod module 名。
package main

import (
	"fmt"
	"os/exec"
	"runtime"
)

func run(name string, args ...string) string {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Sprintf("%s: 调用失败(%v): %s", name, err, string(out))
	}
	return fmt.Sprintf("%s: %s", name, string(out))
}

func main() {
	fmt.Printf("go: %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Print(run("gofmt", "-l", "."))
	fmt.Print(run("staticcheck", "-version"))
	fmt.Print(run("golangci-lint", "--version"))
}
