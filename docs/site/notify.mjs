import {base, changedURLs, key, manifest, readState} from './discovery.mjs'

const current = readState(process.argv[2]+'/'+manifest)
if (!current['']) throw Error('Missing site homepage')
const urlList = changedURLs(readState(process.argv[3]), current)
if (!urlList.length) {
  console.log('IndexNow skipped: no changed pages')
  process.exit(0)
}
const keyLocation = base+key+'.txt'
const live = await fetch(keyLocation,{signal:AbortSignal.timeout(15000)})
if (!live.ok || (await live.text()).trim()!==key) throw Error('IndexNow key not live yet')
const result = await fetch('https://api.indexnow.org/indexnow',{
  method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({host:new URL(base).host,key,keyLocation,urlList}),signal:AbortSignal.timeout(20000)
})
console.log('IndexNow',result.status,urlList.length,await result.text())
if (!result.ok) process.exitCode=1
