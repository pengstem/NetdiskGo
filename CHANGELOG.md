# 更新日志

## Unreleased

<!-- 写在这里的内容会成为下一个版本的更新说明；留空则按提交记录自动生成。 -->

## [0.25.0] - 2026-12-30

### 新增

- 可在登录页添加 WebDAV 只读连接，浏览文件夹、预览图片和文档、播放媒体、下载文件。连接信息加密保存在本机，默认使用 HTTPS。
- 服务器不支持分段读取时，下载和小文件预览会自动改用顺序读取。无法拖动播放的媒体可下载后打开。

## [0.24.11] - 2026-12-30

### 改进

- 「设置 → 传输」始终显示同时传输的文件数和上传、下载连接数。开启「自动优化传输」时，鼠标悬停在这些选项上会提示如何切换到手动调整。

## [0.24.10] - 2026-12-30

### 修复

- 在 Markdown 预览中再次按 Ctrl+F（macOS 为 ⌘F）或点击「页内查找」，焦点会回到查找框并选中原关键词。正文中的 `$HOME/$USER` 等路径也能正常显示。

### 改进

- 优化长传输队列的进度刷新。窗口隐藏时继续传输并保留速度记录，重新显示时一次更新任务列表。
- 窗口隐藏时暂停文件夹和离线任务的定时查询以及音频进度显示，播放不受影响。隐藏 30 秒后释放未在使用的内存缩略图，保留磁盘缓存。
- 升级至 MyGo 1.0.0-beta.19。系统报告窗口长时间不可见时，Linux 和 Windows 可释放部分显存。更新后的首次启动若在界面初始化期间异常退出，下次启动也能回滚到上一版本。

## [0.24.9] - 2026-12-29

### 改进

- 「新建文件夹」固定在文件区右下角，也可右键点击文件、文件夹或空白处，在当前目录新建文件夹。上传按钮保留在顶部工具栏，列表和网格末尾不再显示操作按钮。

## [0.24.8] - 2026-12-29

### 修复

- 离线任务自动刷新、取消分享或还原文件时，列表保留滚动位置。
- 修复传输刚开始时系统图标上没有进度条，以及进度不足 1% 时停止任务后进度条残留的问题。
- 修复 Linux 和 Windows 网格视图按偏大的字号测量文件名，导致部分长文件名过早换行或省略的问题。

### 改进

- 在分享转存、跨网盘传输和夸克离线下载中选择文件时，可以按住鼠标拖选多项，拖到列表边缘可继续滚动。
- 浏览大文件夹时减少重复排版和文件名缓存占用。传输队列只更新进度时复用任务行，侧栏、工具栏和托盘共用同一份任务统计。
- 升级至 MyGo 1.0.0-beta.18，改进 Linux 托盘和输入法焦点恢复、macOS 高刷新率外接屏显示、Windows 读屏提示和文本预览查找。读屏软件还能读取网格选中状态、网盘用量和加载进度。

## [0.24.7] - 2026-12-28

### 修复

- 修复「传输 → 进行中」只能逐条取消任务的问题。现在可像文件列表一样拖选、按 Shift 连选或全选，通过工具栏或右键菜单批量暂停、继续和取消。取消时会保留已完成和新加入的任务。

### 改进

- 「进行中」每项传输占一行，交替显示底色。进度、已传与总大小、速度、剩余时间或状态分列显示，表头与数据居中对齐，方便比较多项任务。

## [0.24.6] - 2026-12-27

### 修复

- 修复点击 Markdown 跨文件链接时丢失章节位置的问题。现在可以直接跳到标题或 HTML 锚点。

### 改进

- Markdown 预览可显示单独成段的网盘配图，复用文件列表的缩略图缓存，不自动加载外部图片。
- 按显示尺寸缩小过大的缩略图和头像，限制缩略图缓存的像素总量，减少浏览大量图片时的内存占用。
- 升级至 MyGo 1.0.0-beta.17，优化长列表刷新，提高浅色和深色模式下菜单高亮文字的对比度。拖选长文件名时，输入框会随指针自动滚动。
- 在 macOS 和 Windows 上，从「下载」按钮向任意方向拖出文件时，更容易触发拖放。

## [0.24.5] - 2026-12-27

### 修复

- 修复窗口较窄时传输进度、速度和剩余时间挤在文件名旁，数字与单位分行的问题。
- 修复预览文本时点击「页内查找」后无法直接输入关键词的问题。

### 改进

- TXT 默认用阅读视图打开，可切到带行号的源文本。Markdown 和 TXT 正文居中显示，长行更容易读，宽表格和长代码块可利用两侧空白。
- 长文件名和路径优先保留开头与末尾，悬停可查看完整内容。网格视图换行时尽量保留完整的版本号、剧集编号和表情符号。
- 调整设置说明、侧栏、图表和弹窗的字号、间距与对比度，统一日期和数字的排版。

## [0.24.4] - 2026-12-27

### 改进

