基于 Go 实现的 PaperMill 造纸压榨干燥与卷取控制平台项目，一款后端服务，完成造纸机压榨脱水、干燥、施胶、压光与卷取的过程控制与状态监控。

# PaperMill 造纸压榨干燥与卷取控制平台

## 构建

```bash
go build -mod=vendor ./...
go vet -mod=vendor ./...
go test -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/papermill
```

默认监听 127.0.0.1:8890，数据目录为 data，前端页面位于 web 目录。可通过环境变量 PAPERMILL_LISTEN、PAPERMILL_DATA、PAPERMILL_WEB 覆盖。

## 控制台 API

- POST /api/press/dewater 压榨脱水
- POST /api/dry/speed 干燥提速
- POST /api/dry/configure 干燥部配置
- POST /api/steam/drain 冷凝水排放
- POST /api/steam/valve 蒸汽阀控制
- POST /api/steam/recalibrate 蒸汽压力标定
- POST /api/steam/close 停机关汽
- POST /api/glue/lift 施胶辊抬辊
- POST /api/glue/stop 施胶停机
- POST /api/glue/conc 施胶浓度采样
- POST /api/cal/nip 压区控制
- POST /api/cal/target 压光目标调整
- POST /api/reel/stabilize 卷取稳速
- POST /api/reel/engage 投新卷轴
- POST /api/reel/change 换卷
- POST /api/reel/retry 换卷重试
- POST /api/reel/break 断纸上报
- POST /api/reel/stop 停纸
- POST /api/broke/reset 损纸处理完成
- POST /api/temp/alarm 温度告警控制
- POST /api/temp/target 温度目标
- POST /api/water/reading 水份读数
- GET /api/state 系统状态
- GET /api/audit 审计记录
- GET /api/water 水份数据
- GET /api/pressure 蒸汽压力

## 前端页面

- / 总览页：实时状态灯与告警列表
- /dry.html 干燥操作页
- /glue.html 施胶操作页
- /cal.html 压光操作页
- /alarms.html 告警与损纸处理页
