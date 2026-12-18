<p align="center"><img src="resources/icon.png" width="96" alt="BaiduNetGo 图标"></p>
<h1 align="center">BaiduNetGo</h1>
<p align="center">一款适用于 macOS、Windows 和 Linux 的百度网盘桌面客户端，支持在线预览和断点续传。</p>
<p align="center"><strong><a href="https://github.com/pengstem/baidunetgo/releases/latest">下载最新版</a></strong> · <a href="#安装与更新">安装指南</a> · <a href="CHANGELOG.md">更新日志</a></p>

![浅色模式下的模拟网盘，左侧为导航和容量，右侧为文件列表、搜索和上传入口](docs/screenshots/list.png)

| 原生界面 | 网盘预览 | 断点续传 |
| --- | --- | --- |
| 列表和网格随时切换，支持深浅色和快捷键。 | 直接查看图片、文档和视频画面，按需读取内容。 | 分块下载、分片上传，断网后保留进度。 |

## 安装与更新

打开[最新版下载页](https://github.com/pengstem/baidunetgo/releases/latest)，在 **Assets** 中按系统选择文件。Intel 和 AMD 的 64 位电脑选 `amd64`，ARM 电脑选 `arm64`。

- **macOS**　下载通用版 `.dmg`，打开后将 BaiduNetGo 拖入「应用程序」。同时支持 Apple 芯片和 Intel。应用使用自签名证书，未经 Apple 公证。
- **Windows**　下载 `baidunetgo-setup-*.exe` 安装，或下载 `BaiduNetGo-*-windows-*.zip`，完整解压后运行。
- **Linux**　需要 GTK 4。Debian / Ubuntu 可下载 `.deb`，在下载目录运行 `sudo apt install ./文件名.deb`，将文件名替换为实际包名。其他发行版可解压 `*-linux-*.tar.gz` 后运行其中的程序。
- **Arch Linux**　通过 AUR 安装 [baidunetgo-bin](https://aur.archlinux.org/packages/baidunetgo-bin)，支持 x86_64 和 aarch64。运行 `yay -S baidunetgo-bin` 安装，之后用 `yay -Syu` 升级，也可以使用 `paru`。从手动安装迁移时，先确认 `/usr/bin/baidunetgo` 能启动，再停用旧版更新任务并移除旧启动器。

正式版启动后会自动检查更新，也可以打开「设置 → 关于 → 检查更新」。应用内安装更新需要安装目录可写。通过包管理器安装的版本请用包管理器升级。

## 开始使用

1. 用百度网盘 App 扫码登录，也可以沿用本机百度网盘 Linux 客户端或 BaiduPCS-Go 的登录。
2. 双击文件打开预览。查看 PDF 时可缩放页面，在文本中按 `Ctrl/⌘ F` 查找。窗口足够宽时，点击 Markdown 目录可跳转到章节，拖动长代码右侧的缩略图可快速滚动。将鼠标停在视频文件名上，点击「预览视频画面」后左右移动指针。可预览的格式取决于系统解码器。
3. 把本地文件拖入当前目录或目标文件夹即可上传。在「传输」里查看进度。在「设置 → 通用」可单独开启系统托盘或 macOS 菜单栏图标。默认关窗退出。开启「关闭窗口时隐藏」会自动显示图标，关窗后仍可继续传输。关闭图标会同时恢复关窗退出。

完整播放视频需要另装 **mpv**（默认）、**VLC**、Windows 上的 **PotPlayer** 或 macOS 上的 **IINA**。在「设置 → 预览」中选择播放器或指定路径。播放期间请保持 BaiduNetGo 运行，播放器通过本机地址读取内容。音轨和字幕由播放器处理，回看 MKV 时若 PGS 字幕消失，建议切回 mpv。

## 开发与贡献

界面由 [MyGo](https://github.com/egoist/mygo) 原生 UI 绘制，网盘访问使用 [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go)。安装 Go 1.27.3 或更新版本后，在仓库根目录运行以下命令。

```bash
BAIDUNETGO_FAKE=1 go run .  # 使用内置模拟网盘，无需账号
go tool mygo dev            # 热重载开发，默认连接真实网盘
go test ./...
```

欢迎[反馈问题](https://github.com/pengstem/baidunetgo/issues)或提交 Pull Request。请附上系统、版本和复现步骤，截图前遮住账号、私人文件和分享链接。界面改动可用模拟网盘演示。

[开发、测试与发版说明](docs/development.md) · [更新日志](CHANGELOG.md) · [致谢](NOTICE)

## 许可证

BaiduNetGo 自有代码采用 [Apache-2.0](LICENSE)；第三方组件按各自许可证分发，见 [NOTICE](NOTICE)。
