<p align="center"><img src="resources/icon.png" width="96" alt="NetdiskGo icon"></p>
<h1 align="center">NetdiskGo</h1>
<p align="center">An open-source, third-party desktop client for Baidu Netdisk and Quark Drive on macOS, Windows and Linux.<br>Copy between drives · Switch accounts · Stream video · Resume downloads</p>
<p align="center">
  <a href="https://github.com/pengstem/NetdiskGo/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/pengstem/NetdiskGo"></a>
  <a href="https://github.com/pengstem/NetdiskGo/releases"><img alt="Release asset downloads" src="https://img.shields.io/github/downloads/pengstem/NetdiskGo/total"></a>
  <a href="https://github.com/pengstem/NetdiskGo/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/pengstem/NetdiskGo"></a>
  <a href="LICENSE"><img alt="Apache-2.0 license" src="https://img.shields.io/github/license/pengstem/NetdiskGo"></a>
</p>
<p align="center"><a href="https://pengstem.github.io/NetdiskGo/en/">Website</a> · <strong><a href="https://github.com/pengstem/NetdiskGo/releases/latest">Download</a></strong> · <a href="#installation-and-updates">Install</a> · <a href="#faq">FAQ</a> · <a href="CHANGELOG.md">Changelog (Chinese)</a> · <a href="README.md">简体中文</a></p>
<p align="center">If NetdiskGo makes your day a little easier, give it a ⭐ on GitHub! 🐱</p>

![NetdiskGo in light mode showing a demo drive with storage usage, file list, search and upload controls](docs/screenshots/list.png)

## Features

