# Ashfall Corridor Control

面向火山灰航空风险的监测、预报与机场运行协调后端，使用 Go 1.26、PostgreSQL 16 和 pgx。系统覆盖空域协调员登录与可撤销会话、火山灰观测站登记、传感器证书审批、灰云通告、验证航班、飞行窗口、跑道清障、灰云数据分片封存、航空告警、审计链和后台重试。

核心流程由“观测站认证 -> 灰云通告审批 -> 航区限制 -> 验证航班 -> 机场恢复”和“遥感数据接收 -> 完整性校验 -> 预报封存 -> 告警发布 -> 审计追踪”组成。空域协调员、火山观测员与只读审计员拥有不同业务权限。

## 启动

```bash
docker compose up -d postgres
go test ./... -count=1
go run ./cmd/server
```

默认数据库连接为 `postgres://volcanic:volcanic@localhost:5432/ashfall_corridor_control?sslmode=disable`，可使用 `DATABASE_URL` 覆盖。`GET /healthz` 检查进程，`GET /readyz` 检查 PostgreSQL。开发账号为 `admin / admin123`，登录、当前身份、退出撤销、过期、角色授权和业务 API 均有自动化测试覆盖。
