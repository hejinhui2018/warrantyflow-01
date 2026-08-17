# 评测说明

本仓库使用 Go 1.23，标准验证命令为 `go test ./...`、`go vet ./...` 和 `go build ./...`。评测镜像保留完整 Go 工具链，支持 linux/amd64 与 linux/arm64。

目标测试覆盖 SLA 暂停区间、工单违约判定和违约报表。运行命令以 BUG_REPRO.md 为准。

