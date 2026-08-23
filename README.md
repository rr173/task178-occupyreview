# occupyreview — 野外样地占据模型假设审查台

## 项目说明

生态调查负责人需要审查样地多次访视的检测记录，判断一个占据/检测模型
（occupancy-detection model, MacKenzie et al. 2002）是否可用、哪些访视应排除，
以及预测地图上的不确定性来自「占据不足」还是「检测不足」。

本服务：

- 管理**样地**（调查单元）与**重复访视**（检测/未检测 + 努力量 + 协变量）；
- 审查**模型假设**（恒定检测、独立访视、季节窗口、观察者覆盖、协变量无缺失）；
- 拟合**占据/检测模型**（MLE：psi 占据概率、p 检测概率，含 bootstrap 标准误）；
- 生成**样地诊断**：后验占据概率与不确定性来源分解；
- 支持**排除裁决**与**运行发布**：发布快照不可变，旧概率与决定可追溯；
- 新增访视形成**新运行**，与旧发布完全隔离。

## 标准命令

```bash
# 构建 / 静态检查 / 测试
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...

# 端到端自检（不启动长驻服务；验证持久化与重启恢复）
go run ./cmd/occupyreview --smoke-test

# 启动服务（可 --demo 载入演示数据）
go run ./cmd/occupyreview --addr :8080 --db occupyreview.db --demo
```

## API 一览

| 能力 | 入口 |
| --- | --- |
| 健康检查 | `GET /api/health` |
| 样地 CRUD / 封存 / 重开 | `POST/GET/PATCH /api/sites...` |
| 访视矩阵 / 汇总 | `GET /api/sites/{id}/visits`、`/summary` |
| 访视导入（幂等） | `POST /api/visits/import` |
| 访视完成 / 标记不可用 | `POST /api/visits/{id}/complete`、`/unavailable` |
| 假设 CRUD / 检查 / 批准 / 弃用 | `POST/GET /api/assumptions...` |
| 运行创建 / 拟合 / 诊断 / 拒绝 / 发布 | `POST /api/runs...` |
| 运行比较 | `GET /api/runs/{id}/compare/{other}` |
| 排除裁决 | `POST /api/exclusions`、`DELETE`、`apply` |
| 概览统计 | `GET /api/stats` |

## Docker 双架构

```bash
bash build_benzhi_docker.sh <镜像名> linux/amd64
bash build_benzhi_docker.sh <镜像名> linux/arm64
docker run --rm <镜像名>:latest --smoke-test   # 退出码 0 即通过
```

## --smoke-test 契约

`--smoke-test` 不启动长驻服务，而是执行完整端到端场景：

1. 创建三个样地（河东湿地 / 河西草地 / 山坡灌丛）；
2. 导入多轮访视（9 条），其中一轮努力量缺失；
3. 缺失努力量的访视标记为不可用；
4. 创建假设并运行全套检查（通过 -> fittable -> 批准）；
5. 创建运行、拟合占据/检测模型（reviewable）；
6. 排除异常（匿名观察者）记录并重新拟合；
7. 发布运行（快照不可变；已发布运行拒绝修改）；
8. 新增访视形成新运行，旧快照仍可追溯；
9. 关闭数据库并重新打开，断言数据完整恢复。

任一环节失败即非零退出。
