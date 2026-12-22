# ① 变更写进 shared 仓 schema 真源（编辑 src/db/schema.ts，此步不产生命令）
# ② shared 仓：生成并应用迁移（db:migrate = tsx scripts/migrate-db.mjs，drizzle-kit ^0.28.1）
npm run db:migrate
# ③ go 仓：information_schema 反推重生成实体桩（DATABASE_URL 指向本族库）
DATABASE_URL=<本族库连接串> node scripts/scaffold-models.mjs
# ④ 生成区格式规范 + 漂移护栏（脚本内置 git diff 加 untracked 检查，不一致即 exit 2；
#    下两行是等价的手工核验形态）
gofmt -w internal/gen/entity
git status --porcelain -- internal/gen/entity