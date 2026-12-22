// Short paths are relative to the current language's home page.
export const related = {
  linux: ['baidu-linux','quark-linux','baidupcs-go'],
  'baidu-linux': ['linux','baidupcs-go','privacy'],
  'quark-linux': ['linux','streaming','transfer'],
  'baidupcs-go': ['baidu-linux','linux','accounts'],
  transfer: ['migration','accounts'],
  migration: ['transfer','faq'],
  streaming: ['quark-linux','linux','faq'],
  accounts: ['privacy','transfer'],
  privacy: ['accounts','faq'],
  faq: ['linux','transfer','streaming'],
  windows: ['streaming','migration'],
  macos: ['streaming','migration']
}

// File, dimensions, caption. Screenshots use the simulated drives.
export const shots = {
  linux: ['switch-accounts',780,540,'从头像菜单切换百度和夸克账号。','Switch between Baidu and Quark from the profile menu.'],
  'baidu-linux': ['list',1180,760,'在「我的文件」中搜索、选择和管理文件。','Search and manage files in 我的文件.'],
  'quark-linux': ['quark-browser',900,600,'右键点击夸克文件，可下载、分享或移动。','Right-click a Quark file to download, share or move it.'],
  'baidupcs-go': ['transfers',1180,760,'在「传输」中查看桌面客户端的任务队列。','Check the desktop transfer queue under 传输.'],
  streaming: ['player',1180,760,'在「预览」里选择播放器，下一行显示程序路径。','Choose a player under 预览 and check its path below.'],
  transfer: ['relay',1180,760,'选择来源文件和目录，再点「下一步」。','Select source files and folders, then click 下一步.'],
  migration: ['relay-small',780,540,'核对目标网盘和文件夹，再点「保存到这里」。','Check the destination drive and folder before clicking 保存到这里.']
}
