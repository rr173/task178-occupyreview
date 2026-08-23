# BENZHI_README — occupyreview 评测说明

## 一句话

野外样地占据模型假设审查台：用重复访视的「检测/未检测」数据估计物种占据概率
与检测概率，审查模型假设，支持排除裁决与不可变发布快照。

## 标准命令（全部必须真实成功）

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/occupyreview --smoke-test
```

## API 入口（前缀 /api）

- 样地：`POST/GET/PATCH /api/sites`、`/api/sites/{id}`、`/seal`、`/reopen`、
  `/api/sites/{id}/visits`、`/api/sites/{id}/summary`
- 访视：`POST /api/visits`、`POST /api/visits/import`（幂等指纹）、
  `GET /api/visits`、`/api/visits/{id}/complete`、`/api/visits/{id}/unavailable`
- 假设：`POST/GET /api/assumptions`、`/api/assumptions/{id}/check`、
  `/checks`、`/approve`、`/deprecate`
- 运行：`POST /api/runs`、`GET /api/runs`、`/api/runs/{id}/fit`、
  `/api/runs/{id}/diagnostics`、`/api/runs/{id}/reject`、`/api/runs/{id}/publish`、
  `GET /api/runs/published`、`/api/runs/{id}/compare/{other}`
- 排除：`POST /api/exclusions`、`GET /api/exclusions`、
  `DELETE /api/exclusions/{id}`、`POST /api/exclusions/apply/{runID}`
- 统计：`GET /api/stats`、`GET /api/health`

## 业务状态机

- 样地：pending -> surveyable / insufficient -> sealed
- 访视：planned -> completed / undetected / detected / unavailable
- 假设：draft -> fittable / violated -> approved -> deprecated
- 运行：queued -> fitting -> reviewable -> published / rejected

## Docker 双架构验证

```bash
bash build_benzhi_docker.sh my-project linux/amd64
bash build_benzhi_docker.sh my-project linux/arm64
docker run --rm my-project:latest --smoke-test
```

容器内 `--smoke-test` 退出码 0 即通过（Dockerfile 已设 ENTRYPOINT + CMD，
只传 flag，不传位置参数）。

## --smoke-test 契约

见 README.md 同节：三样地多轮访视 -> 一轮努力量缺失标不可用 -> 假设检查 ->
拟合 -> 排除异常记录 -> 发布不可变快照 -> 新增访视形成新运行 ->
关闭重开数据库验证恢复。全部通过以 0 退出码结束。
