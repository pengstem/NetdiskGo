// Short paths are relative to the current language's home page.
export const related = {
  linux: ['baidu-linux','quark-linux','baidupcs-go'],
  'baidu-linux': ['linux','baidupcs-go','privacy'],
  'quark-linux': ['offline','streaming','transfer'],
  'baidupcs-go': ['baidu-linux','linux','mcp'],
  transfer: ['migration','accounts'],
  migration: ['transfer','faq'],
  streaming: ['preview','quark-linux','linux'],
  accounts: ['privacy','transfer'],
  privacy: ['mcp','accounts','faq'],
  faq: ['preview','offline','mcp','transfer'],
  preview: ['streaming','mcp','faq'],
  offline: ['quark-linux','transfer','mcp'],
  mcp: ['privacy','accounts','offline'],
  windows: ['streaming','migration'],
  macos: ['streaming','migration']
}

const accounts = ['accounts','从左下角头像切换百度和夸克账号。','Switch between Baidu and Quark in the profile menu.']
export const shots = {
  linux: accounts,
  accounts,
  'baidu-linux': ['files','在同一个目录里整理车票、行程和旅行照片。','Keep tickets, your itinerary and photos in one folder.'],
  'quark-linux': ['offline','解析链接后，勾选要保存到夸克网盘的文件。','Choose which files to save to Quark after inspecting a link.'],
  'baidupcs-go': ['album','用网格视图从相册里挑照片。','Browse photos in grid view.'],
  streaming: ['player','在「预览」里选择播放器，下一行显示程序路径。','Choose a player under 预览 and check its path below.'],
  transfer: ['relay','选中「胶片精选」文件夹，再点「下一步」。','Select the album folder and click 下一步.'],
  migration: ['destination','核对目标网盘和文件夹，再点「保存到这里」。','Check the destination drive and folder before clicking 保存到这里.'],
  preview: ['notes','从行程手记跳到「沿途风景.pptx」，滚动查看下一页。','Open the linked presentation from a travel note and scroll to the next slide.'],
  offline: ['offline','只选中第二节课和 PDF 讲义，点「下载所选 2 项」。','Select the second lesson and the PDF, then click 下载所选 2 项.'],
  mcp: ['agent','齿轮按钮打开「配置客户端」，这里也能看到已连接的客户端。','The gear opens 配置客户端 and shows connected clients.']
}
