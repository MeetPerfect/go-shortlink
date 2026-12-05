# go-shortlink — 小而美的短链接服务

用 Go 标准库写的短链接服务，零第三方依赖。练手目标：HTTP、中间件、并发安全、接口设计、优雅退出。

## 快速开始

```bash
# 1. 运行
go run ./cmd/server
# 或
make run

# 2. 创建短链
curl -X POST http://localhost:8080/api/v1/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://github.com/MeetPerfect","code":"my-blog"}'

# 返回
# {"code":"my-blog","short_url":"http://localhost:8080/my-blog","url":"https://github.com/MeetPerfect","clicks":0}

# 3. 跳转（浏览器打开 http://localhost:8080/my-blog，会 302 到原链接）
curl -i http://localhost:8080/my-blog

# 4. 查统计（不计点击）
curl http://localhost:8080/api/v1/links/my-blog

# 5. 健康检查
curl http://localhost:8080/healthz
```

自定义短码不填就是随机 6 位 Base62 码。想让链接 1 小时后过期：

```bash
curl -X POST http://localhost:8080/api/v1/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com","expires_in":3600}'
```

## API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/api/v1/links` | 创建短链，201 返回短链信息 |
| `GET` | `/{code}` | 302 跳转，点击 +1；过期返回 410 |
| `GET` | `/api/v1/links/{code}` | 查统计，不计点击 |
| `GET` | `/healthz` | 健康检查 |

错误码：400 参数不对、404 短码不存在、409 自定义短码已被占用、410 已过期、429 创建太频繁（每 IP 每分钟 10 次）。

## 配置

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | 监听端口 |
| `BASE_URL` | `http://localhost:8080` | 返回的短链前缀，部署时改成你的域名 |
| `CODE_LENGTH` | `6` | 随机短码长度 |

复制 `.env.example` 参考，实际用 `export` 或 Docker 传入。

## 项目结构

```
cmd/server/main.go              入口：只做配置、组装依赖、优雅退出
internal/config/                环境变量配置
internal/shorturl/
  link.go                       领域模型 Link
  base62.go                     Base62 编码 + 随机短码（crypto/rand）
  store.go                      Store 接口 + 内存实现（RWMutex 并发安全）
  service.go                    业务逻辑：校验、生成码、过期、去重
internal/httpapi/
  router.go                     Go 1.22+ 标准库路由
  handler.go                    HTTP 处理：JSON、状态码、跳转
  middleware.go                 Recovery / Logging / 限流
```

设计上刻意分了三层：`Handler（HTTP）-> Service（业务）-> Store（存储）`。
Service 不认识 HTTP，Store 只暴露接口。以后换存储、换框架都不用动业务。

## 练手路线图

**第一阶段（已完成，v1）**
- [x] 创建 / 跳转 / 统计 / 健康检查
- [x] 自定义短码、过期时间、点击统计
- [x] 中间件、限流、优雅退出、单元测试

**第二阶段（建议下一个做）**
- [ ] Redis 做跳转缓存 + 点击计数，MySQL 做持久化
- [ ] 把 `Store` 接口拆成 `MySQLStore` / `RedisStore`，Service 不动
- [ ] 点击数据异步落库，不要让跳转等写库

**第三阶段**
- [ ] JWT 登录 + 用户只能管理自己的短链
- [ ] 每日点击统计、按天聚合的图表接口
- [ ] 自定义域名、批量创建、二维码

## 练法建议

公司里 AI 写得多，这个项目建议反着练：
1. 先自己手写核心逻辑（Service / Store / Base62），再让 AI Review
2. 每加一个功能，先写测试，再写实现
3. `go vet ./...` 和 `gofmt` 跑通再提交，别跳过

## 常用命令

```bash
make run    # 本地运行
make test   # 跑测试
make vet    # go vet
make build  # 编译出 ./bin/server
make docker # 构建 Docker 镜像
```
