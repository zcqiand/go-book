# 工程位置：随书仓 lab/ch009/contract-regen
# 契约输入：frozen-contract-c60e586.yaml（shared 仓 c60e586 提交的原字节快照，163707 字节）
# 工具版本：go tool oapi-codegen --version 自报 v2.8.1（go.mod tool 指令钉版）

# 1 生成（与仓内生成脚本第 2 步逐字同口径，仅契约输入路径换成冻结快照）
go tool oapi-codegen -config oapi-codegen.cfg.yaml frozen-contract-c60e586.yaml

# 2 填充：手写区 handler 按生成的 ServerInterface 签名实现（形态见清单 9-5）
#   baseline 手写区壳文件自述实现 120 个方法，验证工程手写层机械提取同为 120 个，两边互证

# 3 运行验证：产物与 baseline 生成区逐字节比对（sha256），三轮对照
#   契约源 shared master（6b5b6a4，2026-12-14）  产物 300090 字节   +1949/-650 行   有 diff
#   契约源 shared a7fc88f（2026-12-01）         产物 294066 字节   +1014/-243 行   有 diff
#   契约源 shared c60e586（2026-10-11）         产物 263872 字节   零 diff
#   第三轮产物 sha256 = 7e3b17c008dff87e...（与 baseline 生成区逐字节一致）