# -*- coding: utf-8 -*-
# 用途: ch018 B 臂快照对拍——saas-baseline-b 全树 blob hash 对拍 tag + 12 件 entity 与 3 件迁移 SQL sha256/blob 对拍 tag git show
# 输入: 快照目录 lab/ch018/saas-baseline-b, 源仓 tag v0.2.6-20261215; 迁移件 verify-b/raw/migrations/, shared tag v0.3.9-20260924
# Output: 控制台报告(TREE_MATCH / ENTITY_MATCH / MIGRATION_MATCH)
# 是否确定性: 是(纯读)
# 复用提示: 派生自 ch017 verify_snapshot.py, 换 tag/仓/落点改常量; 快照必须 -c core.autocrlf=false archive(lessons/coder.md 第 9 条)
import hashlib, subprocess, os

GO_REPO = r"D:\qiand-life\1-projects\xr-code-suite\output\saas-identity-platform-go"
SH_REPO = r"D:\qiand-life\1-projects\xr-code-suite\output\saas-identity-platform-shared"
GO_TAG = "v0.2.6-20261215"
SH_TAG = "v0.3.9-20260924"
SNAP = r"D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch018\saas-baseline-b"
MIG = r"D:\qiand-life\1-projects\xr-knowledge-suite\output\xr-know-029\code\go-book\lab\ch018\verify-b\raw\migrations"

def run(args):
    return subprocess.run(args, capture_output=True).stdout.decode("utf-8", "replace")

def sha256_bytes(b):
    return hashlib.sha256(b).hexdigest()

# 1) 全树 blob 对拍
ls_tree = run(["git", "-C", GO_REPO, "ls-tree", "-r", GO_TAG])
entries = {}
for line in ls_tree.splitlines():
    meta, path = line.split("\t", 1)
    entries[path] = meta.split()[2]

total, match, missing, differ = 0, 0, [], []
for path, blob in sorted(entries.items()):
    total += 1
    fp = os.path.join(SNAP, path.replace("/", os.sep))
    if not os.path.isfile(fp):
        missing.append(path)
        continue
    if run(["git", "hash-object", fp]).strip() == blob:
        match += 1
    else:
        differ.append(path)

extra = []
for root, dirs, files in os.walk(SNAP):
    for name in files:
        rel = os.path.relpath(os.path.join(root, name), SNAP).replace(os.sep, "/")
        if rel not in entries:
            extra.append(rel)

print(f"saas-baseline-b tree entries={total} match={match} missing={len(missing)} differ={len(differ)} extra={len(extra)}")
print("TREE_MATCH =", "PASS" if (missing or differ or extra) == () or len(missing)+len(differ)+len(extra) == 0 else "FAIL")

# 2) 12 件 entity 对拍(tag blob vs 快照实件 hash-object)
ematch = 0
for path in sorted(p for p in entries if p.startswith("internal/gen/entity/")):
    tag_blob = entries[path]
    fp = os.path.join(SNAP, path.replace("/", os.sep))
    got = run(["git", "hash-object", fp]).strip()
    ok = got == tag_blob
    ematch += 1 if ok else 0
    print(f"ENTITY {path} blob={got[:16]} tag={tag_blob[:16]} {'MATCH' if ok else 'MISMATCH'}")
print(f"ENTITY_MATCH = {ematch}/12 {'PASS' if ematch == 12 else 'FAIL'}")

# 3) 3 件迁移 SQL 对拍(shared tag git show 字节 vs 落盘文件 sha256)
mmatch = 0
for name in ["0000_target_ddl.sql", "0001_colorful_sugar_man.sql", "0002_typical_reaper.sql"]:
    tag_bytes = subprocess.run(["git", "-C", SH_REPO, "show", f"{SH_TAG}:drizzle/{name}"], capture_output=True).stdout
    with open(os.path.join(MIG, name), "rb") as f:
        disk_bytes = f.read()
    a, b = sha256_bytes(tag_bytes), sha256_bytes(disk_bytes)
    ok = a == b
    mmatch += 1 if ok else 0
    print(f"MIG {name} tag_sha256={a} disk_sha256={b} {'MATCH' if ok else 'MISMATCH'}")
print(f"MIGRATION_MATCH = {mmatch}/3 {'PASS' if mmatch == 3 else 'FAIL'}")
