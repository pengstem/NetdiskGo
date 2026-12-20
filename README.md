<p align="center"><img src="resources/icon.png" width="96" alt="NetdiskGo 图标"></p>
<h1 align="center">NetdiskGo</h1>
<p align="center">一款适用于 macOS、Windows 和 Linux 的百度网盘和夸克网盘桌面客户端，支持在线预览和断点续传。</p>
<p align="center"><strong><a href="https://github.com/pengstem/NetdiskGo/releases/latest">下载最新版</a></strong> · <a href="#安装与更新">安装指南</a> · <a href="CHANGELOG.md">更新日志</a></p>

![浅色模式下的模拟网盘，左侧为导航和容量，右侧为文件列表、搜索和上传入口](docs/screenshots/list.png)

| 原生界面 | 网盘预览 | 断点续传 |
| --- | --- | --- |
| 列表和网格随时切换，支持深浅色和快捷键。 | 直接查看图片、文档和视频画面，按需读取内容。 | 分块下载、分片上传，断网后保留进度。 |

## 安装与更新

打开[最新版下载页](https://github.com/pengstem/NetdiskGo/releases/latest)，在 **Assets** 中按系统选择文件。Intel 和 AMD 的 64 位电脑选 `amd64`，ARM 电脑选 `arm64`。

- **macOS**　下载通用版 `.dmg`，打开后将 NetdiskGo 拖入「应用程序」。同时支持 Apple 芯片和 Intel。如果从旧版更新后仍显示为 `BaiduNetGo.app`，退出应用后在「应用程序」中将它改名为 `NetdiskGo.app` 即可。应用使用自签名证书，未经 Apple 公证。
- **Windows**　下载 `netdiskgo-setup-*.exe` 安装，或下载 `NetdiskGo-*-windows-*.zip`，完整解压后运行。
- **Linux**　需要 GTK 4。Debian / Ubuntu 可下载 `.deb`，在下载目录运行 `sudo apt install ./文件名.deb`，将文件名替换为实际包名。其他发行版可解压 `*-linux-*.tar.gz` 后运行其中的程序。
- **Arch Linux**　通过 AUR 安装 [netdiskgo-bin](https://aur.archlinux.org/packages/netdiskgo-bin)，支持 x86_64 和 aarch64。运行 `yay -S netdiskgo-bin`，已安装 `baidunetgo-bin` 的用户在提示冲突时确认移除旧包。新包保留 `baidunetgo` 命令，之后用 `yay -Syu` 升级，也可以使用 `paru`。从手动安装迁移时，先确认 `/usr/bin/netdiskgo` 能启动，再停用旧版更新任务并移除旧启动器。

正式版启动后会自动检查更新，也可以打开「设置 → 关于 → 检查更新」。应用内安装更新需要安装目录可写。通过包管理器安装的版本请用包管理器升级。

## 账号与网盘

在登录页选择百度网盘或夸克网盘，使用对应的手机 App 扫码。也可以粘贴对应站点的 Cookie。登录凭据仅加密保存在本机，请勿将 Cookie 或二维码发给他人。

点击左下角头像可添加账号，或直接选择最近使用的账号。「切换账号」列出所有已保存的账号，也可以在那里移除登录。切换时旧账号的传输会停止，切回后可继续任务。

两个网盘共用文件页。右上角可上传文件，也可以直接拖入文件或文件夹。选中文件后可下载、分享、移动、复制、重命名、查看详情或删除。删除的文件可以在回收站还原。在子文件夹发起搜索时可以切换到整个网盘。离线下载和自动测速目前仅适用于百度网盘。夸克接口行为参考了 [GoQuark](https://github.com/ButterFuture/GoQuark)。

在「分享」页可管理已创建的链接、复制提取码或取消分享。点「转存链接」可打开别人的分享，也可以在文件页按 ⌘V（Windows 和 Linux 用 Ctrl+V）粘贴分享文本。切回 NetdiskGo 时会自动识别对应网盘的链接和提取码。选择文件和目标文件夹后，点「全部保存」或「保存所选」才会转存。

夸克普通用户首次下载单个文件、预览或播放视频时，可选择是否启用「自动快传」，之后可在「设置 → 传输」更改。使用快传会将文件发送到夸克「发给自己」，登录同一账号的其他设备也会看到记录。同一次登录会复用回执，下载暂停后续传也无需重发。仅悬停、批量下载和下载文件夹不会自动发送。会员或会员状态未知时使用普通通道。

播放夸克视频时优先使用当前账号可用的 MP4 或 HLS 转码版本，画质、字幕和音轨可能与原文件不同。只有缺少可用转码时才尝试通过文件串流播放。夸克上传支持秒传和分片上传，同一次登录可复用已上传的分片，重新启动后会重新申请上传凭据。

## 开始使用

1. 选择对应网盘，用手机 App 扫码登录。百度账号也可以沿用本机百度网盘 Linux 客户端或 BaiduPCS-Go 的登录。
2. 双击文件打开预览。查看 PDF 时可缩放页面，在文本中按 `Ctrl/⌘ F` 查找。窗口足够宽时，点击 Markdown 目录可跳转到章节，拖动长代码右侧的缩略图可快速滚动。将鼠标停在视频文件名上，点击「预览视频画面」后左右移动指针。可预览的格式取决于系统解码器。
3. 在「传输」里查看上传、下载进度。在「设置 → 通用」可单独开启系统托盘或 macOS 菜单栏图标。默认关窗退出。开启「关闭窗口时隐藏」会自动显示图标，关窗后仍可继续传输。关闭图标会同时恢复关窗退出。

完整播放视频需要另装 **mpv**（默认）、**VLC**、Windows 上的 **PotPlayer** 或 macOS 上的 **IINA**。在「设置 → 预览」中选择播放器或指定路径。播放期间请保持 NetdiskGo 运行，播放器通过本机地址读取内容。音轨和字幕由播放器处理，回看 MKV 时若 PGS 字幕消失，建议切回 mpv。

## 开发与贡献

界面由 [MyGo](https://github.com/egoist/mygo) 原生 UI 绘制，网盘访问使用 [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go)。安装 Go 1.27.3 或更新版本后，在仓库根目录运行以下命令。

```bash
BAIDUNETGO_FAKE=1 go run .  # 使用内置模拟网盘，无需账号
go tool mygo dev            # 热重载开发，默认连接真实网盘
go test ./...
```

欢迎[反馈问题](https://github.com/pengstem/NetdiskGo/issues)或提交 Pull Request。请附上系统、版本和复现步骤，截图前遮住账号、私人文件和分享链接。界面改动可用模拟网盘演示。

[开发、测试与发版说明](docs/development.md) · [更新日志](CHANGELOG.md) · [致谢](NOTICE)

## 许可证

NetdiskGo 自有代码采用 [Apache-2.0](LICENSE)；第三方组件按各自许可证分发，见 [NOTICE](NOTICE)。
