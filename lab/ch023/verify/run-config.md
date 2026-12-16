# ch023 verify — driftcheck 复跑配置（run-config）

工程：`D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch023\verify\`
形态：单文件 Go 程序（main.go）+ 单元测试（main_test.go）；Go 1.26.0（go.mod 指令），
本机工具链 1.27.3 实测编译运行；**零三方依赖**（go.mod 无 require，无 go.sum）。

## 0. 环境自检

```sh
cd "D:/qiand-life/1-projects/xr-knowledge-suite/output/xr-know-029/code/go-book/lab/ch023/verify"
go version   # 期望 go1.27.3（工具链），go.mod 指令 go 1.26.0
go build ./... && go vet ./... && go test ./...   # 全绿为前置
go build -o driftcheck.exe .
```

## 1. 干净对照（未污染 baseline，期望 exit=0，RESULT: CLEAN）

```sh
d=raw/scenarios/s0-clean-lab
./driftcheck.exe -example "$d/env.example" -env "$d/env" -nginx "$d/nginx.conf" -deploy "$d/deploy.sh"; echo "exit=$?"

d=raw/scenarios/s0-clean-saas
./driftcheck.exe -example "$d/env.example" -env "$d/env" -nginx "$d/nginx.conf" -deploy "$d/deploy.sh"; echo "exit=$?"
```

夹具来源（生成命令，baseline 只读，改动只落 raw/scenarios 副本）：

```sh
B=../../lab-baseline; S=../../saas-baseline
cp $B/.env.example raw/scenarios/s0-clean-lab/env.example
cp $B/.env.example raw/scenarios/s0-clean-lab/env
cp $B/deploy/nginx-vps.conf.example raw/scenarios/s0-clean-lab/nginx.conf
cp $B/deploy/lab-management-system-go.sh raw/scenarios/s0-clean-lab/deploy.sh
# saas 同构：$S/.env.example + deploy/nginx-vps.conf.example + deploy/saas-identity-platform-go.sh
```

## 2. 漂移场景（期望全部 exit=2 拦截）

```sh
# 场景1 端口漂移：nginx proxy_pass 5212 ≠ SERVER_PORT 5211
d=raw/scenarios/s1-port-drift
./driftcheck.exe -example "$d/env.example" -env "$d/env" -nginx "$d/nginx.conf" -deploy "$d/deploy.sh"; echo "exit=$?"

# 场景2 secrets 泄漏：JWT_SIGNING_KEY=Zm9vYmFy…(56字符base64形) + LAB_SAAS_CLIENT_SECRET=A1b2…O5p6(32字符混合)
d=raw/scenarios/s2-secret-leak
./driftcheck.exe -example "$d/env.example" -env "$d/env" -nginx "$d/nginx.conf" -deploy "$d/deploy.sh"; echo "exit=$?"

# 场景3 环境文件缺项：env 删除 JWT_ISSUER 行
d=raw/scenarios/s3-missing-key
./driftcheck.exe -example "$d/env.example" -env "$d/env" -nginx "$d/nginx.conf" -deploy "$d/deploy.sh"; echo "exit=$?"
```

夹具变异（从 s0-clean-lab 副本一步生成）：

```sh
cp -r raw/scenarios/s0-clean-lab/. raw/scenarios/s1-port-drift/
sed -i 's|127.0.0.1:5211|127.0.0.1:5212|' raw/scenarios/s1-port-drift/nginx.conf

cp -r raw/scenarios/s0-clean-lab/. raw/scenarios/s2-secret-leak/
sed -i 's|JWT_SIGNING_KEY=dev-key-32-bytes-minimum-length!|JWT_SIGNING_KEY=Zm9vYmFyYmF6cXV1eGZvb2JhcmJhenF1eXhmb29iYXJiYXpxdXl4Zm9v|; s|LAB_SAAS_CLIENT_SECRET=lab-management-secret|LAB_SAAS_CLIENT_SECRET=A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6|' raw/scenarios/s2-secret-leak/env

cp -r raw/scenarios/s0-clean-lab/. raw/scenarios/s3-missing-key/
sed -i '/^JWT_ISSUER=/d' raw/scenarios/s3-missing-key/env
```

## 3. 原值留痕

每场景逐次原始读数（命令+完整输出+exit 码）已落 `raw/runs/sN.txt`，2026-12-17 实测批次；
重跑后若需刷新，按上节命令重定向覆盖。

## 4. 判定口径要点（改动前先读 main.go 注释）

- 占位值白名单、secret key 名形态、强密钥串判定（32+ 且须字母数字兼具）均在
  main.go 顶部常量/函数注释里钉版；`go test` 内置全部回归用例（含误报判例回归）。
- 场景2 的两个密钥值均为**杜撰假值**（example-secret 类），非真实凭据。
