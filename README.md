# 个人书签管理 API

一个使用 Go 实现的个人书签后端服务，数据存储在 SQLite 中，支持书签新增、修改、删除、按标签筛选和关键词搜索。SQLite 驱动使用 `modernc.org/sqlite`，为纯 Go 实现，不依赖 cgo。

## 目录结构

```text
.
├── cmd/server/main.go
├── internal
│   ├── config
│   ├── database
│   ├── handler
│   │   ├── bookmark
│   │   ├── search
│   │   └── tag
│   ├── model
│   ├── repository
│   │   ├── bookmark
│   │   ├── search
│   │   └── tag
│   ├── router
│   └── service
│       ├── bookmark
│       ├── search
│       └── tag
├── pkg
│   ├── apperror
│   ├── httputil
│   └── response
├── Dockerfile
└── README.md
```

## 启动方式

项目使用 Docker 构建和运行，默认服务端口为 `8080`。

```bash
docker build -t bookmark-api .
docker run -d --name bookmark-api \
  -p 18083:8080 \
  -e PORT=8080 \
  -e DB_PATH=/app/data/bookmark.db \
  -v bookmark_data:/app/data \
  bookmark-api
```

服务启动后可以访问：

```bash
curl http://127.0.0.1:18083/healthz
```

停止并删除容器：

```bash
docker rm -f bookmark-api
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PORT` | `8080` | HTTP 服务监听端口 |
| `DB_PATH` | `./data/bookmark.db` | SQLite 数据库文件路径，容器内默认使用 `/app/data/bookmark.db` |

## API 路径

### 标签

```bash
# 创建标签
curl -X POST http://127.0.0.1:18083/api/v1/tags \
  -H 'Content-Type: application/json' \
  -d '{"name":"backend"}'

# 获取标签列表
curl http://127.0.0.1:18083/api/v1/tags
```

### 书签

```bash
# 新增书签
curl -X POST http://127.0.0.1:18083/api/v1/bookmarks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Go Official Site","url":"https://go.dev/","notes":"Go documentation","tags":["go","dev"]}'

# 获取全部书签
curl http://127.0.0.1:18083/api/v1/bookmarks

# 按标签筛选
curl 'http://127.0.0.1:18083/api/v1/bookmarks?tag=go'

# 获取单个书签
curl http://127.0.0.1:18083/api/v1/bookmarks/1

# 修改书签
curl -X PUT http://127.0.0.1:18083/api/v1/bookmarks/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Go Reference","url":"https://go.dev/doc/","notes":"Updated notes","tags":["golang","reference"]}'

# 删除书签
curl -X DELETE http://127.0.0.1:18083/api/v1/bookmarks/1
```

### 搜索

```bash
# 按标题、URL、备注或标签关键词搜索
curl 'http://127.0.0.1:18083/api/v1/search?q=documentation'
```

## 响应格式

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

失败响应：

```json
{
  "code": 40000,
  "message": "url is not valid",
  "data": null
}
```

## 校验规则

- 标题必填，长度不超过 200 个字符。
- URL 必填，且必须使用 `http` 或 `https` 协议并包含主机名。
- 备注长度不超过 5000 个字符。
- 标签名非空且长度不超过 50 个字符，每个书签最多 20 个标签。
- 搜索关键词必填且长度不超过 100 个字符。
