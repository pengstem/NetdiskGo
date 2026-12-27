// URL, short label, title, summary, then section pairs. Order is shared by both languages.
export const zh = {
  preview: ['图片与文档预览', '从行程手记打开网盘里的幻灯片', '把笔记和演示文稿放在同一个文件夹。双击行程手记，点里面的链接就能打开 PowerPoint，不用回到文件列表查找。',
    ['在 Markdown 里链接文件', '例如，在「行程手记.md」里写 <code>[看看沿途风景](沿途风景.pptx)</code>。相对路径从笔记所在的目录开始，支持中文。文件名有空格时可用 <code>%20</code> 代替空格。找不到目标时，原笔记会保留。'],
    ['在手记里看路线图', '把 <code>![路线图](配图/路线.png)</code> 单独写成一段，就能看到网盘缩略图。图片可放在手记所在目录或子目录中。用 <code>[交通](攻略.md#交通)</code> 可直接跳到另一份文档的标题或 HTML 锚点。'],
    ['给同伴看照片', '切到网格视图，双击照片放大，按左右方向键在同一目录里翻看。按 Esc 回到相册。'],
    ['查看 Office 和 PDF', '双击 Word（DOC、DOCX）、Excel（XLS、XLSX）、PowerPoint（PPT、PPTX）或 PDF，滚动翻页，用工具栏放大细节。单个 Office 文件上限为 32 MiB，PDF 默认为 200 MiB。'],
    ['重读长文和代码', '按 Ctrl+F 或 ⌘F 查找文字。窗口足够宽时可以从 Markdown 目录跳到章节。阅读代码时，点行号左侧加书签，点顶部「行书签」跳回去。关闭预览就会清空书签。']],
  offline: ['离线下载', '把链接里的文件直接下载到网盘', '百度和夸克都支持磁力链接和 HTTP、HTTPS、FTP 直链。任务由网盘执行，保存位置是网盘里的文件夹。夸克还能先选文件。',
    ['从摄影课里挑一节', '在夸克账号下打开「离线下载 → 新建任务」，粘贴链接，选择保存目录，再点「解析链接」。如果一次列出了整套课程，点「取消全选」，再勾选想看的视频和讲义。同名文件会一起下载。'],
    ['在百度网盘新建任务', '粘贴链接并选好目录后点「开始下载」。如果拿到的是网盘分享链接和提取码，请改用「分享 → 转存链接」。'],
    ['进度和取消', '在「离线下载」查看进度。任务完成后点文件夹图标，打开保存位置。取消夸克任务会同时移除记录。下载能否完成取决于资源状态和账号额度。']],
  mcp: ['AI 智能体与 MCP', '让 Codex 或 Claude Code 帮你整理网盘', '例如，问智能体「在旅行文件夹里找到两个人的开销.xlsx，按交通、住宿和餐饮汇总，列出没有分类的支出。」它可以通过 NetdiskGo 的本机 MCP 服务访问当前百度或夸克账号。',
    ['开启前确认权限', 'MCP 默认关闭。开启后，同一系统用户下的程序可以读写整个当前网盘、分享和永久删除文件，还能上传本机文件。NetdiskGo 不会逐项确认，AI 客户端可能把内容发给远端模型。只在信任这些程序时开启。'],
    ['连接客户端', '登录网盘，打开「设置 → AI 智能体」，开启「MCP 服务」并确认警告。点开关旁的齿轮，在 Codex、Claude Code、Cursor、VS Code 或 Claude Desktop 旁点「添加」，再重启客户端。使用 Codex 需先安装 Codex CLI。'],
    ['百度要求短信验证时', '先在 NetdiskGo 窗口核对请求来源和操作。确认后发送短信，在窗口输入六位验证码，点击「验证并继续」。请勿将验证码发给智能体。'],
    ['检查操作和断开连接', '点「操作历史」旁的「查看」可核对最近五次调用。关闭 MCP 服务会断开连接，已提交的任务需单独取消。切换账号会清空历史并断开旧连接。收起到托盘时服务仍在运行。'],
    ['手动配置', '「其他客户端」提供 stdio 和本机 Streamable HTTP 配置。HTTP 配置包含临时访问令牌，请勿发给模型或提交到仓库。详见 <a href="https://github.com/pengstem/NetdiskGo/blob/main/docs/mcp.md">接入与工具说明</a>。']],
  linux: ['Linux', '在 Linux 上使用百度网盘和夸克网盘', 'NetdiskGo 提供原生桌面窗口，需要 GTK 4，支持 x86_64 和 ARM64。两个网盘都可以扫码登录、搜索、分享和传输文件。',
    ['选对架构', '在终端运行 <code>uname -m</code>。看到 x86_64 选 amd64，看到 aarch64 选 arm64。'],
    ['Debian 和 Ubuntu', '下载对应的 .deb，在下载目录运行 <code>sudo apt install ./文件名.deb</code>，把文件名替换为实际包名。'],
    ['Arch Linux', '通过 <a href="https://aur.archlinux.org/packages/netdiskgo-bin">AUR</a> 安装，运行 <code>yay -S netdiskgo-bin</code>。从 baidunetgo-bin 迁移时，确认用新包替换旧包。之后用包管理器升级。'],
    ['AppImage 免安装版', '在支持 FUSE 的系统上，下载对应架构的 AppImage，在文件属性中允许作为程序执行，双击即可启动。请放在可写目录，便于应用内更新。'],
    ['其他发行版', '安装 GTK 4，解压对应的 .tar.gz，在解压目录运行 <code>./netdiskgo</code>。要完整播放视频，另装 mpv 或 VLC。']],
  macos: ['macOS', '在 Mac 上安装 NetdiskGo', '打开苹果菜单的「关于本机」，按芯片选择 Apple silicon 或 Intel 安装包。用同一个窗口管理百度网盘与夸克网盘。',
    ['安装与更新', '从本页下载 .dmg，打开后把 NetdiskGo 拖进「应用程序」。应用使用自签名证书，未经 Apple 公证。请核对下载来源。启动后在「设置 → 关于」检查更新。'],
    ['从 BaiduNetGo 升级', '原账号、设置和传输记录会保留。如果旧的应用名称仍然显示，退出后把 BaiduNetGo.app 改为 NetdiskGo.app。'],
    ['关窗后继续下载', '在「设置 → 通用」开启「关闭窗口时隐藏」。菜单栏会出现应用图标，关闭窗口后任务继续，退出程序则停止。']],
  windows: ['Windows', '在 Windows 上安装 NetdiskGo', '选择安装版或 ZIP 便携版。Windows 电脑可用 PotPlayer、mpv 或 VLC 播放网盘视频。',
    ['确定系统类型', '在「设置 → 系统 → 系统信息」查看系统类型。Intel 或 AMD 的 64 位设备选 x64，使用 ARM 处理器的设备选 ARM64。'],
    ['安装或解压', '运行对应架构的 .exe 安装包。使用 ZIP 版时请先解压整个文件夹，再启动 NetdiskGo.exe。保留同目录下的资源文件。'],
    ['后台传输', '在「设置 → 通用」打开「关闭窗口时隐藏」，即可关窗后继续传输。要退出应用，从系统托盘菜单选择退出。']],
  transfer: ['跨网盘互传', '百度网盘和夸克网盘怎么互传？', '在自己的百度网盘和夸克网盘之间双向复制文件或文件夹。原文件会保留，目标位置遇到同名项时也会保留两份。',
    ['先连接两个网盘', '登录其中一个网盘，点侧栏「跨网盘分享」，按提示添加另一个账号。确认「来源」和「保存到」，点「交换方向」可反向复制。'],
    ['选择要复制的内容', '例如要把百度网盘的旅行相册复制到夸克，选百度作为来源，勾选相册文件夹，点「下一步」。在夸克选择目标目录，点「保存到这里」和「添加任务」。'],
    ['需要多少本地空间？', 'NetdiskGo 在内存中分片，边下边传，不创建文件副本。数据经过你的电脑，会使用本机上下行流量。传输期间请保持应用运行，并确认目标网盘空间充足。']],
  streaming: ['在线播放', '用喜欢的播放器看网盘视频', '直接从百度网盘或夸克网盘串流播放，无需等整部影片下载完成。播放器通过本机地址按需读取内容。',
    ['选择播放器', '安装 mpv 或 VLC。macOS 还可选 IINA，Windows 还可选 PotPlayer。进入「设置 → 预览」，选择播放器或指定它的路径。'],
    ['找到想看的片段', '在文件名上停留，点「预览视频画面」，左右移动鼠标浏览画面。双击视频播放，期间保持 NetdiskGo 运行。预览支持的格式取决于系统解码器。'],
    ['画质、音轨与字幕', '夸克默认优先使用最高可用画质的 MP4 或 HLS。要保留原画质、字幕和音轨，可开启「设置 → 预览 → 优先播放夸克原文件」。回看 MKV 时若 PGS 字幕消失，可切换到 mpv。']],
  accounts: ['多账号', '一个窗口，管理多个网盘账号', '保存多个百度网盘、夸克网盘账号。每个账号有自己的文件和传输队列。',
    ['添加账号', '点左下角头像 →「添加账号」，选择网盘，用对应的手机 App 扫码。也可以粘贴对应站点的 Cookie。'],
    ['切换与续传', '头像菜单会列出最近使用的账号。「切换账号」可查看全部。切换时原账号的上传下载会停止，切回后可以继续。'],
    ['退出与移除', '在头像菜单中点「退出登录」退出当前账号。在「切换账号」里点「移除」可以删去指定的本地登录记录。']],
  privacy: ['隐私说明', '登录凭据和文件会经过哪里？', 'NetdiskGo 是独立的第三方开源客户端。网盘操作需要连接对应的服务，官网不要求登录，也不收集你的网盘凭据。',
    ['AI 客户端能看到什么？', 'MCP 默认关闭。开启后访问范围包括当前账号的全部文件，客户端可能把内容发送给远端模型。关闭 MCP 服务可断开连接，只移除某个客户端配置不会关闭服务。'],
    ['本机登录记录', '登录凭据加密保存在应用数据目录。macOS 将密钥放在同一目录，其他平台优先使用系统凭据存储，不可用时也会使用本地密钥文件。请勿分享应用数据目录、Cookie 或登录二维码。'],
    ['剪贴板与分享链接', '切回应用时会识别剪贴板中对应网盘的链接和提取码。确认目标目录并点击保存才会转存。反馈问题前请遮住链接、账号和私人文件名。'],
    ['夸克自动快传', '普通用户可在「设置 → 传输」选择是否启用。快传会把文件发到夸克「发给自己」，同一账号的其他设备也能看到记录。批量下载、下载文件夹和仅悬停不会自动发送。']],
  faq: ['常见问题', '使用 NetdiskGo 的常见问题', 'NetdiskGo 原名 BaiduNetGo，从 0.17.0 起加入夸克网盘支持。程序开源，个人网盘的服务与会员权益由相应平台提供。',
    ['两个网盘支持的功能一样吗？', '百度与夸克都支持搜索、上传下载、分享转存、回收站和预览。两者都支持离线下载，登录后自动测速仅适用于百度。夸克支持秒传，同一次登录可复用已上传的分片。'],
    ['可以突破网盘限速吗？', '多线程下载和自动测速可帮助选择合适的传输参数。实际速度取决于账号权益、网盘服务和网络环境，无法保证突破限速。'],
    ['如何转存别人发来的链接？', '切换到对应网盘，打开「分享 → 转存链接」，或在文件页粘贴分享文本。选择要保存的项目和目录，再点「保存所选」或「全部保存」。'],
    ['移动或复制时怎样快速返回上级？', '点目标选择窗口顶部路径里的任意文件夹，或点「我的文件」回到根目录。路径太长时，点「…」找折叠的目录。'],
    ['怎样预览文档？', '双击 PDF、Word、Excel 或 PowerPoint 文件可翻页和缩放。支持 200 MiB 以内的 PDF 和 32 MiB 以内的 DOC、DOCX、XLS、XLSX、PPT、PPTX。文本支持 Ctrl+F 或 ⌘F 查找。窗口足够宽时，点 Markdown 目录跳转章节，或拖动代码缩略图滚动。']]
}

