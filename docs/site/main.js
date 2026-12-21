const tabs = document.querySelectorAll('.tabs button')
const scenes = document.querySelectorAll('.scene')
tabs.forEach((tab,i)=>tab.addEventListener('click',()=>{
  tabs.forEach((b,j)=>{
    b.setAttribute('aria-pressed', i===j)
    scenes[j].hidden = i!==j
  })
}))

async function suggestDownload(button) {
  const agent = navigator.userAgent
  if (/Android|iPhone|iPad|Mobile/.test(agent) || (navigator.platform==='MacIntel' && navigator.maxTouchPoints>1)) return
  const id = /Macintosh/.test(agent)?'macos':/Windows/.test(agent)?'windows':/Linux/.test(agent)?'linux':''
  if (!id) return
  const section = document.getElementById('download-'+id)
  const links = section.querySelectorAll('div + div a')
  const name = section.querySelector('a').textContent
  const cn = document.documentElement.lang==='zh-CN'
  let label = name
  button.href = '#'+section.id
  if (id==='macos') button.href = links[0].href
  else {
    const hints = await navigator.userAgentData?.getHighEntropyValues(['architecture','bitness']).catch(()=>null)
    if (hints?.bitness==='64' && ['x86','arm'].includes(hints.architecture)) {
      const arm = hints.architecture==='arm'
      button.href = links[(id==='linux'?2:0)+(arm?1:0)].href
      label += arm?' ARM64':' x64'
    }
  }
  button.querySelector('span').textContent = cn?'下载 '+label+' 版':'Get for '+label
}
const button = document.querySelector('#get')
if (button) suggestDownload(button)
