<p align="center"><img src="resources/icon.png" width="96" alt="NetdiskGo 图标"></p>
<h1 align="center">NetdiskGo</h1>
<p align="center">开源的百度网盘、夸克网盘与 WebDAV（只读）桌面客户端，支持 macOS、Windows 和 Linux。</p>
<p align="center">
  <a href="https://github.com/pengstem/NetdiskGo/releases/latest"><img alt="最新版本" src="https://img.shields.io/github/v/release/pengstem/NetdiskGo"></a>
  <a href="https://github.com/pengstem/NetdiskGo/releases"><img alt="发布文件下载量" src="https://img.shields.io/github/downloads/pengstem/NetdiskGo/total"></a>
  <a href="https://github.com/pengstem/NetdiskGo/stargazers"><img alt="GitHub Stars" src="https://img.shields.io/github/stars/pengstem/NetdiskGo"></a>
  <a href="LICENSE"><img alt="Apache-2.0 许可证" src="https://img.shields.io/github/license/pengstem/NetdiskGo"></a>
</p>
<p align="center"><a href="https://pengstem.github.io/NetdiskGo/">官网</a> · <strong><a href="#安装与更新">下载最新版</a></strong> · <a href="#安装与更新">安装指南</a> · <a href="#常见问题">常见问题</a> · <a href="CHANGELOG.md">更新日志</a> · <a href="README.en.md">English</a></p>

![NetdiskGo 浅色模式下的模拟网盘，左侧为导航和容量，右侧为文件列表、搜索和上传入口](docs/screenshots/list.png)

## 目录