- 移动或复制文件时，点击顶部路径即可跳到「我的文件」或任意上级文件夹。路径过长时，点「…」可选择折叠的中间目录。

## [0.24.3] - 2026-12-27

### 修复

- 修复进入文件夹或返回上级目录时，右上角工具栏短暂收起又展开、出现跳动和闪烁的问题。

## [0.24.2] - 2026-12-27

### 改进

- 将 MCP 服务开关旁的「配置客户端」改为齿轮按钮，鼠标悬停时显示用途。

## [0.24.1] - 2026-12-27

### 改进

- 「设置 → AI 智能体」只保留 MCP 服务和操作历史。点击开关旁的「配置客户端」可添加或移除客户端。关闭服务后仍可查看当前账号最近五次操作，切换账号、退出登录或退出应用后清空。

## [0.24.0] - 2026-12-27

### 新增

- 夸克网盘支持离线下载。粘贴磁力链接或直链，选择保存目录和要下载的文件，即可在「离线下载」查看进度。取消夸克任务会同时移除记录。
- MCP 支持解析夸克离线链接、按文件名提交任务、查询进度和管理任务。
- 百度网盘要求短信验证时，可在 NetdiskGo 窗口发送并输入验证码，验证通过后继续原操作。由 MCP 发起的请求会标明来源，智能体只能查询是否正在验证。

### 修复

- 修复夸克网盘刚完成上传、转存或文件操作后，刷新目录仍显示旧内容、找不到新文件或无法重命名副本的问题。

### 改进

- 在「设置 → AI 智能体」中安装或修复 Codex 配置时，自动补全工具超时设置，并在 Linux 上传递启动桌面应用所需的环境变量。保留自定义超时和已有环境变量。

## [0.23.0] - 2026-12-27

### 新增

- 在「设置 → AI 智能体」中开启 MCP 服务，连接 Codex、Claude Code、Cursor、VS Code 或 Claude Desktop，直接浏览、读写、传输和分享当前百度或夸克网盘的文件。支持 stdio 和本机 Streamable HTTP，设置中可查看连接和最近操作。
- MCP 默认关闭。确认开启后，智能体可以上传本机文件、修改网盘内容和永久删除文件，NetdiskGo 不再逐次确认。关闭服务或切换账号会断开原有连接。

## [0.22.3] - 2026-12-27

### 改进

- 在 Markdown 预览中点击相对链接即可打开网盘文件，支持中文和带空格的路径。找不到文件时会提示并保留当前文档。

## [0.22.2] - 2026-12-26

### 修复

- 修复部分 MP3 文件在预览时丢帧或导致应用崩溃的问题。
- 修正百度网盘获取登录令牌时的应用 ID 格式，避免客户端副本共用文件列表缓存。

### 改进

- 更新文档预览组件，改进公式排版和图像遮罩渲染，减少文件类型识别的内存占用。
- 更新 Go 工具链和打包依赖，纳入网络请求和压缩处理相关的安全修复。

## [0.22.1] - 2026-12-26

### 改进

- 启用折纸 N 图标，统一应用图标、登录和切换账号页面、系统托盘及 macOS 菜单栏的标识。

## [0.22.0] - 2026-12-26

### 新增

- 双击即可预览 Word（DOC、DOCX）、Excel（XLS、XLSX）和 PowerPoint（PPT、PPTX）文档，支持翻页和缩放。单个 Office 文件最大支持 32 MiB。

### 改进

- PDF 改用 Ivy 在内存中渲染，减少首次打开时的等待。
- 移除列表和网格中上传、删除与覆盖文件的粒子动画，保留上传进度和删除撤销。
- 精简百度网盘客户端依赖，正式构建排除模拟网盘、截图和自检工具。

## [0.21.1] - 2026-12-25

### 改进

- 压缩内置 PDF 预览引擎，减少安装后的磁盘占用。预览 PDF 仍无需另行下载组件。

## [0.21.0] - 2026-12-25

### 新增

- 系统托盘和 macOS 菜单栏可查看未完成任务数和当前速度，直接打开传输页、全部暂停或全部开始。
- macOS 和支持操作按钮的 Linux 桌面可从传输完成通知定位文件，或直接查看「传输 → 已完成」。
- 在 macOS 和 Windows 上，可把选中栏或预览页的「下载」按钮拖到本地文件夹，保存一个或多个普通文件。拖出保存共用下载限速，不支持断点续传。
- 代码预览支持临时行书签。点行号左侧添加或移除书签，点顶部书签按钮跳转。关闭预览时清空。

### 改进

- 升级至 MyGo 1.0.0-beta.16。代码预览会标出零宽空格等不可见字符，Markdown 脚注可跳回引用位置。改善列表滚动、键盘操作和界面绘制。

## [0.20.1] - 2026-12-25

### 改进

- 夸克网盘的头像菜单与百度网盘保持一致，移除会员等级和到期时间。到期时间仍可在「设置 → 账户」查看。

## [0.20.0] - 2026-12-25

### 新增

