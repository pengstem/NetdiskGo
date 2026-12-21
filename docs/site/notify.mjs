import {readFileSync,readdirSync} from 'node:fs'
const dir = process.argv[2]
const filename = readdirSync(dir).find(f=>/^[a-f0-9]{32}\.txt$/.test(f))
const key = readFileSync(dir+'/'+filename,'utf8')
const urlList = Array.from(readFileSync(dir+'/sitemap.xml','utf8').matchAll(/<loc>(.*?)<\/loc>/g),m=>m[1])
const {host} = new URL(urlList[0])
const keyLocation = urlList[0]+filename
const live = await fetch(keyLocation,{signal:AbortSignal.timeout(15000)})
if (!live.ok || (await live.text()).trim()!==key) throw Error('IndexNow key not live yet')
const result = await fetch('https://api.indexnow.org/indexnow',{
  method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({host,key,keyLocation,urlList}),signal:AbortSignal.timeout(20000)
})
console.log('IndexNow',result.status,urlList.length,await result.text())
if (!result.ok) process.exitCode=1
