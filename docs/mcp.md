# 让 AI 智能体管理网盘

在 NetdiskGo 登录百度或夸克网盘，打开「设置 → AI 智能体」，开启「MCP 服务」。首次使用和每次重新开启都要确认警告。取消或关闭警告框不会启动服务。

**授权范围包括当前网盘的全部文件。** 同一系统用户下的程序可以调用 MCP，读取、分享、覆盖和永久删除文件，也可以把本机普通文件上传到网盘。NetdiskGo 不会逐项确认，AI 客户端仍可能要求你确认。智能体可能将内容发送给远端模型。客户端名称由客户端自报，仅用于显示。

## 连接

- **Codex、Claude Code、Cursor、VS Code、Claude Desktop**　点击对应客户端旁的「安装」，然后重启客户端或重新连接 MCP。Codex 需要本机已安装 Codex CLI。其他四个客户端写入用户配置。移除时只删除对应的 netdiskgo 条目。若应用路径发生变化，移除后重新安装。
- **其他 stdio 客户端**　点击「复制配置」，将其中的 netdiskgo 项合并到客户端的 MCP 设置。也可以选择可执行文件，参数填 `mcp`。使用 AppImage 时，请将它放在固定位置。已授权且主程序未运行时，查看工具列表不会拉起窗口，首次调用工具会尝试启动主程序。
- **Streamable HTTP**　点击「复制 HTTP 配置」。使用配置中的 `url` 和 `Authorization` 请求头，仅限可设置该请求头的本机客户端。服务监听 127.0.0.1 的随机端口，拒绝带 Origin 的浏览器请求。配置含有完整访问权限的临时令牌，请勿发送给模型或提交到仓库。重启服务和切换账号都会更换端口或令牌。

在「最近活动」展开查看最近五次调用的客户端、操作、时间和失败标记。这里不记录工具参数或文件内容。关闭服务立即断开连接。已经加入传输队列的任务可以在「传输」中单独取消，已提交给网盘的操作不会自动撤销。

收起到托盘后服务继续运行，重启应用保留开关。切换账号会取消旧会话的请求，重新连接后可操作新账号。退出登录会关闭授权。只从客户端移除配置不会关闭 NetdiskGo 的 MCP 服务。

## 可以直接对智能体说

- 在网盘的「文档」里找所有名字带“预算”的表格，读一下最新那份，按类别汇总费用。
- 把网盘「项目」目录下的 Markdown 文件整理成目录索引，保存为新的 INDEX.md。
- 把本机指定的照片目录上传到网盘「旅行」文件夹。等传输全部成功后，生成七天有效的分享链接。

## 工具

网盘路径以 `/` 开头，ID 使用字符串。列表默认每页 50 项，最多 200 项。将返回的 `next_offset` 作为下一次的 `offset`。搜索结果的 `truncated` 表示达到网盘搜索上限，可以缩小目录或换关键词。

| 功能 | 工具 |
| --- | --- |
| 账号、容量和会员 | `get_account` |
| 目录、递归搜索、元信息 | `list_files`、`search_files`、`get_file_info` |
| 内容 | `read_text`、`write_text`、`read_document`、`read_image` |
| 文件管理 | `create_folder`、`rename_file`、`move_files`、`copy_files`、`delete_files` |
| 传输 | `upload`、`download`、`list_transfers`、`manage_transfer` |
| 分享与转存 | `create_share`、`list_shares`、`cancel_share`、`open_share`、`save_share` |
| 回收站 | `list_recycle`、`restore_files`、`purge_files`、`empty_recycle` |
| 离线下载 | `add_offline`、`list_offline`、`manage_offline` |
| 夸克离线文件预览 | `inspect_offline` |

- UTF-8 文本每次最多读取 64 KiB，按字节偏移续读。写入默认新建，覆盖指定 `mode=overwrite`，追加指定 `mode=append`。单次写入最多 4 MiB，追加会读回原文再上传，原文件上限 16 MiB。夸克替换文件时先上传临时文件，再把旧版移至回收站，最后将新版改为原名。若中途断开，请检查原目录和回收站。
- PDF 最大 128 MiB，Office 文档最大 32 MiB。文本模式按 PDF 页、PPTX 幻灯片、XLSX 工作表或 DOCX 正文读取，每次最多 64 KiB。表格返回单元格内容，复杂排版请用 `image=true` 查看实际页面。扫描件和旧版 DOC、XLS、PPT 返回页面图像。识别图中文字需要支持图片的模型。
- 图片支持 PNG、JPEG、GIF、WebP，最大 32 MiB、约 3355 万像素。输出最长边不超过 1800 像素。
- 上传指定本机绝对路径和网盘目标目录，上传范围不能包含 NetdiskGo 账号数据目录。下载到设置中的下载位置，遇到同名文件自动改名。文件夹按文件加入队列，空目录不单独传输。返回任务 ID 表示已排队，完成状态请查 `list_transfers`。
- 分享链接必须与当前网盘匹配。转存时可以指定分享内的目录和该层的文件 ID。省略 ID 会保存该层所有项目。
- 离线下载由网盘执行。向 `add_offline` 传入磁力链接或 HTTP、HTTPS、FTP 直链 `url` 和网盘目录 `dir`。夸克会返回任务 `id`。用 `list_offline` 查询进度 `percent`（0 到 100）和状态，`dir` 为空表示暂未取得保存位置。
- 夸克支持先用 `inspect_offline` 解析 `url`，不创建任务。将返回的完整文件名放进 `add_offline` 的 `names` 数组即可下载所选文件。省略 `names` 会下载全部文件。同名文件合并为一项，`count` 表示文件数，`size` 为合计字节数。
- 向 `manage_offline` 传入任务 `id` 和 `action`。百度用 `cancel` 停止、`delete` 删除记录。**夸克的两个操作都会停止任务并移除记录**，已保存到网盘的文件会保留。
- 删除先进入回收站。永久删除和清空回收站无法恢复。写操作若遇到连接中断，请先核实结果再重试。