- 夸克网盘可在「设置 → 传输」手动测速，按账号和会员等级选择下载连接数、分块大小和同时下载的文件数。测速可取消，不触发快传。
- 「设置 → 预览」可选优先播放夸克原文件，保留原画质、字幕和音轨。原文件直连不可用时会尝试转码。

### 修复

- 修复部分夸克视频已有高清 MP4 却播放低清版本的问题。HLS 分段链接过期时会尝试续签。
- 夸克下载和预览会检查服务器返回的分块范围，避免错位写入或读取。

### 改进

- 头像菜单和「设置 → 账户」显示夸克会员到期日期和时间，回到应用或打开设置时会刷新会员状态与容量。
- 夸克会员播放视频时先读取小块，再用大块连续缓冲。
- 减少夸克目录并发加载和跨页搜索时重复查询文件夹路径的请求。

## [0.19.3] - 2026-12-25

### 修复

- 文件无法预览时，点击下载会直接进入「传输」查看进度。下载完成后自动切到「已完成」，方便打开文件或查看保存位置。中途离开传输页或手动切换标签后，界面会保持你的选择。

## [0.19.2] - 2026-12-25

### 修复

- 修复夸克网盘下载时多个分块共用一条 HTTP/2 连接，调高「每个文件的连接数」后实际连接数仍可能不变的问题。

## [0.19.1] - 2026-12-24

### 改进

- macOS 分别提供 Apple 芯片和 Intel 芯片的 DMG 安装包。可在苹果菜单的「关于本机」中查看芯片型号。

## [0.19.0] - 2026-12-23

### 新增

- macOS 和 Windows 支持系统分享。创建链接后或在「分享」页，可将链接和提取码一起发送给其他应用。也可在「传输 → 已完成」中分享下载好的本地文件。
- Linux 新增 x86_64 和 ARM64 两种 AppImage 免安装包，支持应用内更新。

### 修复

- 修复 Markdown 文内链接无法跳到对应标题的问题，限制预览中的外部链接只能打开网页和邮件地址。
- 修复连续缩放 PDF 时阅读位置偏移、网格视图快速按键时选中项可能移出视野的问题。

### 改进

- 升级至 MyGo 1.0.0-beta.15，改善滚动、中文输入和窗口空闲时的文字缓存回收。
- 转存分享和跨网盘选择来源时，支持按住 Shift 连选、用 ⌘A 或 Ctrl+A 全选当前文件夹。
- 搜索结果支持用方向键选择、回车打开。按 Esc 可清空并收起搜索框。点击账号菜单外部只会关闭菜单。

## [0.18.0] - 2026-12-21

### 新增

- 新增「跨网盘分享」页面，可在百度网盘与夸克网盘之间双向复制文件和文件夹。分片在内存中边下边传，不生成本地临时文件，遇到同名项自动保留两份。

## [0.17.4] - 2026-12-21

### 改进

- 百度网盘和夸克网盘共用下载链接刷新逻辑，减少预览、播放和下载时重复获取链接的请求。
- 优化分享、回收站和离线任务的列表刷新，避免较早的请求把已移除的条目重新显示出来。

## [0.17.3] - 2026-12-20

### 修复

- 修复预览 GIF 和打开分享链接时可能出现的并发读写问题。

### 改进

- 加快百度网盘和夸克网盘的大目录加载、文件名排序和批量删除，减少上传过程中列表的重复计算。
- 降低文件预览和视频播放的内存开销，减少并发预览时重复获取下载链接的请求。
- 加快大量任务的批量暂停和恢复，减少小文件传输的内存占用。

## [0.17.2] - 2026-12-20

### 改进

- 应用窗口、登录页、设置、托盘和播放器统一显示 NetdiskGo。
- 简化侧栏底部的账号信息，SVIP 头像增加黄色圆环。点击头像即可查看各账号所属的网盘和用户名，对勾标出当前账号。

## [0.17.1] - 2026-12-20

### 修复

- 修复 Linux 和 Windows 从 BaiduNetGo 更新到云渡后，自动重启或使用旧快捷方式仍打开旧版、反复提示更新的问题。

## [0.17.0] - 2026-12-20

### 新增

- 支持夸克网盘扫码和 Cookie 登录，支持全盘和文件夹搜索、预览、上传及下载。
- 夸克文件页支持拖放上传、新建文件夹、重命名、移动、复制、删除和回收站还原。
- 夸克支持创建分享、复制链接和提取码、查看分享记录和取消分享。
- 夸克网盘支持识别剪贴板里的分享链接和提取码，可浏览分享目录，选择文件或全部转存到指定文件夹。
- 从侧栏头像菜单直接切换百度网盘和夸克网盘账号，各账号独立保存传输队列。
- 夸克视频优先使用 MP4 或 HLS 转码。普通用户可按账号开启自动快传，加速单文件下载和没有可用转码的视频。首次使用时会说明「发给自己」的记录对同账号设备可见。

### 改进

- 应用更名为云渡（NetdiskGo），沿用原有登录、设置和传输记录。

## [0.16.1] - 2026-12-19

### 修复

