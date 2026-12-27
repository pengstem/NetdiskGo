import {readFileSync, writeFileSync, mkdirSync, copyFileSync, cpSync} from 'node:fs'
import {zh, en} from './guides.mjs'
import * as topics from './topics.mjs'
import {related, shots} from './related.mjs'
import {releaseHistory} from './releases.mjs'
import {tour, scenes} from './tour.mjs'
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
cpSync('docs/site/media', out+'/assets', {recursive:true})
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
  preview:'M5 3h9l5 5v13H5zM14 3v5h5M9 12h6M9 16h4',
  offline:'M7 17H6a5 5 0 0 1-.5-10 7 7 0 0 1 13 2 4 4 0 0 1 0 8H17M12 11v10m-4-4 4 4 4-4',
  mcp:'M12 2v4M4 6h16a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1ZM8 11v2m8-2v2m-6 3h4',
  pause:'M8 5v14M16 5v14',
  expand:'M4 9V4h5m6 0h5v5m0 6v5h-5m-6 0H4v-5',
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
  const cards = [
    ['transfer','跨盘备份整个相册','Back up an album','在百度和夸克之间双向复制整个文件夹。照片分片经过电脑内存，硬盘里不用再存一份。','Copy folders in either direction between Baidu and Quark. Data passes through memory, so you don’t need disk space for a second copy.'],
    ['preview','从手记点开幻灯片','From notes to slides','点一下 Markdown 笔记里的链接，就能打开同目录的文件。双击 Word、Excel、PowerPoint 或 PDF 就能翻页、放大。','Open a file from a relative link in a Markdown note. Double-click Word, Excel, PowerPoint or PDF files to read and zoom in.'],
    ['offline','挑一节课，连讲义一起存','Pick just the lesson you need','粘贴磁力链接或直链，让百度或夸克直接下载到网盘。夸克还能先列出文件，让你按需勾选。','Send a magnet or direct link to either drive. Quark can list the files first so you can choose a lesson and its handout.'],
    ['mcp','让 AI 算算旅费','Ask AI to total the trip expenses','通过 MCP 让 Codex、Claude Code 等客户端找出账单、汇总开销。开启前请确认权限，客户端能读写当前网盘的所有文件。','Connect Codex, Claude Code and other clients over MCP to find a spreadsheet and total expenses. Review permissions first. Enabling MCP grants full access to the active drive.'],
    ['streaming','找到想看的那一幕','Find the scene you want','移动鼠标浏览视频画面，再用 mpv、VLC、IINA 或 PotPlayer 播放。夸克可选原文件，保留原有音轨和字幕。','Skim frames and play in mpv, VLC, IINA or PotPlayer. Choose the original file on Quark to keep its audio tracks and subtitles.'],
    ['accounts','工作和生活分开存','Keep work and personal files separate','点头像切换账号，每个账号都有独立队列。从系统托盘或 Mac 菜单栏查看任务数和速度，也能一键暂停全部传输。','Switch accounts from your profile. Each has its own queue. Check speed and task counts or pause all transfers from the system tray or Mac menu bar.']
  ]
  const landing = `<section class="hero"><h1>${hero}</h1><p>${intro}</p>
    <div class="actions"><a class="primary" id="get" href="#download">${icon('download')}<span>${t('免费下载','Free download')}</span></a>
    <a class="other" href="#download">${t('所有平台','All platforms')} ${icon('arrow')}</a></div>
    <a class="release" href="#changelog">${tag} &nbsp;·&nbsp; macOS &nbsp; Windows &nbsp; Linux</a>${tour(home,t,icon)}</section>
    <section class="wrap features" id="features"><small>${t('功能一览','Features')}</small><h2>${t('从行程手记到旅行相册。','From travel notes to photo albums.')}</h2>
    <div class="cards">${cards.map(([k,c,e,cc,ee])=>`<a href="${home+k}/">${icon(k)}<h3>${t(c,e)}</h3><p>${t(cc,ee)}</p><b>${guides[k][0]} ${icon('arrow')}</b></a>`).join('')}</div></section>${download}`
  const reading = `<section class="wrap reading"><small>${t('使用指南','Guides')}</small><h2>${t('从你想做的事开始。','What would you like to do?')}</h2>
    <div>${['linux','baidu-linux','quark-linux','migration','privacy','baidupcs-go'].map(k=>
      `<a href="${home+k}/">${guides[k][1]}${icon('arrow')}</a>`).join('')}</div></section>`
  function comparison(rows) {
    if (!rows) return ''
    const [columns, ...values] = rows
    const row = (cells, tag) => '<tr>'+cells.map(cell=>`<${tag}>${cell}</${tag}>`).join('')+'</tr>'
    return '<table><thead>'+row(columns,'th')+'</thead><tbody>'+values.map(r=>row(r,'td')).join('')+'</tbody></table>'
  }
  function figure(k) {
    if (!shots[k]) return ''
    const [file,cn,us] = shots[k]
    return `<figure><img src="/NetdiskGo/assets/${file}.webp" width="1856" height="960" loading="lazy" alt="${t(cn,us)}">
      <figcaption>${t(cn,us)}</figcaption></figure>`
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
    const desc = k ? guides[k][2] : intro+t('。在 macOS、Windows、Linux 上跨盘互传、切换账号、预览 Office 文档、离线下载，或用 MCP 连接 AI 智能体。',' for macOS, Windows and Linux. Transfer folders, switch accounts, preview Office documents, start cloud downloads and connect AI clients over MCP.')
    const info = k ? {'@context':'https://schema.org','@type':'BreadcrumbList',itemListElement:[
      {'@type':'ListItem',position:1,name:'NetdiskGo',item:base+prefix},
      {'@type':'ListItem',position:2,name:guides[k][0],item:url}
    ]} : {'@context':'https://schema.org','@type':'SoftwareApplication',name:'NetdiskGo',alternateName:'BaiduNetGo',url,
      description:desc,applicationCategory:'UtilitiesApplication',operatingSystem:'macOS, Windows, Linux',
      sameAs:repo,releaseNotes:repo+'/releases/tag/'+tag,isAccessibleForFree:true,
      inLanguage:'zh-CN',featureList:cards.map(([id])=>guides[id][0]),screenshot:base+'assets/album.webp',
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
<meta property="og:image" content="${base}assets/social.jpg?v=3"><meta name="twitter:card" content="summary_large_image">
<link rel="icon" href="/NetdiskGo/${appIcon}">
<link rel="apple-touch-icon" href="/NetdiskGo/assets/apple-touch-icon.png">
<link rel="stylesheet" href="/NetdiskGo/assets/main.css?v=5">
<script type="application/ld+json">${JSON.stringify(info)}</script>
${k?'':'<script defer src="/NetdiskGo/assets/main.js?v=3"></script>'}</head>
<body><header><nav class="wrap">${brand}
<div class="links"><a href="${home}#tour">${t('演示','Demos')}</a><a href="${home}#features">${t('功能','Features')}</a><a href="${home}mcp/">MCP</a>${link('faq')}<a href="${home}#changelog">${t('更新日志','Releases')}</a></div>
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
    const media = k ? (shots[k] ? [shots[k][0]+'.webp'] : [])
      : ['album-small.webp', ...scenes.flatMap(([file])=>[file+'.webp',file+'.mp4'])]
    const sources = media.map(file=>readFileSync('docs/site/media/'+file))
    const path = prefix+slug
    pages[path] = pageState(html,sources,previous[path],today)
  }
}
publishFiles(out,pages)
