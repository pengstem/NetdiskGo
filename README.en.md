<p align="center"><img src="resources/icon.png" width="96" alt="NetdiskGo icon"></p>
<h1 align="center">NetdiskGo</h1>
<p align="center">An open-source desktop client for Baidu Netdisk, Quark Drive and read-only WebDAV on macOS, Windows and Linux.</p>
<p align="center">
  <a href="https://github.com/pengstem/NetdiskGo/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/pengstem/NetdiskGo"></a>
  <a href="https://github.com/pengstem/NetdiskGo/releases"><img alt="Release asset downloads" src="https://img.shields.io/github/downloads/pengstem/NetdiskGo/total"></a>
  <a href="https://github.com/pengstem/NetdiskGo/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/pengstem/NetdiskGo"></a>
  <a href="LICENSE"><img alt="Apache-2.0 license" src="https://img.shields.io/github/license/pengstem/NetdiskGo"></a>
</p>
<p align="center"><a href="https://pengstem.github.io/NetdiskGo/en/">Website</a> · <strong><a href="#installation-and-updates">Download</a></strong> · <a href="#installation-and-updates">Install</a> · <a href="#faq">FAQ</a> · <a href="CHANGELOG.md">Changelog (Chinese)</a> · <a href="README.md">简体中文</a></p>

![NetdiskGo in light mode showing a demo drive with storage usage, file list, search and upload controls](docs/screenshots/list.png)

## Contents