- 自动测速只运行一次，重启应用、切换会员等级或升级测速算法都不会自动重测。需要时可在设置中手动重测。

## [0.16.0] - 2026-12-18

### 新增

- Markdown 预览支持按标题跳转，可在工具栏收起或展开目录。
- 长代码预览右侧增加可点击、拖动的缩略图，滚动时固定当前作用域的标题，并用不同颜色区分嵌套括号。窗口较窄时自动收起缩略图和 Markdown 目录。

### 改进

- 扩大工具栏、路径导航、传输操作和预览按钮的点击范围，保持原有外观。
- 升级至 MyGo 1.0.0-beta.14，使用系统窗口事件区分关闭到托盘和退出应用。

## [0.15.1] - 2026-12-15

### 改进

- 按下侧栏开关时图标会轻微缩小，收起侧栏后显示展开箭头。开启「减少动态效果」时箭头直接切换。

## [0.15.0] - 2026-12-15

### 新增

- Windows 可在「设置 → 预览」中选择 PotPlayer 播放网盘视频和音频，支持自动查找或手动指定播放器路径。

### 改进

- 「设置 → 通用」可分别选择是否显示系统托盘或菜单栏图标、关窗后是否继续在后台传输。原有设置保持不变。
- 标题栏左侧统一为单行标题，右侧用圆角标签显示任务状态、项目数量或设置页版本号。

## [0.14.0] - 2026-12-15

### 新增

- 支持保存多个百度网盘账号，点击侧栏头像即可添加或切换。切换时暂停当前传输，各账号独立保存任务记录，退出登录仅移除当前账号。

### 改进

- macOS 改用仅当前用户可读写的本地文件保存登录密钥，减少更新后的密码提示。迁移旧登录状态时可能仍需授权一次。请勿分享应用数据目录，其中同时包含密钥和加密凭据。

## [0.13.0] - 2026-12-14

### 新增

- 外部播放器可选 mpv、VLC 和 macOS 上的 IINA。每个播放器可以单独指定路径，原有 mpv 设置继续生效。
- 在设置中开启关闭窗口时隐藏到系统托盘（macOS 为菜单栏），传输可在后台继续。从状态图标可恢复主窗口或退出。

### 修复

- 修复在视频悬停卡片上快速移动指针后画面停在旧位置的问题。移出卡片会取消读取，格式不支持或读取失败时可重试或切换到完整播放。

### 改进

- 移除文件工具栏的详情按钮和右侧详情栏，保留底部状态栏和文件「显示详情」操作。
- 左侧导航栏改为固定宽度，通过按钮或快捷键展开、收起时平滑滑动，并跟随系统的减少动态效果设置。
- 文件、分享、离线下载和回收站的刷新按钮会显示按压和加载状态，刷新期间避免重复请求。

## [0.12.2] - 2026-12-14

### 修复

- Fix toolbar flicker when a long folder path folds the controls before their first width measurement

## [0.12.1] - 2026-12-14

### 改进

- Keep the sidebar toggle beside the window controls so repeated clicks work in place

## [0.12.0] - 2026-12-14

### 新增

- 侧栏和文件详情栏可拖动调宽，窄窗口打开详情时自动收起左栏。打开设置、切换侧栏的快捷键可自定义。
- 拖入本地文件时可以直接放到目标文件夹，悬停片刻还能继续进入下一级目录。
- 搜索框提供最近搜索词和文件夹建议，结果高亮匹配的文件名。文本、代码和 Markdown 预览支持文内查找。
- 悬停图片或视频文件名可查看预览卡片。点击「预览视频画面」后，左右移动指针即可浏览视频片段。

### 改进

- macOS 版改用固定签名。首次升级时，钥匙串可能再请求一次授权。确认请求来自 BaiduNetGo 后选择「始终允许」，后续更新即可沿用授权。
- 升级到 MyGo v1.0.0-beta.13，缩略图和传输进度按需刷新，降低大目录浏览时的界面更新开销。
- 改进高分屏 PDF 渲染、缩略图内存回收和触控板交互，补充音频进度和传输速度提示，分享提取码可整段粘贴。

## [0.11.0] - 2026-12-14

### 新增

- 每次启动时自动检查 GitHub 上的新版本，也可在「设置 → 关于」或 macOS 应用菜单中点「检查更新…」。发现新版后可查看更新说明，再决定是否安装。

## [0.10.2] - 2026-12-14

### 修复

- 修复网络波动导致上传重试时丢失进度的问题。续传会保留已完成的分片，合并失败后无需重新上传。

## [0.10.1] - 2026-12-07

### 改进

- Default netdisk searches to the current folder

## [0.10.0] - 2026-12-02

### 改进

- 升级 MyGo 至 0.11.1，获得原生控件状态、焦点和音频解码修复。
- Markdown 预览可展开文档开头的 YAML 或 TOML 元数据。
- 文件名和搜索路径按实际截断结果显示完整文本提示，文件列表的选中高亮跟随原生菜单焦点。

## [0.9.1] - 2026-11-18

