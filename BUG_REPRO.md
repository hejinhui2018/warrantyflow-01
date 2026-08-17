# 问题复现

售后工单可能因为等待客户资料和等待备件形成多个暂停窗口。当不同业务原因的暂停时间发生重叠时，运营侧发现部分已超过服务承诺的工单仍显示为未逾期，违约报表也没有对应记录。

复现：

```bash
go test ./sla ./reports -run 'TestCalculateActiveDurationMergesOverlappingPauses|TestSLAServiceMarksClaimBreachedAfterOverlappingPauses|TestBreachReportIncludesOverdueReopenedClaim' -count=1 -v
```

修复后需保证目标测试连续 20 次通过，并运行全量 test、vet、build。测试文件不得修改。

