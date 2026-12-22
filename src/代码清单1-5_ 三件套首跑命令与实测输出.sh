$ go mod download   # 0.3s，工具链初始化（GOMODCACHE 已预热，模块近零下载）
$ go build ./...    # 25.8s，冷 build cache 全量编译
$ go vet ./...      # 10.4s，静态检查全过
$ go test ./...     # 50.8s，DATABASE_URL 指向隔离验证库
# exit 0：16 包 = 10 ok + 6 无测试文件，0 FAIL
# 总耗时 87.3s（0.3 + 25.8 + 10.4 + 50.8）