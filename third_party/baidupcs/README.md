# NetdiskGo 使用的 BaiduPCS-Go 子集

源码来自 [qjfoidnh/BaiduPCS-Go 的 1b9131817aaf](https://github.com/qjfoidnh/BaiduPCS-Go/tree/1b9131817aaf)，对应 Go 模块版本 `v0.0.0-20260909034501-1b9131817aaf`。保留上游模块路径和 [Apache 2.0 许可证](LICENSE)。根目录的 `go.mod` 使用本地 `replace`，让客户端和 baidu-tools 共用这份源码。

保留网盘请求、签名、错误处理、上传和校验所需的包。未复制命令行、独立下载器与上传器、测试和示例。与上游的主要差异如下。

- `baidupcs/extends.go` 仅从 `requester/downloader/utils.go` 引入 Content-Range 解析逻辑。
- `baidupcs/jsontable.go`、`baidupcs/prepare.go` 和 `pcsutil/jsonhelper/jsonhelper.go` 使用标准库 `encoding/json`。
- `baidupcs/cloud_dl.go`、`baidupcs/file_directory.go` 和 `baidupcs/jsontable.go` 移除终端表格格式化方法。
- `PrepareBDStoken` 用十进制发送 `app_id`。`CopyPCS` 复用会话并为副本保留独立缓存。`pcsutil/converter` 使用 Go 原生转换，避免字符串与可写切片共用内存。
- NetdiskGo 自己在 `internal/pcsport` 处理上传拒绝和会话失效。保留 `pcsutil/checksum` 供上传校验使用。

升级时先对照上游提交检查请求、登录、签名和上传逻辑的变化。同步子集并重放上述修改，更新根模块版本和本文件的来源，然后分别在两个模块运行 `go mod tidy`。只更新根模块版本不会刷新这份源码。

仓库根目录的 `go test ./...` 和 `go vet ./...` 不覆盖这个子模块。在本目录运行这两条命令，检查本地改动。