export const en = {
  preview: ['Photo and document previews', 'Open slides from a Markdown itinerary', 'Keep notes and presentations together on your drive. Open a note and follow a link straight to a PowerPoint file.',
    ['Link to a file', 'Write <code>[View slides](trip.pptx)</code> in a Markdown file. Relative paths start in the folder containing the note. Chinese filenames work too. Use <code>%20</code> for spaces. If the target is missing, the note stays open.'],
    ['Show a route map', 'Put <code>![Route](photos/route.png)</code> in its own paragraph to show a drive thumbnail. Keep images in the same folder as the note or a subfolder. Use <code>[Transport](guide.md#transport)</code> to jump to a heading or HTML anchor in another document.'],
    ['Browse an album', 'Switch to grid view and double-click a photo. Use the left and right arrow keys to browse the folder. Press Esc to return to the grid.'],
    ['Read Office documents and PDFs', 'Double-click a Word (DOC, DOCX), Excel (XLS, XLSX), PowerPoint (PPT, PPTX) or PDF file. Scroll through pages and zoom in from the toolbar. Office files are limited to 32 MiB each. PDFs default to 200 MiB.'],
    ['Find your place in text and code', 'Press Ctrl+F or ⌘F to search text. Wide windows show a Markdown outline. Click beside a line number to set a temporary code bookmark and open 行书签 to jump back. Bookmarks clear when you close the preview.']],
  offline: ['Cloud downloads', 'Download files directly to your drive', 'Both Baidu and Quark accept magnet links and direct HTTP, HTTPS or FTP URLs. The provider downloads the files into a folder on your drive. Quark also lets you pick individual files.',
    ['Pick one photography lesson', 'On Quark, open 离线下载 → 新建任务, paste a link, choose a drive folder and click 解析链接. Click 取消全选 to clear the selection, then pick a video and its handout. Files with identical names download together.'],
    ['Start a task on Baidu', 'Paste the link, choose a folder and click 开始下载. For a drive share link with an access code, use 分享 → 转存链接 instead.'],
    ['Track or cancel a download', 'Check progress under 离线下载 and use the folder icon to locate completed downloads. Cancelling a Quark task also removes its record. Completion depends on availability and account quotas.']],
  mcp: ['AI agents and MCP', 'Connect Codex or Claude Code to your drive', 'Try asking an agent to find the travel budget spreadsheet, total transport, lodging and meals, and flag uncategorized expenses. The local MCP service connects it to the active Baidu or Quark account.',
    ['Review access before enabling MCP', 'MCP is off by default. Once enabled, programs running as your OS user can read and write the entire active drive, share or permanently delete files and upload local files. NetdiskGo does not prompt for each action. AI clients may send content to remote models. Enable only for trusted software.'],
    ['Connect a client', 'Sign in, open 设置 → AI 智能体, switch on MCP 服务 and confirm the warning. Click the gear, then 添加 next to Codex, Claude Code, Cursor, VS Code or Claude Desktop. Restart the client. Codex requires the Codex CLI.'],
    ['When Baidu requests SMS verification', 'Check the source and action in NetdiskGo. Request the text message, enter the six digits in the app and click 验证并继续. Never share the code with an agent.'],
    ['Check activity and disconnect', 'Click 查看 beside 操作历史 to see the last five calls. Turning MCP off disconnects clients. Cancel queued tasks separately. Switching accounts clears history and disconnects old sessions. Hiding the app in the tray leaves the service running.'],
    ['Manual setup', '其他客户端 offers stdio and local Streamable HTTP configurations. The HTTP configuration includes a temporary access token. Keep it out of model prompts and repositories. See the <a href="https://github.com/pengstem/NetdiskGo/blob/main/docs/mcp.md">MCP reference (Chinese)</a>.']],
  linux: ['Linux', 'Baidu Netdisk and Quark Drive on Linux', 'Use one native desktop client for both services. NetdiskGo runs on x86_64 and ARM64 with GTK 4. The app interface is in Simplified Chinese.',
    ['Find your architecture', 'Run <code>uname -m</code>. Choose amd64 for x86_64 or arm64 for aarch64.'],
    ['Debian and Ubuntu', 'Download the .deb. In the download directory run <code>sudo apt install ./filename.deb</code> with the actual filename.'],
    ['Arch Linux', 'Install <a href="https://aur.archlinux.org/packages/netdiskgo-bin">netdiskgo-bin</a> with <code>yay -S netdiskgo-bin</code>. Accept the replacement of baidunetgo-bin if prompted. Use your package manager for updates.'],
    ['Portable AppImage', 'On systems with FUSE, download the AppImage for your architecture. Allow execution in its file properties and double-click to run. Keep it in a writable folder for in-app updates.'],
    ['Other distributions', 'Install GTK 4, extract the .tar.gz and run <code>./netdiskgo</code> in the extracted directory. Install mpv or VLC for full video playback.']],
  macos: ['macOS', 'Install NetdiskGo on a Mac', 'Check About This Mac to choose Apple silicon or Intel. Manage Baidu Netdisk and Quark Drive in the same window.',
    ['Install and update', 'Open the .dmg and drag NetdiskGo into Applications. The app is self-signed and has not been notarized by Apple. Check the source of your download. Check for updates under 设置 → 关于.'],
    ['Upgrading from BaiduNetGo', 'Saved sessions, settings and transfers carry over. If you still see the old name, quit and rename BaiduNetGo.app to NetdiskGo.app.'],
    ['Keep downloading', 'Enable 关闭窗口时隐藏 under 设置 → 通用. Closing the window keeps the app in the menu bar. Quitting stops transfers.']],
  windows: ['Windows', 'Install NetdiskGo on Windows', 'Choose an installer or a portable ZIP. Use PotPlayer, mpv or VLC for video playback.',
    ['Find your system type', 'Open Settings → System → About. Select x64 on a 64-bit Intel or AMD PC and ARM64 on an ARM PC.'],
    ['Install or extract', 'Run the .exe installer or extract the entire ZIP before launching NetdiskGo.exe. Keep its resource files together.'],
    ['Keep transferring in the background', 'Enable 关闭窗口时隐藏 in 设置 → 通用. Use the system tray menu to quit the app.']],
  transfer: ['Cross-drive transfers', 'Copy between Baidu Netdisk and Quark Drive', 'Transfer files and folders in either direction between your accounts. Originals stay in place and both copies survive a name conflict.',
    ['Connect both accounts', 'Sign in to one service and open 跨网盘分享 in the sidebar. Add the other account. Check the source (来源) and destination (保存到). Click 交换方向 to reverse them.'],
    ['Choose what to copy', 'To send an album to Quark, choose Baidu as the source. Select the album folder and click 下一步. Pick the Quark folder, then click 保存到这里 and 添加任务.'],
    ['How much disk space do I need?', 'Chunks pass through memory without a temporary copy on disk. This uses both download and upload bandwidth. Keep the app running and check your destination quota.']],
  streaming: ['Video playback', 'Stream video in your favorite player', 'Watch videos from Baidu Netdisk and Quark Drive before the full file downloads. The player reads from a local address on demand.',
    ['Choose a player', 'Install mpv or VLC. You can also use IINA on macOS or PotPlayer on Windows. Select the player or set its path under 设置 → 预览.'],
    ['Find a scene', 'Hover over a filename, click 预览视频画面 and move sideways to skim frames. Preview formats depend on system codecs. Double-click to play and keep NetdiskGo running.'],
    ['Quality, tracks and subtitles', 'Quark prefers the highest available MP4 or HLS quality. Enable 设置 → 预览 → 优先播放夸克原文件 to keep the original quality, audio tracks and subtitles. Try mpv if PGS subtitles disappear after seeking back in an MKV.']],
  accounts: ['Multiple accounts', 'All your accounts in one window', 'Save multiple Baidu Netdisk and Quark Drive accounts. Each has its own files and transfer queue.',
    ['Add an account', 'Click the profile picture at bottom left, then 添加账号. Choose the service and scan the code with its mobile app or paste cookies from the matching site.'],
    ['Switch and resume', 'Choose a recent account in the profile menu or open 切换账号 for all saved accounts. Switching stops active uploads and downloads. Switch back to resume.'],
    ['Sign out', 'Click 退出登录 to sign out of the current account. Use 移除 under 切换账号 to remove a saved login.']],
  privacy: ['Privacy', 'Where do credentials and files go?', 'NetdiskGo is an independent open-source client. Drive operations connect to the respective service. This website does not request or collect your drive credentials.',
    ['What can AI clients see?', 'MCP is off by default. Enabling it grants access to the entire active account. Clients may send content to remote models. Switch MCP off to disconnect clients. Removing one configuration leaves the service running.'],
    ['Saved sessions', 'The app encrypts sessions locally. macOS stores the key in the same directory. Other platforms prefer the system credential store and fall back to a local key file. Keep the data folder, cookies and sign-in QR codes private.'],
    ['Clipboard and links', 'When you return to the app, it detects matching links and codes on the clipboard. Saving requires confirmation. Hide links, accounts and filenames before sharing screenshots.'],
    ['Quark automatic transfers', 'Free accounts can opt in under 设置 → 传输. 自动快传 sends files to your own Quark chat, visible on other devices using the account. Hovering, batch downloads and folder downloads do not trigger a send.']],
  faq: ['FAQ', 'Common questions', 'BaiduNetGo became NetdiskGo when Quark Drive support arrived in 0.17.0. The client is open source. Each service manages its own memberships and quotas.',
    ['Do both services have the same features?', 'Both support search, uploads, downloads, sharing, previews and restoring deleted files. Both support cloud downloads. Only Baidu runs automatic speed tests at sign-in. Quark supports instant uploads and reusing uploaded parts within a session.'],
    ['Does it bypass speed limits?', 'Multiple connections and speed tests help tune transfers. Your plan, connection and service still determine actual speed.'],
    ['How do I save a shared file?', 'Switch to the matching account. Open 分享 → 转存链接 or paste the link in the file browser. Choose the files and destination, then click 保存所选 or 全部保存.'],
    ['How do I go up several folders when moving or copying?', 'Click any folder in the destination path or click 我的文件 to return to the root. Open … to see hidden path segments.'],
    ['How do I read documents?', 'Double-click a PDF (up to 200 MiB) or a Word, Excel or PowerPoint file (DOC, DOCX, XLS, XLSX, PPT or PPTX up to 32 MiB) to scroll and zoom. Search text with Ctrl+F or ⌘F. In a wide window, use the Markdown outline or code minimap to navigate.']]
}