### 改进

- Upgrade MyGo to 0.10.0 for faster native UI layout

## [0.9.0] - 2026-11-17

### 改进

- Re-read streamed media on seeks to keep PGS subtitles visible during replay
- Use MyGo native menus, list motion and batched particles to simplify rendering

## [0.8.5] - 2026-11-17

### 改进

- Windows 发布构建使用纯原生 UI 模式，去掉 WebView2 运行时依赖。
- 右键菜单和工具栏菜单统一圆角、间距及淡入淡出动画。
- 文件列表改用 MyGo 内置移位动画，保留删除消散和上传聚合。
- 消散与聚合粒子改为实例化批量绘制，每个粒子只计算一次位移。

### 改进

- 升级 MyGo 至 0.9.2，获得原生界面绘制、音频播放和 Linux 桌面集成修复。
- 传输任务完成或移除后，剩余行平滑移动，并遵循系统减少动态效果设置。
- 搜索结果的长路径优先显示末尾文件夹；Ctrl/Cmd-F 选中已有搜索词，直接输入即可替换。

## [0.8.4] - 2026-11-17

### 改进

- Delay the mpv window until media loads to avoid Wayland color-surface conflicts

## [0.8.3] - 2026-11-09

### 改进

- 升级 MyGo 至 0.8.1，修复 macOS 动画期间 GPU 纹理未及时释放的问题，优化原生界面的文本和 Windows 绘制，并改善中文 Markdown 渲染及拖动取消行为。

## [0.8.2] - 2026-11-02

### 改进

- 升级 MyGo 至 0.7.4，减少 macOS 原生窗口闲置时的唤醒，修复 Windows 启动白闪、窗口边缘显示和长菜单文字裁切，并兼容 macOS 27 的 DMG 构建。

## [0.8.1] - 2026-11-01

### 改进

- Name new folders at the top as rows make room, fly folders and dropped files into their places, restyle the maker as an accent row, and drop the glow ring

## [0.8.0] - 2026-11-01

### 改进

- Move folder creation and uploading into a dashed row ending the files, named in place and lit by files dragged over the window

## [0.7.0] - 2026-11-01

### 修复

- Revert folder creation and drag changes to restore the previous file browser

### 改进

- Create folders in place and drop files onto folders to upload or move them with clear destinations
- Document repository workflows and architecture for coding assistants

## [0.6.1] - 2026-10-29

### 改进

- 升级 MyGo 至 0.7.3，修复 macOS 无文本输入框聚焦时的粘贴、复制和全选快捷键，以及原生对话框显示问题，并修复 Windows 调整窗口大小时内容被放大、裁切的问题。

## [0.6.0] - 2026-10-29

### 改进

- 升级 MyGo 至 0.7.2，图片预览支持 SVG 矢量和 GIF 动画，沿用缩放、拖动、切图和复制图片操作；GIF 在关闭预览后停止解码，并限制解码内存。
- 排序、视图和设置预设使用单选菜单语义，macOS 保留系统菜单的样式。
- 网盘请求和扫码登录跟随系统代理与 PAC 配置，同时保留环境变量的优先级。
- 开发时可用 `e2e` 构建标签和 `MYGO_AUTOMATION` 驱动真实窗口、读取控件与截图。

## [0.5.4] - 2026-10-27

### 改进

- 升级 MyGo 至 0.7.1，修复 macOS 拖动窗口抖动，并获得局部重绘、侧栏折叠动画和输入焦点修复。
- 上传、删除粒子与拖入光圈按 60 帧请求绘制，减少高刷新率屏幕上的持续绘制开销。
- 内置音频预览使用长播放缓冲，缓解 macOS 切换深浅色时的断音，进度跟随实际听到的位置。
- 代码预览支持 Dart、GraphQL、R、Scala 高亮，纯文本和 Markdown 源码使用更宽松的行距。
- 适配新版 Windows 安装包名称，确保安装包上传到发布页，并从便携 ZIP 中排除。

## [0.5.3] - 2026-10-26

### 改进

- Show a name cut short to fit, in a narrow window's list or a grid tile, whole in a tooltip as the pointer rests on it, as Finder does, in the file list, search, recycle bin, shares, transfers, offline downloads, the folder picker and someone's share; names shown whole get none

## [0.5.2] - 2026-10-25

### 改进

- Move to MyGo v0.6.4 (and Go 1.27.3, which it needs), and use what it adds: back and forward, which now come from a touchpad's swipes between pages as well as a mouse's side buttons, step through pictures in the preview as Left and Right do, and the PDF viewer's Cmd-and-scroll zoom ignores a fling's momentum, so pressing Cmd as a scroll coasts no longer zooms by what is left of it
- Bring the course materials up to v0.5.1 for the 10-26 project plan report: add 0-项目规划书, update the requirements, design and management docs to the share links, retries, rename and 21,460 lines now in the code, write the AI notes' prompt statistics and two more cases, rewrite the talk script for the 5-minute deck, and put Word copies of all six under docs/course/word for handing in

