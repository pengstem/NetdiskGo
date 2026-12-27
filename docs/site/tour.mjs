// The stills also illustrate individual steps in the guides.
export const scenes = [
  ['album', 'preview', '相册', 'Photos', '双击照片放大，再点右箭头翻到下一张。', 'Open a photo and use the arrow to see the next shot.'],
  ['notes', 'preview', '文档', 'Office', '从 Markdown 行程手记点开幻灯片，往下滚动就能翻页。', 'Follow a link in a Markdown itinerary and scroll through the slides.'],
  ['relay', 'transfer', '跨盘互传', 'Transfer', '把百度网盘里的「胶片精选」复制到夸克的「旅行备份」。', 'Copy a photo album from Baidu to a backup folder on Quark.'],
  ['offline', 'offline', '离线下载', 'Offline', '夸克解析链接后，只勾选想看的那节课和配套讲义。', 'Select just one lesson and its handout from a Quark cloud download.'],
  ['agent', 'mcp', 'AI 智能体', 'MCP', '查看接入 MCP 的客户端，再看看 Codex 刚刚做了什么。', 'Check connected MCP clients and review recent actions by Codex.']
]

export function tour(home, t, icon) {
  const asset = '/NetdiskGo/assets/'
  return `<section class="gallery" id="tour" aria-label="${t('功能演示','Product demos')}">
    <div class="window">
      ${scenes.map(([file,,,,cn,en],i)=>`<div class="scene" ${i?'hidden':''}>
        <img src="${asset+file}.webp" alt="${t(cn,en)}" ${i?'loading="lazy"':`fetchpriority="high" srcset="${asset}album-small.webp 928w, ${asset}album.webp 1856w" sizes="min(92vw, 928px)"`}>
        <video muted playsinline preload="none" src="${asset+file}.mp4" aria-label="${t(cn,en)}"></video>
      </div>`).join('')}
    </div>
    <div class="controls" hidden>
      <div class="tabs">${scenes.map(([,,cn,en],i)=>`<button aria-pressed="${!i}">${t(cn,en)}</button>`).join('')}</div>
      <button class="toggle" aria-label="${t('播放演示','Play demo')}" data-pause="${t('暂停演示','Pause demo')}">${icon('streaming')}${icon('pause')}</button>
      <button class="expand" aria-label="${t('全屏播放','Full screen')}">${icon('expand')}</button>
    </div>
    ${scenes.map(([,guide,,,cn,en],i)=>`<a class="caption" ${i?'hidden':''} href="${home+guide}/">${t(cn,en)} ${icon('arrow')}</a>`).join('')}
  </section>`
}
