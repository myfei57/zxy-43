# Substation 智能变电站辅助设备监控平台

Substation 面向变电站辅助系统运行监控场景，覆盖环境传感器采样与窗口滚动、
联动规则版本与级联执行、SF6 超限强排与门禁告警、门禁授权与开锁、告警升级与
确认、巡检记录与重放过滤、采样配额和全链路审计，所有数据以 JSON 文件持久化
在本地数据目录，无外部数据库依赖。

## 构建

```sh
go build ./...
```

## 运行

```sh
go run ./cmd/substation -addr :8080 -data ./data -seed
```

首次运行加 `-seed` 会在空数据目录中写入演示站区、间隔、设备、传感器、联动
规则和门禁授权数据。服务启动后访问：

- 总览首页 http://localhost:8080/
- 环境控制台 http://localhost:8080/env
- 设备控制台 http://localhost:8080/devices
- 告警控制台 http://localhost:8080/alarms
- 巡检控制台 http://localhost:8080/patrols

## API

服务同时暴露 `/api/*` JSON 接口，包括站区间隔、辅助设备控制、传感器采样与会话、
环境窗口与阈值、联动规则、SF6 联锁、门禁授权、告警、巡检、配额和审计流水等
资源。

## 测试与静态检查

```sh
go test ./...
go vet ./...
```
