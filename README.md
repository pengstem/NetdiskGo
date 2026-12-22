<p align="center"><img src="resources/icon.png" width="96" alt="NetdiskGo 图标"></p>
<h1 align="center">NetdiskGo</h1>
<p align="center">开源的百度网盘与夸克网盘第三方桌面客户端，支持 macOS、Windows 和 Linux。<br>跨网盘互传 · 多账号管理 · 在线播放 · 断点续传</p>
<p align="center">
  <a href="https://github.com/pengstem/NetdiskGo/releases/latest"><img alt="最新版本" src="https://img.shields.io/github/v/release/pengstem/NetdiskGo"></a>
  <a href="https://github.com/pengstem/NetdiskGo/releases"><img alt="发布文件下载量" src="https://img.shields.io/github/downloads/pengstem/NetdiskGo/total"></a>
  <a href="https://github.com/pengstem/NetdiskGo/stargazers"><img alt="GitHub Stars" src="https://img.shields.io/github/stars/pengstem/NetdiskGo"></a>
  <a href="LICENSE"><img alt="Apache-2.0 许可证" src="https://img.shields.io/github/license/pengstem/NetdiskGo"></a>
</p>
<p align="center"><a href="https://pengstem.github.io/NetdiskGo/">官网</a> · <strong><a href="https://github.com/pengstem/NetdiskGo/releases/latest">下载最新版</a></strong> · <a href="#安装与更新">安装指南</a> · <a href="#常见问题">常见问题</a> · <a href="CHANGELOG.md">更新日志</a> · <a href="README.en.md">English</a></p>
<p align="center">如果 NetdiskGo 让你用网盘更顺手了，点一下右上角的 ⭐ Star 鼓励我吧 🐱</p>

![NetdiskGo 浅色模式下的模拟网盘，左侧为导航和容量，右侧为文件列表、搜索和上传入口](docs/screenshots/list.png)

## 功能一览