- [Installation and updates](#installation-and-updates) · [macOS](#macos) · [Windows](#windows) · [Debian / Ubuntu](#debian--ubuntu) · [Arch Linux](#arch-linux) · [Other Linux distributions](#other-linux-distributions)
- [Signing in and switching accounts](#signing-in-and-switching-accounts) · [Read-only WebDAV connection](#read-only-webdav-connection)
- [Files and transfers](#files-and-transfers)
- [Copying between drives](#copying-between-drives)
- [Sharing links and saving files](#sharing-links-and-saving-files)
- [File previews and video playback](#file-previews-and-video-playback)
- [Quark automatic transfers](#quark-automatic-transfers)
- [AI agents and MCP](#ai-agents-and-mcp)
- [FAQ](#faq)
- [Development and contributions](#development-and-contributions)
- [License](#license)

## Installation and updates

<!-- downloads -->

| System | Processor | Download |
| --- | --- | --- |
| macOS | Apple silicon | [DMG](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-arm64.dmg) |
| macOS | Intel | [DMG](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-amd64.dmg) |
| Windows | Intel / AMD (x64) | [Installer](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-setup-0.25.0-amd64.exe) · [Portable ZIP](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/NetdiskGo-0.25.0-windows-amd64.zip) |
| Windows | ARM64 (Snapdragon) | [Installer](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-setup-0.25.0-arm64.exe) · [Portable ZIP](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/NetdiskGo-0.25.0-windows-arm64.zip) |
| Debian / Ubuntu | Intel / AMD (x64) | [DEB](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo_0.25.0_amd64.deb) |
| Debian / Ubuntu | ARM64 (Snapdragon) | [DEB](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo_0.25.0_arm64.deb) |
| Linux | Intel / AMD (x64) | [AppImage](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-x86_64.AppImage) · [tar.gz](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-amd64.tar.gz) |
| Linux | ARM64 (Snapdragon) | [AppImage](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-arm64.AppImage) · [tar.gz](https://github.com/pengstem/NetdiskGo/releases/download/v0.25.0/netdiskgo-0.25.0-linux-arm64.tar.gz) |

On Mac, check ** → About This Mac**. On Windows, check **Settings → System → About → System type**. On Linux, run `uname -m` (`x86_64` = Intel / AMD, `aarch64` = ARM64).

<!-- /downloads -->

Installation guides · [macOS](https://pengstem.github.io/NetdiskGo/en/macos/) · [Windows](https://pengstem.github.io/NetdiskGo/en/windows/) · [Linux](https://pengstem.github.io/NetdiskGo/en/linux/)

### macOS

Install with Homebrew or drag NetdiskGo from the matching `.dmg` into Applications. The app is self-signed and has not been notarized by Apple.

```sh
brew install --cask pengstem/tap/netdiskgo
```

### Windows

Double-click the downloaded `.exe` or run the command below in PowerShell from the download folder. For the portable version, extract the entire `.zip` before launching.

```powershell
Start-Process (Get-Item .\netdiskgo-setup-*.exe).FullName
```

### Debian / Ubuntu

Download the `.deb` and run this in its folder.

```sh
sudo apt install ./netdiskgo_*_$(dpkg --print-architecture).deb
```

### Arch Linux

Install from the [AUR](https://aur.archlinux.org/packages/netdiskgo-bin) with `yay` or `paru`.

```sh
yay -S netdiskgo-bin
```

### Other Linux distributions

Install GTK 4. On systems with FUSE, download the `.AppImage` for your architecture, allow execution in its file properties and double-click to start. Keep it in a writable folder for in-app updates.

You can also download the `.tar.gz` and run this in its folder.

```sh
mkdir -p NetdiskGo && tar -xzf netdiskgo-*-linux-*.tar.gz -C NetdiskGo && ./NetdiskGo/netdiskgo
```

### Updates

Use your package manager for updates if you installed through one. Other builds check on startup or via **设置 → 关于 → 检查更新**. In-app updates require a writable installation directory.

## Signing in and switching accounts

The interface is in Simplified Chinese. This guide includes the labels you'll see in the app.

Choose Baidu Netdisk (百度网盘) or Quark Drive (夸克网盘). Scan the QR code with the matching mobile app or paste the site's cookies. You can also import a local Baidu session from the official Linux client or BaiduPCS-Go.

Check your Quark membership expiry under **设置 → 账户**. Times use your local time zone.

Each account has its own transfer queue. Click your profile picture in the lower left to add an account (**添加账号**) or switch to a recent one. Choose **切换账号** to list or remove saved logins. Switching accounts stops the previous account's uploads and downloads. You can resume them when you switch back.

### Read-only WebDAV connection

Since v0.25.0, choose **WebDAV** on the sign-in screen. Enter the server's WebDAV URL (for example, `https://cloud.example.com/dav/`), root directory (leave blank to use the server root), username and app password, then click **连接**. HTTPS and a dedicated app password are recommended. Plain HTTP requires explicitly enabling **允许明文 HTTP（不推荐）**. Credentials are encrypted locally.

- Browse directories, preview files, play media and download files.
- This connection is read-only. Uploads, folder creation, renaming, deletion, sharing, cross-drive transfers, search, offline downloads, the recycle bin and MCP are not supported.
- Playback and chunked downloads depend on server support for Range requests. If the server ignores Range, downloads and small-file previews fall back to sequential reads. Download media before playing if seeking is not supported.

## Files and transfers

For Baidu and Quark, drag files or folders into **我的文件** to upload them, or click **上传** in the upper right. Select items to download, share, move, copy, rename, inspect or delete them. Restore deleted files from **回收站**.

The file browser supports keyboard shortcuts, light and dark modes, and list and grid views. When searching a folder, you can expand the search to the entire drive. Only Baidu Netdisk supports automatic speed tests at sign-in.

On either drive, open **离线下载 → 新建任务**, paste a magnet link or a direct HTTP, HTTPS or FTP URL, and choose a destination folder. On Quark, click **解析链接** to select files. Files with the same name are selected together. The drive runs the task in the cloud, subject to resource availability and your account quota. Canceling a Quark task also removes its record.

On Quark, choose **设置 → 传输 → 测速** to measure download speed. The test reads up to 512 MiB from files of at least 24 MiB. It never saves the files or sends them to your chat. You can cancel at any time. With **自动优化传输** enabled, NetdiskGo uses the results for the current account and plan to choose connection counts, block size and simultaneous downloads. Manual mode keeps your connection and file counts.

On macOS and Windows, select one or more files and drag the **下载** button to a folder in Finder or File Explorer. You can also drag the same button in a preview. These copies share the download speed limit. Keep the app open and stay signed in to the same account until the copy finishes. For folders, Quark fast transfers or resumable downloads, click **下载**.

Open **传输** to check progress, pause transfers or resume them. Downloads use multiple connections when the server supports ranged reads. Quark supports instant uploads for matching files and can reuse uploaded parts during the same session. After a restart, NetdiskGo requests fresh upload credentials.

Closing the window quits the app by default. To keep transfers running, turn on **设置 → 通用 → 关闭窗口时隐藏**. This also shows the system tray or macOS menu bar icon. You can enable the icon separately. Turning it off restores the default window behavior.

Open the icon menu to see the number of unfinished tasks and the current speed, or to pause or resume transfers. On macOS and Linux desktops with notification buttons, you can also locate files or open **传输 → 已完成** from a completion notification.

## Copying between drives

1. Open **跨网盘分享** in the sidebar and add an account for the other service if prompted.
2. Check the source (**来源**) and destination (**保存到**) accounts. Use **交换方向** to reverse the direction.
3. Select files or folders and click **下一步**. Choose the destination folder, click **保存到这里**, then **添加任务**.

NetdiskGo leaves the originals in place and keeps both copies if names conflict. It downloads and uploads chunks through your computer's memory without writing temporary files to disk. This uses both your download and upload bandwidth. Keep NetdiskGo running until the transfer finishes. [Plan a 100 GB migration](https://pengstem.github.io/NetdiskGo/en/migration/)

## Sharing links and saving files

Switch to an account on the service that issued the link. Open **分享 → 转存链接** or paste the share text in the file browser with `Ctrl+V` (`⌘V` on macOS). NetdiskGo also detects links and access codes when you return to the app. Choose a destination and confirm with **全部保存** for all files or **保存所选** for selected items.

Under **分享**, you can also copy access codes or revoke your own links. On macOS and Windows, use **系统分享** to send a link and its access code together through another app. To send the downloaded file itself, use **系统分享本地文件** under **传输 → 已完成**.

## File previews and video playback

Double-click an image, document or source file to preview it. You can also listen to audio files. Scroll and zoom through PDFs (up to 200 MiB) and Word, Excel or PowerPoint files (DOC, DOCX, XLS, XLSX, PPT and PPTX up to 32 MiB). Search text with `Ctrl+F` or `⌘F`. In a wide window, use the Markdown outline to jump to headings or drag the code minimap to scroll.

TXT files open in reading view. Select **源文本** to see line numbers. Plain-text logs and configuration files open in source view. Select **阅读视图** to switch to reading view.

Markdown links can jump to a heading or HTML anchor in another document. Put `![Route](photos/route.png)` in its own paragraph to show a drive thumbnail. The preview loads up to 32 image references across 8 folders within the document’s directory tree. External images, inline images and files without thumbnails show alt text.

In a code preview, click to the left of a line number to add or remove a bookmark. Use **行书签** in the toolbar to jump to a marked line. Bookmarks clear when you close the preview.

To skim a video, hover over its filename, click **预览视频画面** and move the pointer left or right. Format support depends on system codecs.

To stream a full video, install **mpv** (default) or **VLC** and select the player or specify its path under **设置 → 预览**. You can also use **PotPlayer** on Windows or **IINA** on macOS. Keep NetdiskGo running while the player reads from a local URL.

Quark defaults to the highest available quality in MP4 or HLS and falls back to the original. Enable **设置 → 预览 → 优先播放夸克原文件** to preserve original quality, subtitles and audio tracks. This may require more bandwidth. If the direct link fails the initial check, NetdiskGo tries a transcode. The player handles subtitles and audio tracks. If PGS subtitles disappear after seeking back in an MKV, try mpv.

## Quark automatic transfers

Quark users on a free plan can opt into **自动快传** when downloading a single file, previewing video frames or playing a video. Change this later under **设置 → 传输**.

**The feature sends the file to your Quark “Send to myself” chat (发给自己). Other devices signed in to the same account can see the record.** Resuming a download in the same session won’t send the file again.

Hovering, batch downloads and folder downloads do not trigger a send. Paid accounts and accounts with unknown membership status use the standard channel.

## AI agents and MCP

For Baidu and Quark accounts, in Settings → AI Agents, turn on MCP and accept the warning. Click the gear next to the switch, click Add for Codex, Claude Code, Cursor, VS Code or Claude Desktop, then restart the client. Open Other Clients to copy a manual configuration.

**MCP is off by default.** Enabling it gives programs running as your OS user full access to the active drive, including local uploads, sharing and permanent deletion without further prompts from NetdiskGo. Your AI client may send content to a remote model. Connect only trusted clients. Switching accounts disconnects existing sessions. See the [MCP guide in Chinese](docs/mcp.md) for the tool list and limits.

## FAQ

### What affects download speed?

NetdiskGo doesn't guarantee speeds beyond your account's limits. Throughput depends on your plan, the drive service and your network.

### Where are my credentials stored?

NetdiskGo encrypts saved sessions in the local app data directory. On macOS, the key is stored in the same directory. Other platforms use the system credential store when available and fall back to a local key file. Keep your app data directory, cookies and sign-in QR codes private.

### Does NetdiskGo support Apple silicon and Linux ARM64?

Yes. macOS supports Apple silicon and Intel Macs. Linux and Windows releases include both `amd64` and `arm64` builds. The Arch Linux AUR package supports x86_64 and aarch64.

### What happened to BaiduNetGo?

BaiduNetGo became NetdiskGo when Quark Drive support arrived in v0.17.0. Upgrades keep your saved logins, settings and transfer history.

- **macOS** — If Applications still shows `BaiduNetGo.app` after an update, quit the app and rename it to `NetdiskGo.app`.
- **Arch Linux** — When upgrading from `baidunetgo-bin`, accept the prompt to remove the conflicting old package. The new package keeps the `baidunetgo` command. If migrating from a manual installation, confirm that `/usr/bin/netdiskgo` starts before disabling the old updater and removing the old launcher.

### Where can I find more guides?

[Cross-drive transfers](https://pengstem.github.io/NetdiskGo/en/transfer/) · [Multiple accounts](https://pengstem.github.io/NetdiskGo/en/accounts/) · [Video streaming](https://pengstem.github.io/NetdiskGo/en/streaming/) · [Linux alternatives for Baidu](https://pengstem.github.io/NetdiskGo/en/baidu-linux/) · [Quark Drive on Linux](https://pengstem.github.io/NetdiskGo/en/quark-linux/) · [Compare BaiduPCS-Go](https://pengstem.github.io/NetdiskGo/en/baidupcs-go/)

## Development and contributions

NetdiskGo is written in pure Go. It uses [MyGo](https://github.com/egoist/mygo) to draw its native UI on the GPU and [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go) for Baidu access. The Quark integration draws on [GoQuark](https://github.com/ButterFuture/GoQuark). Install Go 1.27.5 or later and run these commands from the repository root.

```bash
BAIDUNETGO_FAKE=1 go run .  # Run with the demo drive, no account required
go tool mygo dev            # Live reload, connects to real services by default
go test ./...
```

[Issue reports](https://github.com/pengstem/NetdiskGo/issues) and pull requests are welcome. Include your OS, app version and steps to reproduce. Hide account details, private filenames and share links in screenshots. Use the demo drive to show UI changes.

[Development, testing and releases (Chinese)](docs/development.md) · [Changelog (Chinese)](CHANGELOG.md) · [Credits](NOTICE)

## License

NetdiskGo's own code is licensed under [Apache-2.0](LICENSE). Third-party components retain their respective licenses. See [NOTICE](NOTICE).