const bench = '<a href="https://github.com/pengstem/NetdiskGo/tree/main/docs/relay-bench">go run ./docs/relay-bench</a>'
zh.transfer.push(['分片传输实测', 'NetdiskGo 0.18.0 的本地模拟测试中，64 MiB 和 512 MiB 文件的累计 Go 内存分配中位数分别为 8.05 和 8.39 MiB，处理吞吐量中位数分别为 555.8 和 553.2 MiB/s。这里测量的是分片复制和校验，不含网络，也不代表应用峰值内存或网盘速度。'],
  ['复现条件', 'Linux x86_64，Ryzen 9 7945HX，Go 1.27.5。用内存模拟两端，每片 4 MiB，预热一次后各运行五次。在仓库根目录运行 '+bench+'。'])
en.transfer.push(['Relay measurements', 'In a local simulation on NetdiskGo 0.18.0, median cumulative Go allocations were 8.05 MiB for a 64 MiB file and 8.39 MiB for a 512 MiB file. Median processing rates were 555.8 and 553.2 MiB/s respectively. These figures measure chunk copying and verification in memory. They exclude networking and do not measure peak app memory or drive speeds.'],
  ['Reproduce the run', 'Linux x86_64, Ryzen 9 7945HX, Go 1.27.5. In-memory endpoints, 4 MiB chunks, one warmup plus five runs per size. From the repository root run '+bench+'.'])

