# 数据同步 CDC

纯 Go 标准库（`net/http`）实现的后端服务，零第三方依赖，标准分层（cmd/internal/pkg），开箱即跑。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT/ADDR/MAX_PAGE_SIZE 环境变量覆盖
```

## 业务实体

SyncTask（同步任务）、Source（源数据源）、Target（目标数据源）、ChangeEvent（变更事件）、Checkpoint（断点续传位点）、Validation（数据校验规则）

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`。

| 模块 | 接口 | 说明 |
|------|------|------|
| sync-tasks | POST /api/sync-tasks | 创建SyncTask |
| sync-tasks | GET /api/sync-tasks | 列表查询（分页+筛选） |
| sync-tasks | GET /api/sync-tasks/{id} | 详情 |
| sync-tasks | PUT /api/sync-tasks/{id} | 更新 |
| sync-tasks | DELETE /api/sync-tasks/{id} | 删除 |
| sync-tasks | PATCH /api/sync-tasks/{id}/status | 状态流转 |
| sources | POST /api/sources | 创建Source |
| sources | GET /api/sources | 列表查询（分页+筛选） |
| sources | GET /api/sources/{id} | 详情 |
| sources | PUT /api/sources/{id} | 更新 |
| sources | DELETE /api/sources/{id} | 删除 |
| sources | PATCH /api/sources/{id}/status | 状态流转 |
| targets | POST /api/targets | 创建Target |
| targets | GET /api/targets | 列表查询（分页+筛选） |
| targets | GET /api/targets/{id} | 详情 |
| targets | PUT /api/targets/{id} | 更新 |
| targets | DELETE /api/targets/{id} | 删除 |
| targets | PATCH /api/targets/{id}/status | 状态流转 |
| change-events | POST /api/change-events | 创建ChangeEvent |
| change-events | GET /api/change-events | 列表查询（分页+筛选） |
| change-events | GET /api/change-events/{id} | 详情 |
| change-events | DELETE /api/change-events/{id} | 删除 |
| checkpoints | POST /api/checkpoints | 创建Checkpoint |
| checkpoints | GET /api/checkpoints | 列表查询（分页+筛选） |
| checkpoints | GET /api/checkpoints/{id} | 详情 |
| checkpoints | PUT /api/checkpoints/{id} | 更新 |
| checkpoints | DELETE /api/checkpoints/{id} | 删除 |
| checkpoints | PATCH /api/checkpoints/{id}/status | 状态流转 |
| validations | POST /api/validations | 创建Validation |
| validations | GET /api/validations | 列表查询（分页+筛选） |
| validations | GET /api/validations/{id} | 详情 |
| validations | PUT /api/validations/{id} | 更新 |
| validations | DELETE /api/validations/{id} | 删除 |
| validations | PATCH /api/validations/{id}/status | 状态流转 |
| stats | GET /api/stats/overview | 全局统计总览 |

## 说明

- 数据存储为内存实现，重启即清空。
- 金额/时间等数值字段统一采用整数（分 / 秒 / 毫秒 / Unix 时间戳），避免浮点精度问题。
