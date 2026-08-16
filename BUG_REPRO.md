# Bug 复现说明

## Bug 是什么

查询、修改或删除不存在的书签时，服务层无法识别 repository 返回的 `*apperror.AppError`，错误被包装后按 500 返回。

## 如何触发

1. 启动服务并完成数据库迁移。
2. 请求 `GET /api/v1/bookmarks/999`。
3. 或请求 `PUT /api/v1/bookmarks/999`、`DELETE /api/v1/bookmarks/999`。

## 错误信息

响应状态码为 `500`，响应体为 `{"code":50000,"message":"get bookmark","data":null}`。