| 功能 | 在 NetdiskGo 里可以做什么 |
| --- | --- |
| [跨网盘互传](https://pengstem.github.io/NetdiskGo/transfer/) | 在百度网盘和夸克网盘之间双向复制文件或整个文件夹，无需在本地保存临时文件。 |
| [多账号管理](https://pengstem.github.io/NetdiskGo/accounts/) | 从头像菜单切换账号，每个账号单独保存传输队列。 |
| [在线播放](https://pengstem.github.io/NetdiskGo/streaming/) | 用 mpv、VLC、IINA 或 PotPlayer 播放网盘视频，无需先下载完整文件。 |
| 在线预览 | 查看图片、PDF、Markdown 和代码，试听音频，移动鼠标预览视频画面。 |
| 文件传输 | 多线程下载、断点续传、分片上传，支持拖入整个文件夹。夸克还支持秒传。 |
| 分享与转存 | 创建和管理分享链接，自动识别剪贴板里的链接和提取码，按需转存。 |
| 原生界面 | 纯 Go 开发，GPU 绘制界面，无需 Electron 或 WebView。支持深浅色、快捷键、列表和网格视图。 |

## 安装与更新

[下载安装包](https://github.com/pengstem/NetdiskGo/releases/latest) · Intel / AMD 选 `amd64`，ARM 选 `arm64`。

分平台安装指南 · [macOS](https://pengstem.github.io/NetdiskGo/macos/) · [Windows](https://pengstem.github.io/NetdiskGo/windows/) · [Linux](https://pengstem.github.io/NetdiskGo/linux/)

### macOS

也可将通用版 `.dmg` 中的 NetdiskGo 拖入「应用程序」。应用使用自签名证书，未经 Apple 公证。

```sh
brew install --cask pengstem/tap/netdiskgo
```

### Windows

下载 `.exe` 后，在下载目录打开 PowerShell。便携版请完整解压 `.zip` 后运行。

```powershell
Start-Process (Get-Item .\netdiskgo-setup-*.exe).FullName
```

### Debian / Ubuntu

下载 `.deb` 后，在下载目录运行。

```sh
sudo apt install ./netdiskgo_*_$(dpkg --print-architecture).deb
```

### Arch Linux

从 [AUR](https://aur.archlinux.org/packages/netdiskgo-bin) 安装，也可将 `yay` 换成 `paru`。

```sh
yay -S netdiskgo-bin
```

### 其他 Linux 发行版

先安装 GTK 4，下载 `.tar.gz` 后在下载目录运行。

```sh
mkdir -p NetdiskGo && tar -xzf netdiskgo-*-linux-*.tar.gz -C NetdiskGo && ./NetdiskGo/netdiskgo
```

### 更新

通过包管理器安装的版本用原包管理器升级。其他版本启动时自动检查更新，也可在「设置 → 关于 → 检查更新」手动检查。应用内更新需要安装目录可写。

## 开始使用

1. **登录**　在登录页选择百度网盘或夸克网盘，用对应的手机 App 扫码，或粘贴对应站点的 Cookie。百度账号还可以沿用本机百度网盘 Linux 客户端或 BaiduPCS-Go 的登录。
2. **管理文件**　把文件或文件夹拖入「我的文件」即可上传。选中文件可下载、分享、移动、复制、重命名、查看详情或删除。搜索范围可从当前文件夹切换到整个网盘。误删的文件可在回收站还原。
3. **查看进度**　在「传输」查看上传和下载任务。默认关窗退出。如需关窗后继续传输，在「设置 → 通用」开启「关闭窗口时隐藏」，系统托盘或 macOS 菜单栏会显示应用图标。关闭托盘或菜单栏图标后，关窗会再次退出应用。

## 常见问题

### Linux 上能用同一个图形客户端管理百度网盘和夸克网盘吗？

可以。NetdiskGo 提供 Linux 原生图形界面，两个网盘都支持扫码登录、搜索、上传下载、分享转存和回收站还原。Linux 需要 GTK 4。离线下载和自动测速目前仅适用于百度网盘。

[百度网盘 Linux 替代方案](https://pengstem.github.io/NetdiskGo/baidu-linux/) · [Linux 使用夸克网盘](https://pengstem.github.io/NetdiskGo/quark-linux/) · [与 BaiduPCS-Go 对比](https://pengstem.github.io/NetdiskGo/baidupcs-go/)

### 怎么在百度网盘和夸克网盘之间互传文件？

1. 打开侧栏的「跨网盘分享」，按提示添加另一个网盘的账号。
2. 确认「来源」和「保存到」的账号。如果需要反向复制，点「交换方向」。
3. 选择文件或文件夹，点「下一步」。选好目标文件夹后，点「保存到这里」→「添加任务」。

NetdiskGo 会保留源文件，目标位置遇到同名项时保留两份。文件分片通过本机内存边下边传，不生成本地临时文件。传输会占用本机的下载和上传带宽，请保持应用运行。[100 GB 分批迁移指南](https://pengstem.github.io/NetdiskGo/migration/)

### 怎么切换多个网盘账号？

点左下角头像，选择「添加账号」或直接切换到最近使用的账号。「切换账号」会列出所有已保存的账号，也可以在那里移除登录。切换时原账号的上传下载会停止，切回后可继续任务。

### 怎么转存别人分享的文件？

切换到链接所属网盘的账号，打开「分享」→「转存链接」，或在文件页按 `Ctrl+V`（macOS 用 `⌘V`）粘贴分享文本。切回 NetdiskGo 时也会自动识别链接和提取码。选好目标文件夹，点「全部保存」或「保存所选」才会转存。自己创建的链接可在「分享」页复制提取码或取消分享。

### 能不下载完整文件就看网盘视频吗？

可以。安装 **mpv**（默认）或 **VLC**，在「设置 → 预览」中选择播放器或指定路径。Windows 还支持 **PotPlayer**，macOS 还支持 **IINA**。播放器通过本机地址读取视频，播放期间请保持 NetdiskGo 运行。

夸克视频优先使用当前账号可用的 MP4 或 HLS 转码版本，画质、字幕和音轨可能与原文件不同。没有可用转码时才尝试串流原文件。音轨和字幕由播放器处理，回看 MKV 时若 PGS 字幕消失，建议切回 mpv。

### 如何快速预览文档和视频画面？

双击文件打开预览。PDF 支持缩放，文本可按 `Ctrl+F` 或 `⌘F` 查找。窗口足够宽时，可点击 Markdown 目录跳转到章节，或拖动长代码右侧的缩略图快速滚动。将鼠标停在视频文件名上，点击「预览视频画面」后左右移动指针即可浏览画面。支持的格式取决于系统解码器。

### 能突破网盘限速吗？夸克自动快传会留下记录吗？

NetdiskGo 不承诺突破网盘限速。实际速度受账号权益、网盘服务和本地网络影响。

夸克普通用户首次下载单个文件、预览或播放视频时，可选择是否启用「自动快传」，之后可在「设置 → 传输」更改。**快传会把文件发到夸克「发给自己」，登录同一账号的其他设备也能看到记录。** 同一次登录会复用回执，暂停后续传无需重发。仅悬停、批量下载或下载文件夹不会自动发送。会员或会员状态未知时使用普通通道。

### 夸克上传中断后能续传吗？

同一次登录期间，夸克网盘可以复用已上传的分片。重新启动 NetdiskGo 后需要重新申请上传凭据。

### 登录凭据保存在哪里？

登录凭据加密保存在本机的应用数据目录。macOS 将密钥保存在同一目录，其他平台优先使用系统凭据存储，不可用时也会使用本地密钥文件。请勿分享应用数据目录、Cookie 或登录二维码。

### 支持 Apple 芯片和 Linux ARM64 吗？

支持。macOS 通用版同时支持 Apple 芯片和 Intel。Linux 和 Windows 均提供 `amd64` 与 `arm64` 构建，Arch Linux 的 AUR 包支持 x86_64 和 aarch64。

### NetdiskGo 和 BaiduNetGo 是什么关系？

NetdiskGo 原名 BaiduNetGo。自 v0.17.0 起加入夸克网盘支持，升级后沿用原有登录、设置和传输记录。

- **macOS**　如果升级后仍显示 `BaiduNetGo.app`，退出应用后在「应用程序」中将它改名为 `NetdiskGo.app` 即可。
- **Arch Linux**　从 `baidunetgo-bin` 升级时，在包冲突提示中确认移除旧包。新包保留 `baidunetgo` 命令。从手动安装迁移时，先确认 `/usr/bin/netdiskgo` 能启动，再停用旧版更新任务并移除旧启动器。

## 开发与贡献

界面由 [MyGo](https://github.com/egoist/mygo) 原生 UI 绘制，百度网盘访问使用 [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go)，夸克接口参考了 [GoQuark](https://github.com/ButterFuture/GoQuark)。安装 Go 1.27.3 或更新版本后，在仓库根目录运行以下命令。

```bash
BAIDUNETGO_FAKE=1 go run .  # 使用内置模拟网盘，无需账号
go tool mygo dev            # 热重载开发，默认连接真实网盘
go test ./...
```

欢迎[反馈问题](https://github.com/pengstem/NetdiskGo/issues)或提交 Pull Request。请附上系统、版本和复现步骤，截图前遮住账号、私人文件和分享链接。界面改动可用模拟网盘演示。

[开发、测试与发版说明](docs/development.md) · [更新日志](CHANGELOG.md) · [致谢](NOTICE)

## 许可证

NetdiskGo 自有代码采用 [Apache-2.0](LICENSE)。第三方组件按各自许可证分发，见 [NOTICE](NOTICE)。
