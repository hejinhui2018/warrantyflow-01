# WarrantyFlow 售后保修协同服务

WarrantyFlow 是一套用于零售与制造售后团队的离线可运行 Go 后端。它覆盖保修申请接入、政策校验、工单分流、备件预占、维修作业、SLA 计时、费用结算和违约报表。

核心链路：客户申请 → 保修政策 → 工单分流 → 备件与维修 → SLA → 账单与运营报表。

运行：

```bash
go test ./...
go run ./cmd/warrantyflow
```

