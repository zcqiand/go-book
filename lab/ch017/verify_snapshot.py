# -*- coding: utf-8 -*-
# 用途: ch017 saas-baseline 快照对拍——go.mod sha256 对拍 tag git show + 全树 blob hash 对拍
# 输入: 快照目录 lab/ch017/saas-baseline, 源仓 tag v0.2.6-20261215
# Output: 控制台报告(GOMOD_MATCH / blob 对拍 fail 数)
# 是否确定性: 是(纯读)
# 复用提示: 换 tag/仓改 REPO/TAG/SNAP 三常量即可; 必须先 -c core.autocrlf=false archive(lessons#9)
import hashlib, subprocess, sys, os

REPO = r"D:\qiand-life\1-projects\xr-code-suite\output\saas-identity-platform-go"
TAG = "v0.2.6-20261215"
SNAP = r"D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch017\saas-baseline"

def run(args, cwd=None):
    return subprocess.run(args, cwd=cwd, capture_output=True, text=False).stdout.decode("utf-8", "replace")

# 1) go.mod sha256 对拍
tag_gomod = run(["git", "-C", REPO, "show", f"{TAG}:go.mod"])
tag_sha = hashlib.sha256(tag_gomod.encode("utf-8")).hexdigest() if isinstance(tag_gomod, str) else hashlib.sha256(tag_gomod).hexdigest()
with open(os.path.join(SNAP, "go.mod"), "rb") as f:
    snap_bytes = f.read()
snap_sha = hashlib.sha256(snap_bytes).hexdigest()
print(f"go.mod tag_sha256   = {tag_sha}")
print(f"go.mod snap_sha256  = {snap_sha}")
print("GOMOD_MATCH =", "PASS" if tag_sha == snap_sha else "FAIL")

# blob hash: git rev-parse tag:go.mod vs git hash-object 快照 go.mod
tag_blob = run(["git", "-C", REPO, "rev-parse", f"{TAG}:go.mod"]).strip()
snap_blob = run(["git", "hash-object", os.path.join(SNAP, "go.mod")]).strip()
print(f"go.mod blob tag={tag_blob} snap={snap_blob} -> {'PASS' if tag_blob == snap_blob else 'FAIL'}")

# 2) 全树 blob 对拍
ls_tree = run(["git", "-C", REPO, "ls-tree", "-r", TAG])
entries = {}  # path -> blob hash
for line in ls_tree.splitlines():
    # "<mode> <type> <hash>\t<path>"
    meta, path = line.split("\t", 1)
    parts = meta.split()
    entries[path] = parts[2]

total, match, missing, differ = 0, 0, [], []
for path, blob in sorted(entries.items()):
    total += 1
    fp = os.path.join(SNAP, path.replace("/", os.sep))
    if not os.path.isfile(fp):
        missing.append(path)
        continue
    got = run(["git", "hash-object", fp]).strip()
    if got == blob:
        match += 1
    else:
        differ.append(path)

# 快照里多余文件(不在 tag 树内)
extra = []
for root, dirs, files in os.walk(SNAP):
    for name in files:
        rel = os.path.relpath(os.path.join(root, name), SNAP).replace(os.sep, "/")
        if rel not in entries:
            extra.append(rel)

print(f"tree entries={total} match={match} missing={len(missing)} differ={len(differ)} extra={len(extra)}")
for p in missing[:20]:
    print("MISSING", p)
for p in differ[:20]:
    print("DIFFER", p)
for p in extra[:20]:
    print("EXTRA", p)
print("TREE_FAIL =", len(missing) + len(differ) + len(extra))
