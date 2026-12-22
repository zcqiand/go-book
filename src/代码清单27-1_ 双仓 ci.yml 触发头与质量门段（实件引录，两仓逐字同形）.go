on:
  push:
    branches: [master]
    tags: ["v*"]
  pull_request:
    branches: [master]

jobs:
  test:
    steps:
      - name: L1/L2/L4 — gofmt + vet + build + test
        env:
          SERVER_PORT: "5111"        # lab 侧为 5211
          DATABASE_URL: <service 容器内测试库连接串, saas_test/lab_test>
        run: |
          gofmt -l cmd internal | tee /tmp/fmt.out
          [ ! -s /tmp/fmt.out ] || { echo "ERROR: gofmt 未格式化文件:" >&2; exit 1; }
          go vet ./...
          go build ./...
          go test ./...