- [安装与更新](#安装与更新) · [macOS](#macos) · [Windows](#windows) · [Debian / Ubuntu](#debian--ubuntu) · [Arch Linux](#arch-linux) · [其他 Linux](#其他-linux-发行版)
- [登录与切换账号](#登录与切换账号) · [WebDAV 只读连接](#webdav-只读连接)
- [文件与传输](#文件与传输)
- [跨网盘互传](#跨网盘互传)
- [分享与转存](#分享与转存)
- [预览文件与播放视频](#预览文件与播放视频)
- [夸克自动快传](#夸克自动快传)
- [AI 智能体与 MCP](#ai-智能体与-mcp)
- [常见问题](#常见问题)
- [开发与贡献](#开发与贡献)
- [许可证](#许可证)

## 安装与更新

<!-- downloads -->

| 系统 | 芯片 | 直接下载 |
| --- | --- | --- |
| macOS | Apple 芯片（M 系列） | [DMG](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-arm64.dmg) |
| macOS | Intel | [DMG](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-amd64.dmg) |
| Windows | Intel / AMD (x64) | [安装版](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-setup-0.25.0-amd64.exe) · [便携版 ZIP](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/NetdiskGo-0.25.0-windows-amd64.zip) |
| Windows | ARM64（如骁龙） | [安装版](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-setup-0.25.0-arm64.exe) · [便携版 ZIP](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/NetdiskGo-0.25.0-windows-arm64.zip) |
| Debian / Ubuntu | Intel / AMD (x64) | [DEB](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo_0.25.0_amd64.deb) |
| Debian / Ubuntu | ARM64（如骁龙） | [DEB](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo_0.25.0_arm64.deb) |
| Linux | Intel / AMD (x64) | [AppImage](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-x86_64.AppImage) · [tar.gz](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-amd64.tar.gz) |
| Linux | ARM64（如骁龙） | [AppImage](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-arm64.AppImage) · [tar.gz](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-arm64.tar.gz) |

不确定芯片型号？Mac 打开苹果菜单 →「关于本机」。Windows 打开「设置 → 系统 → 系统信息」查看「系统类型」。Linux 运行 `uname -m`，`x86_64` 选 Intel / AMD，`aarch64` 选 ARM64。

<!-- /downloads -->

分平台安装指南 · [macOS](https://pengstem.github.io/NetdiskGo/macos/) · [Windows](https://pengstem.github.io/NetdiskGo/windows/) · [Linux](https://pengstem.github.io/NetdiskGo/linux/)

### macOS

用 Homebrew 安装，或将 `.dmg` 中的 NetdiskGo 拖入「应用程序」。应用使用自签名证书，未经 Apple 公证。

```sh
brew install --cask pengstem/tap/netdiskgo
```

### Windows

双击下载的 `.exe` 安装，或在下载目录用 PowerShell 运行下面的命令。便携版请完整解压 `.zip` 后运行。

```powershell
Start-Process (Get-Item .\netdiskgo-setup-*.exe).FullName
```

### Debian / Ubuntu

下载 `.deb` 后，在下载目录运行。

```sh
sudo apt install ./netdiskgo_*_$(dpkg --print-architecture).deb
```

### Arch Linux

从 [AUR](https://aur.archlinux.org/packages/netdiskgo-bin) 安装，用 Homebrew 安装，或将 `yay` 换成 `paru`。

```sh
yay -S netdiskgo-bin
```

### 其他 Linux 发行版

先安装 GTK 4。系统支持 FUSE 时，可下载对应架构的 `.AppImage`，在文件属性里允许作为程序执行，双击即可启动。请放在可写目录，方便在应用内更新。

也可以下载 `.tar.gz`，在下载目录运行。

```sh
mkdir -p NetdiskGo && tar -xzf netdiskgo-*-linux-*.tar.gz -C NetdiskGo && ./NetdiskGo/netdiskgo
```

### 更新

通过包管理器安装的版本用原包管理器升级。其他版本启动时自动检查更新，也可在「设置 → 关于 → 检查更新」手动检查。应用内更新需要安装目录可写。

## 登录与切换账号

在登录页选择百度网盘或夸克网盘后，用对应的手机 App 扫码，或粘贴该网盘的 Cookie。百度网盘还可以沿用本机百度网盘 Linux 客户端或 BaiduPCS-Go 的登录状态。

在「设置 → 账户」可查看夸克会员到期时间，按本机时区显示。

每个账号有自己的传输队列。点左下角的头像可以添加账号，也可以切回最近用过的账号。要查看或移除已保存的账号，点「切换账号」。切换时，原账号的传输会停止，切回来后可以继续。

### WebDAV 只读连接

自 v0.25.0 起，登录页也支持 WebDAV。选择「WebDAV」，填写服务端提供的 WebDAV 地址（例如 `https://cloud.example.com/dav/`）、根目录（留空使用服务器根目录）、用户名和应用密码，再点「连接」。推荐使用 HTTPS 和专用应用密码；明文 HTTP 需显式开启「允许明文 HTTP（不推荐）」。凭据加密保存在本机。

- 支持目录浏览、文件预览、媒体播放和下载。
- 当前为只读连接，不支持上传、新建文件夹、重命名、删除、分享、跨网盘互传、搜索、离线下载、回收站和 MCP。
- 播放和分块下载依赖服务器支持 Range 分段读取；如果服务器忽略 Range，下载及小文件预览改用顺序读取，无法拖动播放的媒体请下载后打开。

## 文件与传输

百度和夸克：把文件或文件夹拖进当前目录就能上传，也可以点右上角的「上传」。选中文件后可以下载、分享、移动、复制、重命名、查看详情或删除。误删的文件可以从回收站还原。

在 macOS 和 Windows 上，选中一个或多个文件，把底部的「下载」按钮拖到访达或文件资源管理器中的目标文件夹。预览页的「下载」按钮也能拖。拖出保存共用下载限速，完成前请保持应用运行并留在当前账号。下载文件夹、使用快传或需要断点续传时，请直接点击「下载」。

文件页支持深浅色和快捷键，可以在列表和网格之间切换。在子文件夹里搜索时，可以把搜索范围扩大到整个网盘。登录后自动测速目前只支持百度网盘。

百度和夸克都可以在「离线下载 → 新建任务」粘贴磁力链接或 HTTP、HTTPS、FTP 直链，选择网盘保存目录。使用夸克时，点击「解析链接」勾选文件，同名文件会一起下载。任务由网盘执行，能否下载取决于资源状态和账号额度。取消夸克任务会同时移除任务记录。

夸克用户可以点「设置 → 传输 → 测速」。测速会从网盘里至少 24 MiB 的文件读取最多 512 MiB 数据，随时可取消。文件不会保存到本机，也不会触发快传。开启「自动优化传输」后，应用按当前账号和会员等级的实测结果选择下载连接数、分块大小和同时下载的文件数。手动模式保留自选的连接数和文件数。

支持分段读取的连接可以多线程下载。在「传输」里可以查看进度、暂停任务或断点续传。夸克支持秒传和分片上传。同一次登录期间，续传可以复用已上传的分片。重启应用后需要重新申请上传凭据。

默认情况下，关闭窗口就会退出应用。想让传输在后台继续，请在「设置 → 通用」里打开「关闭窗口时隐藏」。开启后，系统托盘或 macOS 菜单栏会出现 NetdiskGo 图标。图标也可以单独开启。关闭图标会恢复默认的关窗行为。

打开图标菜单可查看未完成任务数和速度，也能暂停或继续传输。macOS 和支持操作按钮的 Linux 桌面还可以从完成通知中定位文件，或打开「传输 → 已完成」。

## 跨网盘互传

1. 打开侧栏的「跨网盘分享」，按提示添加另一个网盘的账号。
2. 确认「来源」和「保存到」的账号。如果需要反向复制，点「交换方向」。
3. 选择文件或文件夹，点「下一步」。选好目标文件夹后，点「保存到这里」→「添加任务」。

NetdiskGo 会保留源文件，目标位置遇到同名项时保留两份。文件分片通过本机内存边下边传，不生成本地临时文件。传输会占用本机的下载和上传带宽，请保持应用运行。[100 GB 分批迁移指南](https://pengstem.github.io/NetdiskGo/migration/)

## 分享与转存

在「分享」页可以查看自己创建的链接、复制提取码或取消分享。macOS 和 Windows 还可以点「系统分享」，把链接和提取码一起交给其他应用。要发送文件本身，可在「传输 → 已完成」中使用「系统分享本地文件」。

先切换到链接所属网盘的账号，点「转存链接」，或在文件页按 `⌘V`（Windows 和 Linux 用 `Ctrl+V`）粘贴分享文本。复制链接后切回 NetdiskGo，应用也会自动识别当前网盘的链接和提取码。

选好目标文件夹，点「全部保存」或「保存所选」后才会开始转存。

## 预览文件与播放视频

双击图片、文档或代码文件就能预览，也可以试听音频。

- 双击 PDF、Word（DOC、DOCX）、Excel（XLS、XLSX）或 PowerPoint（PPT、PPTX）文件即可翻页和缩放。PDF 预览上限为 200 MiB，Office 文档为 32 MiB。查看文本时按 `⌘F` 或 `Ctrl+F` 查找。
- TXT 默认使用阅读视图。点顶部的「源文本」可查看行号。日志和配置文件默认显示源文本，也可以切换到「阅读视图」。
- 窗口足够宽时，点 Markdown 目录可跳到对应章节。看长代码时，拖动右侧的缩略图可以快速滚动。
- Markdown 相对链接可跳到另一份文档的标题或 HTML 锚点。将 `![路线图](配图/路线.png)` 单独写成一段，可显示网盘缩略图。配图须放在文档所在目录或其子目录中。每份文档最多加载 32 个图片引用，涉及的文件夹最多为 8 个。外部图片、缺少缩略图的图片和行内图片显示替代文字。
- 预览代码时，点行号左侧添加或移除书签。点顶部的「行书签」跳到已标记的行。关闭预览时清空书签。
- 想先看几帧视频，把鼠标停在文件名上，点「预览视频画面」，再左右移动鼠标。支持的格式取决于系统解码器。

播放完整视频需要另装播放器。默认用 **mpv**，也可以用 **VLC**、Windows 上的 **PotPlayer** 或 macOS 上的 **IINA**。在「设置 → 预览」里选择播放器或指定路径。

播放器通过本机地址读取视频，播放时请保持 NetdiskGo 运行。音轨和字幕由播放器处理。如果回看 MKV 时 PGS 字幕消失，可以试试切回 mpv。

夸克默认优先播放当前账号可用的最高画质 MP4 或 HLS，没有可用版本时尝试原文件。想保留原画质、字幕和音轨，可打开「设置 → 预览 → 优先播放夸克原文件」。原文件可能需要更高带宽，直连不可用时会尝试转码。

## 夸克自动快传

夸克普通用户首次下载单个文件、预览文件或播放视频时，可以选择是否开启「自动快传」。之后可以在「设置 → 传输」里更改。

**快传会把文件发到夸克的「发给自己」，登录同一账号的其他设备也能看到记录。** 同一次登录期间，同一个文件只发一次，暂停后续传也不用重发。

只把鼠标停在文件上、批量下载或下载整个文件夹都不会触发快传。会员账号和无法确认会员状态的账号走普通通道。

## AI 智能体与 MCP

百度、夸克账号登录后打开「设置 → AI 智能体」，开启默认关闭的 MCP 服务并确认警告。点击开关旁的齿轮按钮，在 Codex、Claude Code、Cursor、VS Code 或 Claude Desktop 旁点击「添加」，然后重启对应客户端。手动配置可在「其他客户端」中复制。

**开启即授予当前网盘的完整读写权限。** 同一系统用户下的程序可以读取和分享文件、上传本机文件、永久删除文件，NetdiskGo 不再逐次确认。AI 客户端可能把内容发给远端模型。只在信任本机程序和客户端时开启。

可让智能体查找文档、整理文件夹、读写笔记、管理分享和传输。切换账号后需要重新连接。详见 [MCP 接入与工具说明](docs/mcp.md)。

## 常见问题

### 下载速度受什么影响？

NetdiskGo 不承诺突破网盘限速。实际速度受账号权益、网盘服务和本地网络影响。

### 登录凭据保存在哪里？

登录凭据加密保存在本机的应用数据目录。macOS 将密钥保存在同一目录，其他平台优先使用系统凭据存储，不可用时也会使用本地密钥文件。请勿分享应用数据目录、Cookie 或登录二维码。

### 支持 Apple 芯片和 Linux ARM64 吗？

支持。macOS 支持 Apple 芯片和 Intel。Linux 和 Windows 均提供 `amd64` 与 `arm64` 构建，Arch Linux 的 AUR 包支持 x86_64 和 aarch64。

### NetdiskGo 和 BaiduNetGo 是什么关系？

NetdiskGo 原名 BaiduNetGo。自 v0.17.0 起加入夸克网盘支持，升级后沿用原有登录、设置和传输记录。

- **macOS**　如果升级后仍显示 `BaiduNetGo.app`，退出应用后在「应用程序」中将它改名为 `NetdiskGo.app` 即可。
- **Arch Linux**　从 `baidunetgo-bin` 升级时，在包冲突提示中确认移除旧包。新包保留 `baidunetgo` 命令。从手动安装迁移时，先确认 `/usr/bin/netdiskgo` 能启动，再停用旧版更新任务并移除旧启动器。

### 还有哪些使用指南？

[跨网盘互传](https://pengstem.github.io/NetdiskGo/transfer/) · [多账号管理](https://pengstem.github.io/NetdiskGo/accounts/) · [在线播放](https://pengstem.github.io/NetdiskGo/streaming/) · [百度网盘 Linux 替代方案](https://pengstem.github.io/NetdiskGo/baidu-linux/) · [Linux 使用夸克网盘](https://pengstem.github.io/NetdiskGo/quark-linux/) · [与 BaiduPCS-Go 对比](https://pengstem.github.io/NetdiskGo/baidupcs-go/)

## 开发与贡献

NetdiskGo 用纯 Go 编写，界面由 [MyGo](https://github.com/egoist/mygo) 原生 UI 在 GPU 上绘制，不依赖 Electron 或 WebView，百度网盘访问使用 [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go)，夸克接口参考了 [GoQuark](https://github.com/ButterFuture/GoQuark)。安装 Go 1.27.5 或更新版本后，在仓库根目录运行以下命令。

```bash
BAIDUNETGO_FAKE=1 go run .  # 使用内置模拟网盘，无需账号
go tool mygo dev            # 热重载开发，默认连接真实网盘
go test ./...
```

欢迎[反馈问题](https://github.com/pengstem/NetdiskGo/issues)或提交 Pull Request。请附上系统、版本和复现步骤，截图前遮住账号、私人文件和分享链接。界面改动可用模拟网盘演示。

[开发、测试与发版说明](docs/development.md) · [更新日志](CHANGELOG.md) · [致谢](NOTICE)

## 许可证

NetdiskGo 自有代码采用 [Apache-2.0](LICENSE)。第三方组件按各自许可证分发，见 [NOTICE](NOTICE)。