| Feature | What you can do |
| --- | --- |
| [Cross-drive transfers](https://pengstem.github.io/NetdiskGo/en/transfer/) | Copy files and folders between Baidu Netdisk and Quark Drive in either direction without temporary files on disk. |
| [Multiple accounts](https://pengstem.github.io/NetdiskGo/en/accounts/) | Switch accounts from the profile menu. Each account has its own transfer queue. |
| [Video streaming](https://pengstem.github.io/NetdiskGo/en/streaming/) | Play videos in mpv, VLC, IINA or PotPlayer without downloading the whole file first. |
| Previews | Browse images, PDFs, Markdown and source code, listen to audio and skim video frames. |
| Uploads and downloads | Drag in folders, upload files in parts and resume interrupted multithreaded downloads. Quark also supports instant uploads for matching files. |
| Sharing | Create and manage links, detect links and access codes on the clipboard and save selected files to your drive. |
| Native GUI | Switch between list and grid views, use keyboard shortcuts and choose light or dark mode. The pure Go app draws its interface on the GPU without Electron or a WebView. |

## Installation and updates

[Download packages](https://github.com/pengstem/NetdiskGo/releases/latest) · Choose `amd64` for Intel / AMD or `arm64` for ARM.

Installation guides · [macOS](https://pengstem.github.io/NetdiskGo/en/macos/) · [Windows](https://pengstem.github.io/NetdiskGo/en/windows/) · [Linux](https://pengstem.github.io/NetdiskGo/en/linux/)

### macOS

Alternatively, drag NetdiskGo from the universal `.dmg` into Applications. The app is self-signed and has not been notarized by Apple.

```sh
brew install --cask pengstem/tap/netdiskgo
```

### Windows

Download the `.exe` and open PowerShell in its folder. For the portable version, extract the entire `.zip` before launching.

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

Install GTK 4, download the `.tar.gz` and run this in its folder.

```sh
mkdir -p NetdiskGo && tar -xzf netdiskgo-*-linux-*.tar.gz -C NetdiskGo && ./NetdiskGo/netdiskgo
```

### Updates

Use your package manager for updates if you installed through one. Other builds check on startup or via **设置 → 关于 → 检查更新**. In-app updates require a writable installation directory.

## Getting started

The interface is in Simplified Chinese. This guide includes the labels you'll see in the app.

1. **Sign in.** Choose Baidu Netdisk (百度网盘) or Quark Drive (夸克网盘). Scan the QR code with the matching mobile app or paste the site's cookies. You can also import a local Baidu session from the official Linux client or BaiduPCS-Go.
2. **Manage files.** Drag files or folders into **我的文件** to upload them. Select items to download, share, move, copy, rename, inspect or delete them. You can expand a folder search to the entire drive and restore deleted items from **回收站**.
3. **Track transfers.** Open **传输** to see uploads and downloads. Closing the window quits the app by default. To keep transfers running, enable **关闭窗口时隐藏** under **设置 → 通用**. This also enables the system tray or macOS menu bar icon. Disabling the icon restores the default behavior.

## FAQ

### Can I manage Baidu Netdisk and Quark Drive in one Linux GUI?

Yes. NetdiskGo runs on Linux with GTK 4. Both services support QR sign-in, search, uploads, downloads, sharing, saving shared files and restoring deleted items. Offline download tasks and automatic speed tests are currently available only for Baidu Netdisk.

[Linux alternatives for Baidu](https://pengstem.github.io/NetdiskGo/en/baidu-linux/) · [Quark Drive on Linux](https://pengstem.github.io/NetdiskGo/en/quark-linux/) · [Compare BaiduPCS-Go](https://pengstem.github.io/NetdiskGo/en/baidupcs-go/)

### How do I transfer files between Baidu Netdisk and Quark Drive?

1. Open **跨网盘分享** in the sidebar and add an account for the other service if prompted.
2. Check the source (**来源**) and destination (**保存到**) accounts. Use **交换方向** to reverse the direction.
3. Select files or folders and click **下一步**. Choose the destination folder, click **保存到这里**, then **添加任务**.

NetdiskGo leaves the originals in place and keeps both copies if names conflict. It downloads and uploads chunks through your computer's memory without writing temporary files to disk. This uses both your download and upload bandwidth. Keep NetdiskGo running until the transfer finishes. [Plan a 100 GB migration](https://pengstem.github.io/NetdiskGo/en/migration/)

### How do I switch between accounts?

Click your profile picture in the lower left to add an account (**添加账号**) or switch to a recent one. Choose **切换账号** to list or remove saved logins. Switching accounts stops the previous account's uploads and downloads. You can resume them when you switch back.

### How do I save files from a shared link?

Switch to an account on the service that issued the link. Open **分享 → 转存链接** or paste the share text in the file browser with `Ctrl+V` (`⌘V` on macOS). NetdiskGo also detects links and access codes when you return to the app. Choose a destination and confirm with **全部保存** for all files or **保存所选** for selected items. Under **分享**, you can also copy access codes or revoke your own links.

### Can I stream videos without downloading the entire file first?

Yes. Install **mpv** (default) or **VLC** and select the player or specify its path under **设置 → 预览**. You can also use **PotPlayer** on Windows or **IINA** on macOS. Keep NetdiskGo running while the player reads from a local URL.

For Quark Drive, NetdiskGo prefers MP4 or HLS transcodes available to your account. Quality, subtitles and audio tracks may differ from the original. It tries streaming the original only when no transcode is available. The player handles subtitles and audio tracks. If PGS subtitles disappear after seeking back in an MKV, try mpv.

### How do I preview documents and skim video frames?

Double-click a file to preview it. Zoom in on PDFs or search text with `Ctrl+F` or `⌘F`. In a wide window, use the Markdown outline to jump to headings or drag the code minimap to scroll. To skim a video, hover over its filename, click **预览视频画面** and move the pointer left or right. Format support depends on system codecs.

### Does NetdiskGo bypass speed limits? What does Quark's automatic transfer option do?

NetdiskGo doesn't guarantee speeds beyond your account's limits. Throughput depends on your plan, the drive service and your network.

Quark users on a free plan can opt into **自动快传** when downloading a single file, previewing video frames or playing a video. Change this later under **设置 → 传输**. **The feature sends the file to your Quark “Send to myself” chat (发给自己). Other devices signed in to the same account can see the record.** Resuming a download during the same session reuses the receipt. Hovering, batch downloads and folder downloads do not trigger a send. Paid accounts and accounts with unknown membership status use the standard channel.

### Can I resume an interrupted Quark upload?

NetdiskGo can reuse uploaded parts during the same sign-in session. After a restart, it requests fresh upload credentials from Quark.

### Where are my credentials stored?

NetdiskGo encrypts saved sessions in the local app data directory. On macOS, the key is stored in the same directory. Other platforms use the system credential store when available and fall back to a local key file. Keep your app data directory, cookies and sign-in QR codes private.

### Does NetdiskGo support Apple silicon and Linux ARM64?

Yes. The universal macOS build runs on Apple silicon and Intel Macs. Linux and Windows releases include both `amd64` and `arm64` builds. The Arch Linux AUR package supports x86_64 and aarch64.

### What happened to BaiduNetGo?

BaiduNetGo became NetdiskGo when Quark Drive support arrived in v0.17.0. Upgrades keep your saved logins, settings and transfer history.

- **macOS** — If Applications still shows `BaiduNetGo.app` after an update, quit the app and rename it to `NetdiskGo.app`.
- **Arch Linux** — When upgrading from `baidunetgo-bin`, accept the prompt to remove the conflicting old package. The new package keeps the `baidunetgo` command. If migrating from a manual installation, confirm that `/usr/bin/netdiskgo` starts before disabling the old updater and removing the old launcher.

## Development and contributions

NetdiskGo uses [MyGo](https://github.com/egoist/mygo) for its native UI and [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go) for Baidu access. The Quark integration draws on [GoQuark](https://github.com/ButterFuture/GoQuark). Install Go 1.27.3 or later and run these commands from the repository root.

```bash
BAIDUNETGO_FAKE=1 go run .  # Run with the demo drive, no account required
go tool mygo dev            # Live reload, connects to real services by default
go test ./...
```

[Issue reports](https://github.com/pengstem/NetdiskGo/issues) and pull requests are welcome. Include your OS, app version and steps to reproduce. Hide account details, private filenames and share links in screenshots. Use the demo drive to show UI changes.

[Development, testing and releases (Chinese)](docs/development.md) · [Changelog (Chinese)](CHANGELOG.md) · [Credits](NOTICE)

## License

NetdiskGo's own code is licensed under [Apache-2.0](LICENSE). Third-party components retain their respective licenses. See [NOTICE](NOTICE).
