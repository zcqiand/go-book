# 用途: ch029 压测驱动辅助——从 login 响体 JSON 提取 access_token（stdout 输出 token 或空）
# 输入: argv[1]=login 响体 json 路径
# Output: stdout 单行 token;无文件产物
# 是否确定性: 是
# 复用提示: xr-know-029 ch029 备料 B 臂（承 ch028 loadprof 同名件）
import json
import sys

with open(sys.argv[1], "r", encoding="utf-8") as f:
    data = json.load(f)
# 响应经 render.Camelize 键名为 accessToken；兼容 snake 兜底
print(data.get("accessToken") or data.get("access_token", ""))
