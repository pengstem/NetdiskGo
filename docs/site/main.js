function setupTour(gallery) {
  const tabs = gallery.querySelectorAll('.tabs button')
  const videos = gallery.querySelectorAll('video')
  const captions = gallery.querySelectorAll('.caption')
  const toggle = gallery.querySelector('.toggle')
  const expand = gallery.querySelector('.expand')
  const playLabel = toggle.getAttribute('aria-label')
  const motion = matchMedia('(prefers-reduced-motion: reduce)')
  let index = 0
  let visible = false
  let playing = !motion.matches && !navigator.connection?.saveData
  let cycle = playing

  function sync() {
    const video = videos[index]
    const active = playing && (visible || document.fullscreenElement===video) && !document.hidden
    video.loop = !cycle
    toggle.setAttribute('aria-label',playing ? toggle.dataset.pause : playLabel)
    toggle.classList.toggle('playing', playing)
    if (!active) return video.pause()
    video.play().catch(error=>{
      if (error.name==='AbortError' || video!==videos[index]) return
      playing = false
      sync()
    })
  }

  function select(next) {
    videos[index].pause()
    index = next
    videos.forEach((video,i)=>{
      tabs[i].setAttribute('aria-pressed', i===index)
      captions[i].hidden = video.parentElement.hidden = i!==index
      tabs[i].style.removeProperty('--progress')
    })
    const video = videos[index]
    video.classList.remove('started')
    if (video.currentTime) video.currentTime = 0
    sync()
  }

  videos.forEach((video,i)=>{
    video.addEventListener('playing',()=>video.classList.add('started'))
    video.addEventListener('error',()=>{
      video.classList.remove('started')
      if (i===index) {
        playing = false
        sync()
      }
    })
    video.addEventListener('timeupdate',()=>{
      if (i===index && video.duration) tabs[i].style.setProperty('--progress', video.currentTime/video.duration)
    })
    video.addEventListener('ended',()=>{
      if (i===index && cycle) select((i+1)%videos.length)
    })
    tabs[i].addEventListener('click',()=>{
      cycle = false
      select(i)
    })
  })
  toggle.addEventListener('click',()=>{
    playing = !playing
    sync()
  })
  motion.addEventListener('change',()=>{
    if (motion.matches) {
      cycle = playing = false
      sync()
    }
  })
  expand.hidden = !document.fullscreenEnabled && !videos[0].webkitEnterFullscreen
  expand.addEventListener('click',async ()=>{
    const video = videos[index]
    cycle = false
    playing = true
    sync()
    if (document.fullscreenEnabled) {
      try { await video.requestFullscreen() } catch { return }
    } else if (video.readyState) video.webkitEnterFullscreen()
    else video.addEventListener('loadedmetadata',()=>video.webkitEnterFullscreen(),{once:true})
  })
  document.addEventListener('fullscreenchange',()=>{
    const video = videos[index]
    video.controls = document.fullscreenElement===video
    if (!video.controls && video.paused) playing = false
    sync()
  })
  document.addEventListener('visibilitychange',sync)
  gallery.querySelector('.controls').hidden = false
  new IntersectionObserver(([entry])=>{
    visible = entry.intersectionRatio>=.35
    sync()
  },{threshold:.35}).observe(gallery.querySelector('.window'))
}
setupTour(document.querySelector('.gallery'))

async function suggestDownload(button) {
  const agent = navigator.userAgent
  if (/Android|iPhone|iPad|Mobile/.test(agent) || (navigator.platform==='MacIntel' && navigator.maxTouchPoints>1)) return
  const id = /Macintosh/.test(agent)?'macos':/Windows/.test(agent)?'windows':/Linux/.test(agent)?'linux':''
  if (!id) return
  const section = document.getElementById('download-'+id)
  const installer = arch => section.querySelector('[data-arch="'+arch+'"]')?.href || '#'+section.id
  const name = section.querySelector('a').textContent
  const cn = document.documentElement.lang==='zh-CN'
  let label = name
  button.href = '#'+section.id
  if (id!=='macos') {
    const hints = await navigator.userAgentData?.getHighEntropyValues(['architecture','bitness']).catch(()=>null)
    if (hints?.bitness==='64' && ['x86','arm'].includes(hints.architecture)) {
      const arm = hints.architecture==='arm'
      button.href = installer(arm?'arm64':'amd64')
      label += arm?' ARM64':' x64'
    }
  }
  button.querySelector('span').textContent = cn?'下载 '+label+' 版':'Get for '+label
}
const button = document.querySelector('#get')
if (button) suggestDownload(button)
