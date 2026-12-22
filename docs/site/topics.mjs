// One topic per task. Keep equivalent Chinese and English URLs paired.
const pcs = '<a href="https://github.com/qjfoidnh/BaiduPCS-Go">BaiduPCS-Go</a>'
export const zh = {
  'baidu-linux': ['百度网盘 Linux 替代方案', '百度网盘 Linux 客户端有哪些开源替代方案？',
    '想用鼠标整理文件、预览 PDF，或把百度网盘里的目录复制到夸克，可以用 NetdiskGo。想在没有桌面的服务器上列出百度网盘目录，可以用 BaiduPCS-Go。',
    ['先选日常工作方式', '例如，想从一批讲义中挑出两份分享给同学，可以先在 NetdiskGo 打开 PDF 确认版本，再选中文件创建分享。需要把目录清单交给脚本处理时，命令行更方便。', [
      ['场景','建议工具','使用前确认'],
      ['桌面浏览、分享与预览','NetdiskGo','Linux 桌面有 GTK 4'],
      ['终端列目录、批量下载','BaiduPCS-Go','能在终端完成登录'],
      ['两种网盘之间复制','NetdiskGo','两个账号可用，目标空间充足']
    ]],
    ['从官方 Linux 客户端切换', '按发行版安装 NetdiskGo。首次启动时，如果本机有可读取的百度网盘登录记录，程序会尝试沿用。先核对头像菜单里的账号和容量。没有可用记录时，选择百度网盘并用手机扫码。'],
    ['先用一个小文件验证', '在「我的文件」中搜索一份熟悉的文档，双击预览，下载到新目录并打开。原客户端尚未完成的任务请在原客户端处理，避免两个程序同时写入同一个文件。'],
    ['哪些情况适合保留官方客户端？', '如果工作流程依赖某项官方专有功能，先在 NetdiskGo 中试用并核实结果。第三方客户端仍受账号权限和服务端限制，换客户端不能保证提高下载速度。']],
  'quark-linux': ['Linux 使用夸克网盘', '如何在 Linux 上使用夸克网盘？',
    '用 NetdiskGo 在 Linux 桌面登录夸克网盘，保存分享链接、上传文件夹，或用 mpv 和 VLC 看视频。只用夸克时，一个夸克账号就够了。',
    ['安装后选对网盘', 'Ubuntu 和 Debian 用户选择对应架构的 DEB，Arch 用户可用 AUR 包。启动后选择「夸克网盘」，用夸克手机端扫码。已登录百度时，从左下角头像选「添加账号」。'],
    ['把分享保存到自己的目录', '复制夸克分享链接和提取码，回到「我的文件」按 Ctrl+V。先核对分享者和目录，再勾选文件、选择目标文件夹并点「保存所选」。转存完成后在目标目录打开文件。'],
    ['一次传一个文件夹', '把文件夹拖进目标目录，在「传输」查看进度。遇到空间不足时，先检查夸克账号的剩余容量。需要离线使用时，选中文件下载到本机。'],
    ['为什么视频和原文件不同？', '播放器优先读取账号可用的转码版本。遇到缺少音轨、字幕或画质变化，下载原文件后对比。若启用了「自动快传」，也请留意「发给自己」中的记录。']],
  migration: ['大文件夹迁移', '百度和夸克之间怎么搬运 100 GB 文件？',
    '在 NetdiskGo 里按文件夹分批复制。数据会经过电脑的内存和网络，无需给整批文件预留 100 GB 本地空间。源文件保留，完成后再核对目标目录。',
    ['第一步，估算时间和空间', '以 100 GB（十进制）为例，按持续有效上传速度计算，假设下载更快、全部内容都需要传输。预留额外时间给小文件、网络波动和服务限速。',[
      ['有效上传速度','理论最短用时','本机网络流量'],
      ['2 MB/s','约 13 小时 53 分','约 100 GB 下载和 100 GB 上传'],
      ['10 MB/s','约 2 小时 47 分','约 100 GB 下载和 100 GB 上传']
    ]],
    ['第二步，试传一小批', '确认目标账号可用容量和单文件限制。打开「跨网盘分享」，确认来源账号，先挑一个包含子目录和大文件的样本，点「下一步」，选择空的目标文件夹，再点「保存到这里」和「添加任务」。'],
    ['第三步，按目录排队', '试传成功后，按年份或项目逐批添加任务。接上电源、避免休眠并保持 NetdiskGo 运行。跨盘任务和普通下载的恢复方式不同，退出前先等当前批次完成。'],
    ['第四步，核对再补传', '对照两边的目录、文件数量和大小，抽查几份文档和视频。中断后只补缺少的项目。同名项会保留两份，重复提交整批可能占用额外空间。']],
  'baidupcs-go': ['与 BaiduPCS-Go 对比', 'NetdiskGo 和 BaiduPCS-Go 有什么区别？',
    'NetdiskGo 提供百度网盘与夸克网盘的图形界面，BaiduPCS-Go 提供百度网盘命令行。两者可以在同一台电脑上分工使用。',
    ['同一件事，两种操作', '以查找下载目录里的文件为例。NetdiskGo 可以直接点开文件夹、切换视图并预览。已登录的 '+pcs+' 用户可在终端运行 <code>BaiduPCS-Go ls /</code> 查看根目录。',[
      ['需求','NetdiskGo','BaiduPCS-Go'],
      ['浏览目录','列表、网格、缩略图','终端列出路径'],
      ['使用环境','macOS、Windows、Linux 桌面','终端或脚本'],
      ['百度与夸克互传','跨网盘分享','面向百度网盘']
    ]],
    ['已有的登录能沿用吗？', 'NetdiskGo 在找不到可用的本机登录时，会尝试读取百度官方 Linux 客户端和 BaiduPCS-Go 的当前账号。存在多个账号时，先核对当前身份，必要时在头像菜单添加正确的账号。'],
    ['开发者关心的区别', 'NetdiskGo 调用 BaiduPCS-Go 的 Go 库来处理部分百度网盘操作，界面和任务队列由 NetdiskGo 自己管理。安装桌面版无需另外安装命令行程序。']]
}