zh.macos.splice(5, 0, ['使用 Homebrew 安装', '在终端运行 <code>brew install --cask pengstem/tap/netdiskgo</code>。这是项目维护的 <a href="https://github.com/pengstem/homebrew-tap">Homebrew Tap</a>，自动选择对应芯片的安装包。之后运行 <code>brew upgrade --cask netdiskgo</code> 升级。'])
en.macos.splice(5, 0, ['Install with Homebrew', 'Run <code>brew install --cask pengstem/tap/netdiskgo</code>. The <a href="https://github.com/pengstem/homebrew-tap">project tap</a> selects the disk image for your Mac. Update with <code>brew upgrade --cask netdiskgo</code>.'])

zh.faq[3] = ['百度网盘和夸克网盘有哪些功能差异？', '两个网盘都支持多账号、文件搜索、分片上传、断点下载、预览、转存和回收站。以下为 NetdiskGo 客户端内的功能对比。', [
  ['功能','百度网盘','夸克网盘'],
  ['登录','扫码、Cookie 或导入已有登录','扫码或 Cookie'],
  ['AI 智能体','通过 MCP 连接','通过 MCP 连接'],
  ['离线下载','支持','支持，解析后可勾选文件'],
  ['测速','自动或手动测速','在「设置 → 传输」手动测下载速度'],
  ['视频播放','原文件串流','默认优先 MP4 或 HLS，可选优先原文件'],
  ['跨盘复制','可复制到夸克网盘','可复制到百度网盘']
]]
en.faq[3] = ['How do Baidu Netdisk and Quark Drive compare?', 'Both support multiple accounts, search, multipart uploads, resumable downloads, previews, saving shared files and restoring deleted items. Here is how they work in NetdiskGo.', [
  ['Feature','Baidu Netdisk','Quark Drive'],
  ['Sign-in','QR, cookies or session import','QR or cookies'],
  ['AI agents','Via MCP','Via MCP'],
  ['Cloud downloads','Supported','Supported with file selection'],
  ['Speed tests','Automatic or manual','Manual download test under 设置 → 传输'],
  ['Video','Streams the original','MP4 or HLS by default, with an option to prefer the original'],
  ['Copy folders','To Quark Drive','To Baidu Netdisk']
]]

