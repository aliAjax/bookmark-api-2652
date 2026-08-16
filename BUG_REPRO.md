# Bug 复现说明

## Bug 是什么

service 层在调用 repository 前将请求 context 替换为 `context.Background()`，导致客户端取消或超时不再向下游传播。

## 如何触发

1. 创建一条书签数据。
2. 使用已取消的 context 调用书签列表、标签列表或搜索接口。

## 错误信息

接口仍然返回数据且错误为 `nil`，未返回 `context canceled` 或 `context deadline exceeded`。
