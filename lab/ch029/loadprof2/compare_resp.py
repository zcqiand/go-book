# 用途: ch029 B2 臂行为等价比对——prefix vs fix 两组响应目录逐文件 diff（login 响体归一化 accessToken 后比对）
# 输入: argv[1]=prefix 目录 argv[2]=fix 目录
# Output: stdout 逐文件比对结论；EXIT 0=全等价 1=有差异
# 是否确定性: 是
# 复用提示: xr-know-029 ch029 B2 臂；配 resp_diff.sh 使用
import json
import os
import sys

prefix, fix = sys.argv[1], sys.argv[2]
VOLATILE = {"accessToken", "refreshToken"}
# login 响体易变字段：accessToken 每次签发 iat/exp 不同→token 不同；
# refreshToken 是服务端每次随机生成的 rt_<uuid>。两者只比形状不比值。


def load(path):
    with open(path, "r", encoding="utf-8") as f:
        return json.load(f)


def norm_login(path):
    d = load(path)
    for k in VOLATILE:
        d.pop(k, None)
    return json.dumps(d, sort_keys=True, ensure_ascii=False, indent=1)


SKIP = {"server.log"}
files = sorted(x for x in os.listdir(prefix) if x not in SKIP)
only_p = set(files) - (set(os.listdir(fix)) - SKIP)
only_f = (set(os.listdir(fix)) - SKIP) - set(files)
if only_p or only_f:
    print("FILE SET MISMATCH:", sorted(only_p), sorted(only_f))
    sys.exit(1)

diffs = []
for name in files:
    p, q = os.path.join(prefix, name), os.path.join(fix, name)
    if name.startswith("login_"):
        a, b = norm_login(p), norm_login(q)
        # 易变字段只比形状：accessToken=三段点分+长度带（验签路径由受保护端点 200 覆盖）；
        # refreshToken=rt_ 前缀+固定长度
        pa, pb = load(p), load(q)
        tok_shape = lambda t: (t.count("."), [len(s) for s in t.split(".")])
        rt_shape = lambda t: (t[:3], len(t))
        ok = (a == b
              and tok_shape(pa.get("accessToken", "")) == tok_shape(pb.get("accessToken", ""))
              and rt_shape(pa.get("refreshToken", "")) == rt_shape(pb.get("refreshToken", "")))
    else:
        a = open(p, "r", encoding="utf-8", newline="").read()
        b = open(q, "r", encoding="utf-8", newline="").read()
        ok = a == b
    print(("OK  " if ok else "DIFF") + " " + name)
    if not ok:
        diffs.append(name)

if diffs:
    print("DIFF FILES:", diffs)
    sys.exit(1)
print("ALL EQUIVALENT:", len(files), "files")