zh.linux.splice(3,0,['哪种 Linux 客户端适合我？','日常整理文件时，先看你需要的操作和运行环境。两边的文件要互传时，给每个网盘各登录一个账号。',[
  ['需求','选择','要准备什么'],
  ['同时浏览百度和夸克','NetdiskGo','GTK 4 桌面和手机扫码'],
  ['终端处理百度网盘文件','BaiduPCS-Go','命令行登录'],
  ['偶尔打开分享链接','对应网盘的网页','浏览器及链接所需的提取码']
]])
en.linux.splice(3,0,['Which Linux client should I use?', 'Start with the task and the environment. To copy across services, sign in to one account on each drive.',[
  ['Task','Option','Requirements'],
  ['Browse both services','NetdiskGo','GTK 4 desktop and mobile sign-in'],
  ['Manage Baidu files in a terminal','BaiduPCS-Go','CLI sign-in'],
  ['Open the occasional share','Provider website','Browser and any required access code']
]])
zh.streaming[1]='如何用 mpv 或 VLC 播放百度和夸克网盘视频？'
en.streaming[1]='Stream Baidu Netdisk and Quark Drive videos in mpv or VLC'
zh.streaming.splice(4,0,['找不到播放器怎么办？','在「设置 → 预览 → 外部播放器」选择 mpv 或 VLC。在下一行点「选择…」指定可执行文件。Linux 可以先运行 <code>command -v mpv</code> 或 <code>command -v vlc</code> 查找路径。两种播放器的路径分别保存，点「自动查找」可恢复自动检测。'])
en.streaming.splice(4,0,['What if the player is missing?', 'Select mpv or VLC under 设置 → 预览 → 外部播放器. Click 选择… on the next row to locate the executable. On Linux run <code>command -v mpv</code> or <code>command -v vlc</code> to find it. Each player keeps its own path. Click 自动查找 to restore automatic detection.'])
