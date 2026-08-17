# 运行手册

## 常规检查

```bash
go test ./... -count=1
go vet ./...
go build ./...
```

项目仅使用标准库，默认不访问外部服务。