## [0.5.1] - 2026-10-25

### 改进

- Zoom PDF previews as pictures zoom, with a pinch, Cmd and the wheel, Cmd +/-/0 and the title bar's buttons, keeping the point under the pointer where it is on its page, and draw them sharp as they grow: each page is drawn again at the new size up to 8 million pixels, and past that the part in view is drawn over it at full sharpness, so memory stays bounded at any zoom

## [0.5.0] - 2026-10-24

### 改进

- Have TestPathFolds find the widths where the path and the tools fold by bisection, since the font decides them and Linux CI's wider text broke the fixed 1500 and 1250 px checks, and check that the tools fold before the path does
- Show the sharer's photo in a share's preview, not the account's: the share's page names the one signed in "photo" and the sharer "share_photo"
- Open share links before saving them: one found on the clipboard opens by itself as the window comes forward (once per link, never the app's own), or with Cmd-V, showing who shared it, when, for how long and what it holds, its folders to go through with thumbnails, and a mark on each entry to save just those, asking for the password when the link came without one; shares are now read and saved through the web API instead of BaiduPCS-Go's flow
- Fold a folder's tools before its path, however wide the window: they fold whenever the whole path would not fit beside them open and open again only when it still would, so the path no longer folds while the tools could give way nor grows back as the window narrows; and drop the summary under the path, which the status bar repeats, so the path lines up with the tools
- Choose settings numbers from pop-ups of presets, as System Settings does, with the unit beside the setting's name so every control ends at the row's edge, in place of the stepper capsules; limits read 不限速 at zero, and the connection and file counts show only when chosen by hand, what auto-tuning chose being in the measurement's details
- Drop the empty unit place after every number capsule, which left a blank strip at the end of each row: a unit shows after its capsule only where there is one and the value has it, and a held plus keeps stepping as the unit coming in moves the capsule, the press followed wherever the pointer goes
- Put a setting's unit after its number capsule instead of inside it, in a place of one width after every capsule so that they line up and hold still as a limit turns to 不限

## [0.4.23] - 2026-10-24

### 改进

- Fold the folders above the current one into a "…" from the top down when the path is wider than the room the title bar's tools leave, measured from the names, as Finder's path bar does, so the folder's own name shows whole and shortens last, with "…" opening a menu of the folded folders, nearest first; in a narrow title bar the search field also folds into a round button that opens it and the upload button into its icon, leaving the room to the path
- Fold the selection bar's action labels away and open them out over 180 ms as the window narrows past the width that keeps them, instead of dropping them in one frame, through an animated value since MyGo skips layout transitions on frames where the window resized
- Step settings numbers in one capsule, a minus and a plus around the value with its unit, zero limits reading 不限, in place of a boxed field beside an AppKit stepper, and drop the lines under settings that only restated them (自动, 不限速, what auto-tuning picks); the measured speed now shows in manual mode too, as host and block size stay measured, so the rows no longer jump as a held plus turns auto off

## [0.4.22] - 2026-10-24

### 改进

- Update MyGo to 0.6.3, whose hidden scroll bars no longer take a press meant for the row under them, whose Ctrl+V on Windows no longer pastes twice into a name being edited, and whose Metal glyph sampling no longer drops text pixels on older Radeon GPUs
- Show the bare window while the saved session is read at start, in place of a loading animation that only flashed by

## [0.4.21] - 2026-10-23

### 改进

- Drop the line under each speed test card saying why its value was chosen, and the line naming the file measured, keeping a note only where something failed
- Rename a file where its name shows, in the list and the grid, as Finder does, instead of in a dialog: F2, Enter, the menu, the selection bar or a slow second click on the name edit it in place with the name before its extension chosen, Enter or a click away keeps it and Escape goes back

## [0.4.20] - 2026-10-23

### 改进

- Show the speed test's details as a card for each setting, the value chosen large with a column for each value tried and a line saying why it was chosen, in place of rows of bars and raw numbers

## [0.4.19] - 2026-10-22

### 改进

- Have the self-test download its file as listed, so the download is checked against the netdisk's MD5 as the app's are, and fail when the listed MD5 is not the content's

## [0.4.18] - 2026-10-22

### 新增

- Add Finder's shortcuts: Space looks at the file chosen and closes the preview again, Cmd-Down opens and Cmd-Up goes up, Cmd-R reads the folder again, Cmd-1 and Cmd-2 switch list and grid, Cmd-F finds and Cmd-comma opens the settings; the preview takes the focus itself, where its zoom-out button had it and Space pressed it

### 改进

- Let the settings cap the speed of all downloads and of all uploads, so a transfer need not take the whole connection, and ask before quitting or closing the window while transfers go on, which paused them without a word

## [0.4.17] - 2026-10-22

### 改进

- Search reads every page of results, up to 3,000, where it read only the first 500 and said nothing of the rest; searched from a folder, a switch keeps the search to that folder; and searching the same words again searches afresh

## [0.4.16] - 2026-10-22

### 改进

- Read the folder showing again, quietly, when the window comes to the front and every two minutes while it shows, and other folders as they show again, so changes made from the web or a phone appear without pressing refresh
- Fetch thumbnails at the size they show, about 140×90 for list icons and 360×270 for grid tiles where every one was 850×580 (2 MB of memory each), the ones asked for last first, skipping rows scrolled past, and keep up to 256 MB of them on disk across launches, deleted on sign-out

## [0.4.15] - 2026-10-22

### 改进

- Queue the files of a folder a few hundred at a time and tell listeners of changes at most every 50 ms, where each file went through the queue and its listeners alone: queueing 10,000 files took 10,000 notices and 50 million task copies, now 3 and 25,000
- Check a finished download against the content MD5 the listing and the download host agree on, downloading it afresh when it differs, and check the disk has room before a download starts; the listing's scrambled MD5s are decoded, which the info panel showed scrambled

## [0.4.14] - 2026-10-22

### 改进

- Try a failed transfer again by itself, five times over a few minutes, from where it stopped, unless trying again cannot help (session expired, disk or netdisk full, file gone); list a folder to download four subfolders at a time, say so on the transfers page while it does, and tell which folders could not be read instead of leaving their files out silently

## [0.4.13] - 2026-10-22

### 改进

- Go on with an upload paused, failed or left when the app quit from the parts the netdisk already has, keeping its checksums and upload id in transfers.json, where it started over and read the whole file again; an upload the netdisk let go of starts afresh, and the self-test checks a resumed upload against the real netdisk

## [0.4.12] - 2026-10-22

### 改进

- Ask before an upload, move or copy takes a name its folder has, offering to skip, replace or keep both, where uploads overwrote the file there silently and moves and copies failed; replacing puts the old one in the recycle bin, and a copy into its own folder takes a free name

## [0.4.11] - 2026-10-22

### 改进

- Pinch to zoom the image preview about the fingers and pan it with two fingers, as a native viewer does, where two fingers zoomed it before; a mouse wheel still zooms, now about the pointer
- Update MyGo to v0.6.2, which hovers the row that takes a removed one's place under a still pointer, shows the right cursor on scroll bars, brings the window forward on a second launch on Windows and Wayland, and reports touchpad pinches

## [0.4.10] - 2026-10-21

### 改进

- Tell the whole path when the pointer rests on a breadcrumb, the folders folded into "…" on it, and the whole summary on the line under them, which a narrow window cuts short

## [0.4.9] - 2026-10-21

### 改进

- Keep the selection bar on one line in a narrow window: under 660 px of page its actions drop their labels for icons with tooltips, and the count no longer shrinks, which squeezed "已选 1 项" into a column

## [0.4.8] - 2026-10-21

### 改进

- Use MyGo 0.6's loading.dev indicators for the waits that fill a page or stand for a task: a Pulse in the accent on the boot screen, a Ring while a folder loads, a Radar on the speed test's button; the small waits in buttons, rows and dialogs keep AppKit's spinner, which suits the native look

## [0.4.7] - 2026-10-21

### 新增

- Add the software engineering course materials under docs/course: requirements, design, project management, how the app was built with AI and what we learned, and the talk's script, with the code size, tests and history taken from the repository

### 改进

- Choose files by dragging over their rows, as in Finder, with MyGo 0.6's DragSelect (a right-click on a row not chosen now chooses it first, so its menu acts on it), line the speed card's unit up with its figure by baseline instead of a hand-tuned margin, and test dropping a file from Finder with Tester.DropFiles
- Upgrade MyGo to v0.6.0: it redraws only what changed, lays out again only what changed, folds translations out of the general GPU path, and adds the drag select, right-click choosing, row double clicks and Tester.DropFiles the next commits use
- Bring the README up to date: screenshots taken again in the macOS look (the old ones showed the first dark design), and the features added since the release workflow, sign-in migration, auto tuning, the system integration, file details and copying pictures, the specks, the debug variables and the newer packages

## [0.4.6] - 2026-10-20

### 改进

- Keep thumbnails through a folder read again: the cache was keyed by the thumbnail URL, which the netdisk signs afresh with every listing, so deleting one picture refetched and redrew all the others; it is now keyed by the file's fs_id, mtime and size, fakepan signs its thumbnail URLs per listing the same way, and a test deletes a picture and checks the rest keep theirs

## [0.4.5] - 2026-10-20

### 改进

- Give the app an icon, a white cloud with a download arrow on a blue squircle in the accent's colors, drawn by tools/appicon into resources/icon.png, which mygo build turns into the macOS .icns, the Windows executable's icon and the Linux desktop entry's; builds had none and showed the generic app icon

## [0.4.4] - 2026-10-20

### 改进

- Copy pictures: the image preview copies its picture as PNG (a button, Cmd+C, and a right-click menu that also copies the path and zooms, with Cmd+= / Cmd+- / Cmd+0), turned upright as a JPEG's EXIF orientation says; text previews copy their whole text; the file list's and search's menus copy a picture without opening it; tests for all of it (the code landed in 28c0fd0)
- Bring a folder's files in one after another from the top as it first shows, each popping up from a little below and a little smaller, rows 28 ms apart and tiles 45 ms, in place of the placeholders: a folder loading shows nothing, then a spinner if it takes a while, thumbnails on their way show the file's icon again, and the other pages' skeleton rows pulse as they did

## [0.4.3] - 2026-10-20

### 改进

- Sign macOS builds with entitlements that let wazero run its compiled code under the hardened runtime, which a fixed signing identity (-sign, so the keychain's Always Allow survives rebuilds) turns on and which otherwise kills the app as PDFium renders; note how to build signed

## [0.4.2] - 2026-10-20

### 改进

- Delete at once, with no question first, as Finder moves to the trash: the dialog hid the rows dissolving, and the toast still offers to undo it, from the recycle bin; delete apart from the dialogs, which it no longer closes, and keep toasts shorter, 4 s for undoing and 2.5 s for a transfer begun
- Show placeholder tiles while a folder loads in the grid, laid out as its tiles are and shimmering, instead of the list's striped rows

## [0.4.1] - 2026-10-20

### 改进

- Make the specks move every frame and finish: frames that MyGo only paints again do not build the view, so a dissolve's progress, set as the view built, stood still between builds (jumping when the pointer moved) and a deleted row stayed half dissolved until something rebuilt it; the effect now reads its progress as it paints, the view is built again while rows dissolve or uploads catch up, and a dissolve starts from the first frame that shows it, not the last one built, which could be seconds old

## [0.4.0] - 2026-10-20

### 改进

- Files come and go through specks drawn with MyGo's shaders: a deleted row breaks into specks of itself that drift up and away before the rows close up, an upload shows in its folder at once as a cloud of specks that settles into its row as its bytes go up, files dragged over the browser light a ring of flowing color that flares as they drop, and thumbnails on their way shimmer as one wave across the window; the specks search only the cells that can reach a pixel and the shimmer is a plain fill apiece, so a 20-row delete draws in about 2 ms a frame

## [0.3.0] - 2026-10-20

### 改进

- Tie the app to the system: a second launch brings the running window forward instead of running the same transfers into the same files, the Dock icon counts the transfers going and shows their progress, the computer stays awake while they run, a finished download's notification shows the file in its folder and an upload's opens its netdisk folder, and transfers wait queued while the computer is offline or asleep, going on where they were once it is back

## [0.2.0] - 2026-10-20

### 改进

- Show a file's or folder's details, from its context menu, the selection bar or Cmd-I: kind, size in bytes, place, times and MD5, and for a folder what it holds
- Sort the grid view from a menu in the title bar, by name, size or date and either way, as the list sorts by its columns; and in a narrow window fold the title bar's segmented choices into pop-up buttons, as Pulse does, with a narrower search field
- Settings drop the icon tile on every row, show the account's profile photo (fetched all along but never drawn) there and in the sidebar, and center the digits of the number fields, which the input left low: it centers a line only in a box taller than it

## [0.1.1] - 2026-10-20

### 改进

- Ask in CLAUDE.md for each finished task to be committed and pushed without being asked, the push releasing it with the next version
- Expect the netdisk client's v10 STOKEN opened only on Linux, as ReadNetdisk does, so the tests pass on macOS too
- Lay out the grid view in the app instead of ui.GridView, which builds each line as an element: a tile that a resize moved to another line was built anew and jumped there; now every tile is keyed by its file under one parent and glides from where it showed to its new cell, while resizing too
- Restyle as a native macOS app modeled on Pulse: the window's sidebar material, pages on colored tiles, the system typeface instead of IBM Plex, gray groups and striped rows; redo settings with an icon tile on every row, compact number fields with steppers, the speed measurement folded behind 详情 and a storage bar under the account
- Read a file once for every checksum a rapid upload needs, the whole-file MD5 alongside the CRC32 and block MD5s while the next chunk is read, instead of BaiduPCS-Go's checksum package
- Give the netdisk session its own HTTP transport: check certificates, dial with the request's context and timeouts, and spread connections over a host's addresses instead of the library's transport that skipped all three

## [0.1.0] - 2026-10-20

首个版本。

### 新增

- 扫码登录，或粘贴 Cookie / BDUSS+STOKEN；自动沿用本机百度网盘客户端或 BaiduPCS-Go 的登录
- 列表 / 网格浏览、缩略图、拼音排序、面包屑、全盘搜索
- 不落盘预览：图片、文本与代码、Markdown、PDF、音频边下边播，视频交给 mpv
- 文件操作：新建文件夹、重命名、移动 / 复制、删除可撤销、回收站
- 传输：多连接分块下载、断点续传、秒传上传、拖文件进窗口即上传
- 按会员等级测速，自动选择下载线路、连接数、分块大小和同时传输的文件数
- 分享：带提取码与有效期的链接、我的分享、粘贴分享文字一键转存
- 离线下载：HTTP / 磁力链接
- 刻度设计风格，跟随系统深浅色