export const en = {
  'baidu-linux': ['Baidu on Linux', 'Open-source alternatives to Baidu Netdisk on Linux',
    'Use NetdiskGo to organize files visually, preview PDFs or copy a folder to Quark Drive. For a server without a desktop, BaiduPCS-Go can list your Baidu files in a terminal.',
    ['Choose by task', 'To share two handouts from a folder of similar PDFs, preview them in NetdiskGo before creating the share. A command-line client is useful when a script needs a directory listing.', [
      ['Task','Tool','Requirements'],
      ['Browse, preview and share','NetdiskGo','Linux desktop with GTK 4'],
      ['List files or batch download in a terminal','BaiduPCS-Go','Command-line sign-in'],
      ['Copy between services','NetdiskGo','Two accounts and enough space at the destination']
    ]],
    ['Switch from the official Linux client', 'Install NetdiskGo for your distribution. On first launch, it tries to reuse a readable local Baidu login. Check the account and available space in the profile menu. If no session is available, choose 百度网盘 and scan the QR code.'],
    ['Verify with one file', 'Search for a familiar document in 我的文件, preview it and download it to a fresh directory. Finish any pending jobs in the original client so the two programs never write to the same local file at once.'],
    ['When to keep the official client', 'If your workflow depends on a feature specific to the official app, verify the result in NetdiskGo before switching. Account limits still apply and switching clients cannot guarantee faster downloads.']],
  'quark-linux': ['Quark on Linux', 'How to use Quark Drive on Linux',
    'Sign in to Quark Drive with NetdiskGo on Linux to save shared files, upload folders or stream video in mpv and VLC. You can use Quark on its own.',
    ['Choose your service', 'On Ubuntu or Debian, use the DEB for your architecture. Arch users can install the AUR package. Select 夸克网盘 and scan the code with the Quark mobile app. Already signed in to Baidu? Open the profile menu and choose 添加账号.'],
    ['Save a shared file', 'Copy the Quark link and access code. Press Ctrl+V in 我的文件, check the owner and folder, select the files and destination, then click 保存所选. Open the saved file in its new location.'],
    ['Upload a folder', 'Drag a folder into the target directory and check progress in 传输. Check your Quark storage quota if an upload runs out of space. Download individual files to work offline.'],
    ['Why does playback look different?', 'Playback favors a transcode available to your account. Compare it with a downloaded original if audio tracks, subtitles or picture quality differ. If you enabled 自动快传, check your own Quark chat for transfer records.']],
  migration: ['Large migrations', 'How to copy 100 GB between Baidu Netdisk and Quark Drive',
    'Copy folders in batches with NetdiskGo. Data passes through your computer over the network in small chunks held in memory. You can leave the originals in place and verify the destination without reserving 100 GB of disk space.',
    ['1. Budget for time and traffic', 'These estimates use decimal GB and sustained upload rates, assuming a faster download and a full transfer. Allow extra time for small files, network changes and service limits.',[
      ['Upload rate','Minimum time','Computer traffic'],
      ['2 MB/s','About 13 h 53 min','100 GB down and 100 GB up'],
      ['10 MB/s','About 2 h 47 min','100 GB down and 100 GB up']
    ]],
    ['2. Try a small batch', 'Check the destination quota and per-file limit. In 跨网盘分享, confirm the source account and choose a sample with a subfolder and a large file. Click 下一步, pick an empty destination, then click 保存到这里 and 添加任务.'],
    ['3. Queue by folder', 'After checking the sample, add one year or project at a time. Keep the computer awake, plugged in and running NetdiskGo. Cross-drive jobs have different recovery behavior from downloads. Let the batch finish before quitting.'],
    ['4. Verify before retrying', 'Compare folders, file counts and sizes. Open a few documents and videos. After an interruption, copy only missing items. Both copies survive a name conflict, so repeating a batch can consume extra storage.']],
  'baidupcs-go': ['BaiduPCS-Go comparison', 'NetdiskGo and BaiduPCS-Go compared',
    'NetdiskGo is a desktop interface for Baidu Netdisk and Quark Drive. BaiduPCS-Go is a command-line client for Baidu Netdisk. You can use both on the same computer.',
    ['Browse the same directory', 'Open a folder in NetdiskGo to switch views and preview files. If you have signed in with '+pcs+', run <code>BaiduPCS-Go ls /</code> in a terminal to list your root directory.',[
      ['Task','NetdiskGo','BaiduPCS-Go'],
      ['Browse files','List, grid and thumbnails','List paths in a terminal'],
      ['Where it runs','macOS, Windows or Linux desktop','Terminal or scripts'],
      ['Copy between providers','跨网盘分享','Designed for Baidu Netdisk']
    ]],
    ['Reuse an existing login', 'When no saved session is available, NetdiskGo can try the official Linux client and the active BaiduPCS-Go account. Check the account in the profile menu and add the right one if needed.'],
    ['How the projects fit together', 'NetdiskGo imports Go packages from BaiduPCS-Go for some Baidu operations and manages its own interface and transfer queue. You can install the desktop app without installing the CLI.']]
}
