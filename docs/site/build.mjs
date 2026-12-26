import {readFileSync, writeFileSync, mkdirSync, copyFileSync} from 'node:fs'
import {zh, en} from './guides.mjs'
import * as topics from './topics.mjs'
import {related, shots} from './related.mjs'
import {releaseHistory} from './releases.mjs'
import {buildImages} from './images.mjs'
import {base, readState, pageState, publishFiles} from './discovery.mjs'

const repo = 'https://github.com/pengstem/NetdiskGo'
const appIcon = 'assets/icon.webp?v=2'
const release = JSON.parse(readFileSync(process.argv[2], 'utf8'))
const out = process.argv[3]
const tag = release.tag_name
if (!/^v\d+\.\d+\.\d+$/.test(tag) || release.draft || release.prerelease) throw Error('Expected a stable release')
const version = tag.slice(1)
const history = releaseHistory(release,readFileSync('CHANGELOG.md','utf8'))
const published = history[0].date
const previous = readState(process.argv[4])
const pages = {}
const today = new Date().toISOString().slice(0,10)
mkdirSync(out + '/assets', {recursive:true})
for (const file of ['main.css','main.js','social.jpg'])
  copyFileSync('docs/site/'+file, out+'/assets/'+file)
buildImages(out+'/assets')

function asset(pattern) {
  const name = pattern.replace('@',version)
  const file = release.assets.find(a=>a.name===name)
  if (!file || file.browser_download_url!==repo+'/releases/download/'+tag+'/'+name) throw Error('Missing release file: '+name)
  if (!Number.isSafeInteger(file.size) || file.size<=0) throw Error('Invalid size: '+name)
  return file
}
const systems = {
  macos: release.assets.some(a=>/-(arm64|amd64)\.dmg$/.test(a.name))
    ? [['Apple silicon DMG','netdiskgo-@-arm64.dmg','arm64'],['Intel DMG','netdiskgo-@-amd64.dmg','amd64']]
    : [['Universal DMG','netdiskgo-@.dmg','universal']],
  windows: [['x64 EXE','netdiskgo-setup-@-amd64.exe','amd64'],['ARM64 EXE','netdiskgo-setup-@-arm64.exe','arm64'],
            ['x64 ZIP','NetdiskGo-@-windows-amd64.zip'],['ARM64 ZIP','NetdiskGo-@-windows-arm64.zip']],
  linux: [['x64 DEB','netdiskgo_@_amd64.deb'],['ARM64 DEB','netdiskgo_@_arm64.deb'],
          ['x64 tar.gz','netdiskgo-@-linux-amd64.tar.gz','amd64'],['ARM64 tar.gz','netdiskgo-@-linux-arm64.tar.gz','arm64']]
}
// A push can rebuild the site while the previous release is still current.
if (release.assets.some(a=>a.name.endsWith('.AppImage'))) {
  systems.linux.push(['x64 AppImage','netdiskgo-@-linux-x86_64.AppImage'],['ARM64 AppImage','netdiskgo-@-linux-arm64.AppImage'])
}
const icons = {
  download: 'M12 3v12m-5-5 5 5 5-5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4',
  star:'M12 2.8l2.9 6 6.6.9-4.8 4.6 1.2 6.5-5.9-3.1-5.9 3.1 1.2-6.5-4.8-4.6 6.6-.9z',
  arrow:'M5 12h14m-6-6 6 6-6 6',
  transfer:'M3 7h17l-5-5M21 17H4l5 5',streaming:'M5 4Q5 2 7 3L20 11Q21 12 20 13L7 21Q5 22 5 20Z',
  accounts:'M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21c0-9 16-9 16 0',
  privacy:'M12 2l8 3v7q0 6-8 10-8-4-8-10V5zM9 12l2 2 4-4',
  globe:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M2 12h20M12 2c6 5 6 15 0 20-6-5-6-15 0-20'
}
const icon = k=>`<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${icons[k]}"/></svg>`
for (const english of [false,true]) {
  const t = (cn,us)=>english ? us : cn
  const guides = english ? {...en,...topics.en} : {...zh,...topics.zh}
  const prefix = t('','en/')
  const home = '/NetdiskGo/'+prefix
  const link = k=>`<a href="${home+k}/">${guides[k][0]}</a>`
  const intro = t('百度网盘与夸克网盘的开源桌面客户端','An open-source desktop client for Baidu Netdisk and Quark Drive')
  const get = t('下载','Download')
  const hero = t('两个网盘，<span>一个窗口。</span>','Two drives. <span>One window.</span>')
  const brand = `<a class="brand" href="${home}"><img src="/NetdiskGo/${appIcon}" width="36" height="36" alt="">NetdiskGo</a>`
  const choices = k=>`<div class="system" id="download-${k}"><div>${link(k)}${icon('arrow')}</div><div>${systems[k].map(([label,pattern,arch])=>{
    const file = asset(pattern)
    return `<a data-arch="${arch||''}" href="${file.browser_download_url}">${icon('download')}${label} <span>${(file.size/1048576).toFixed(1)} MiB</span></a>`
  }).join('')}</div></div>`
  const download = `<section id="download" class="wrap"><small>NetdiskGo ${tag} · <time datetime="${published}">${published}</time></small><h2>${t('选择你的系统。','Choose your system.')}</h2>
    ${Object.keys(systems).map(choices).join('')}
    <p>${t('Mac 版支持 Apple 芯片和 Intel，使用自签名证书，未经 Apple 公证。Linux 需要 GTK 4。','The self-signed Mac app supports Apple silicon and Intel and is not notarized by Apple. Linux requires GTK 4.')} <a href="#changelog">${t('版本说明','Release notes')} ↓</a></p></section>`
  const changelog = `<section class="wrap" id="changelog"><h2>${t('更新日志','Release notes')}</h2>
    ${english?'<p>Release notes are published in Simplified Chinese.</p>':''}
    ${history.map(({tag,date,html},i)=>`<details${i===0?' open':''}>
      <summary>${tag} <time datetime="${date}">${date}</time></summary>
      <div lang="zh-CN">${html}</div>
      <a href="${repo}/releases/tag/${tag}">${t('在 GitHub 查看','View on GitHub')} ↗</a>
    </details>`).join('')}
    <a href="${repo}/releases">${t('全部版本','All releases')} ↗</a></section>`
  const scenes = [['grid','照片','Photos'],['preview-pdf','文档','Documents'],['transfers','传输','Transfers'],['share','分享','Sharing'],['settings-dark','深色模式','Dark mode']]
  const gallery = `<div class="gallery" aria-label="${t('模拟网盘演示','Demo drive')}">
    <div class="window">
    ${scenes.map(([name,cn,us],i)=>`<div class="scene" ${i?'hidden':''}><img src="/NetdiskGo/assets/${name}.webp" alt="NetdiskGo · ${t(cn,us)}" ${i?'loading="lazy"':'fetchpriority="high" srcset="/NetdiskGo/assets/grid-small.webp 920w, /NetdiskGo/assets/grid.webp 1820w" sizes="(max-width:680px) 91vw, (max-width:940px) 80vw, min(66vw, 924px)"'}>${i?'':'<div class="lights"></div>'+Array.from({length:8},(_,j)=>`<i style="left:${[27.63,45.93,64.22,82.52][j%4]}%;top:${j<4?12.16:44.6}%;background-position:${(j%4)*100/3}% ${j<4?0:100}%"></i>`).join('')}</div>`).join('')}
    </div><div class="tabs">${scenes.map(([,cn,us],i)=>`<button aria-pressed="${!i}">${t(cn,us)}</button>`).join('')}</div></div>`
  const cards = [
    ['transfer','相册搬家，不占硬盘。','Move an album without the disk space.','在百度和夸克之间复制整个文件夹。分片通过本机内存边下边传，省去中间的临时文件。','Copy entire folders between services. Chunks pass through memory without creating temporary files.'],
    ['streaming','点开，就能看。','Press play. Skip the wait.','先滑动鼠标看几帧，再用 mpv、VLC、IINA 或 PotPlayer 播放，无需下载整部影片。','Skim frames and play in mpv, VLC, IINA or PotPlayer before the whole file downloads.'],
    ['accounts','换个账号，接着传。','Switch accounts. Keep your place.','每个账号都有独立队列。点头像切换，回到原账号就能继续上次的传输。','Each account has its own transfer queue. Switch back to pick up where you left off.'],
    ['privacy','你的登录，留在本机。','Keep saved logins local.','登录凭据加密保存在这台电脑上。了解密钥存放位置，以及什么时候会在夸克留下快传记录。','Sessions are encrypted on this computer. See where keys live and when Quark keeps transfer records.']
  ]
  const landing = `<section class="hero"><h1>${hero}</h1><p>${intro}</p>
    <div class="actions"><a class="primary" id="get" href="#download">${icon('download')}<span>${t('免费下载','Free download')}</span></a>
    <a class="other" href="#download">${t('所有平台','All platforms')} ${icon('arrow')}</a></div>
    <a class="release" href="#changelog">${tag} &nbsp;·&nbsp; macOS &nbsp; Windows &nbsp; Linux</a>${gallery}</section>
    <section class="wrap features" id="features"><small>NetdiskGo</small><h2>${t('两边的文件，都好打理。','Make both drives feel at home.')}</h2>
    <div class="cards">${cards.map(([k,c,e,cc,ee])=>`<a href="${home+k}/">${icon(k)}<h3>${t(c,e)}</h3><p>${t(cc,ee)}</p><b>${guides[k][0]} ${icon('arrow')}</b></a>`).join('')}</div></section>${download}`
  const reading = `<section class="wrap reading"><small>${t('使用指南','Guides')}</small><h2>${t('从你想做的事开始。','What would you like to do?')}</h2>
    <div>${['linux','baidu-linux','quark-linux','streaming','migration','baidupcs-go'].map(k=>
      `<a href="${home+k}/">${guides[k][1]}${icon('arrow')}</a>`).join('')}</div></section>`
  function comparison(rows) {
    if (!rows) return ''
    const [columns, ...values] = rows
    const row = (cells, tag) => '<tr>'+cells.map(cell=>`<${tag}>${cell}</${tag}>`).join('')+'</tr>'
    return '<table><thead>'+row(columns,'th')+'</thead><tbody>'+values.map(r=>row(r,'td')).join('')+'</tbody></table>'
  }
  function figure(k) {
    if (!shots[k]) return ''
    const [file,w,h,cn,us] = shots[k]
    return `<figure><img src="/NetdiskGo/assets/${file}.webp" width="${w}" height="${h}" loading="lazy" alt="${t(cn,us)}">
      <figcaption>${t('演示账号','Demo account')} · ${t(cn,us)}</figcaption></figure>`
  }
  function article(k) {
    const [label,title,desc,...parts] = guides[k]
    return `<article class="wrap"><div class="trail"><a href="${home}">NetdiskGo</a> <span aria-hidden="true">›</span> ${label}</div>
      <h1>${title}</h1><p class="lead">${desc}</p>${systems[k]?choices(k):''}
      ${parts.map(([h,p,rows],i)=>`<h2>${h}</h2><p>${p}</p>${comparison(rows)}${i===0?figure(k):''}`).join('')}
      <aside><h2>${t('相关指南','Related guides')}</h2>${related[k].map(id=>`<a href="${home+id}/">${guides[id][1]} ${icon('arrow')}</a>`).join('')}</aside>
      <a href="${home}#download" class="primary">${icon('download')}${get} NetdiskGo</a></article>`
  }
  for (const k of ['', ...Object.keys(guides)]) {
    const slug = k ? k+'/' : ''
    const url = base+prefix+slug
    const title = k ? guides[k][1]+' · NetdiskGo' : 'NetdiskGo · '+intro
    const desc = k ? guides[k][2] : intro+t('。在 macOS、Windows、Linux 上跨网盘互传、多账号切换、在线预览和断点续传。',' for macOS, Windows and Linux. Transfer folders between services, switch accounts, stream video and resume downloads.')
    const info = k ? {'@context':'https://schema.org','@type':'BreadcrumbList',itemListElement:[
      {'@type':'ListItem',position:1,name:'NetdiskGo',item:base+prefix},
      {'@type':'ListItem',position:2,name:guides[k][0],item:url}
    ]} : {'@context':'https://schema.org','@type':'SoftwareApplication',name:'NetdiskGo',alternateName:'BaiduNetGo',url,
      description:desc,applicationCategory:'UtilitiesApplication',operatingSystem:'macOS, Windows, Linux',
      sameAs:repo,releaseNotes:repo+'/releases/tag/'+tag,isAccessibleForFree:true,
      inLanguage:'zh-CN',featureList:cards.map(([id])=>guides[id][0]),screenshot:base+'assets/grid.webp',
      softwareVersion:version,datePublished:published,downloadUrl:url+'#download',license:repo+'/blob/main/LICENSE',image:base+appIcon,
      offers:{'@type':'Offer',price:'0',priceCurrency:'USD'}}
    const html = `<!doctype html>
<html lang="${t('zh-CN','en')}"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${title}</title><meta name="description" content="${desc}">
<link rel="canonical" href="${url}">
${url===base?`<meta name="google-site-verification" content="1r82rYYzqSRqAHJr1qJfRRYAfKliR_xGLsPjCm2cdAo">
<meta name="msvalidate.01" content="86753ADAF560E2602F04F7999BF201EE">`:''}
<link rel="alternate" hreflang="zh-CN" href="${base+slug}"><link rel="alternate" hreflang="en" href="${base}en/${slug}">
<meta property="og:type" content="website"><meta property="og:url" content="${url}">
<meta property="og:title" content="${title}"><meta property="og:description" content="${desc}">
<meta property="og:image" content="${base}assets/social.jpg?v=2"><meta name="twitter:card" content="summary_large_image">
<link rel="icon" href="/NetdiskGo/${appIcon}">
<link rel="apple-touch-icon" href="/NetdiskGo/assets/apple-touch-icon.png">
<link rel="stylesheet" href="/NetdiskGo/assets/main.css?v=4">
<script type="application/ld+json">${JSON.stringify(info)}</script>
${k?'':'<script defer src="/NetdiskGo/assets/main.js?v=2"></script>'}</head>
<body><header><nav class="wrap">${brand}
<div class="links"><a href="${home}#features">${t('功能','Features')}</a>${link('transfer')}${link('faq')}<a href="${home}#changelog">${t('更新日志','Releases')}</a></div>
<a class="language" href="/NetdiskGo/${t('en/','')+slug}">${icon('globe')}${t('EN','中文')}</a>
<a class="github" href="${repo}">${icon('star')} GitHub</a></nav></header>
<main>${k?article(k):landing+changelog+reading}</main>
<footer><div class="wrap">${brand}<div>${Object.keys(guides).map(link).join('')}</div>
<p>${t('原名 BaiduNetGo。独立第三方客户端，与百度、夸克无隶属关系。','Formerly BaiduNetGo. An independent client unaffiliated with Baidu or Quark. The app UI is in Chinese.')}</p>
<div><a href="${repo}">GitHub ↗</a><a href="${repo}/issues">${t('反馈问题','Report an issue')}</a><a href="${repo}/blob/main/LICENSE">Apache 2.0</a></div></div></footer>
</body></html>`
    const dir = out+'/'+prefix+slug
    mkdirSync(dir,{recursive:true})
    writeFileSync(dir+'index.html',html)
    const images = k ? (shots[k] ? [shots[k][0]] : []) : scenes.map(([name])=>name)
    const sources = images.map(file=>readFileSync('docs/screenshots/'+file+'.png'))
    if (!k) sources.push(readFileSync('docs/site/photos.webp'))
    const path = prefix+slug
    pages[path] = pageState(html,sources,previous[path],today)
  }
}
publishFiles(out,pages)
