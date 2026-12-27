import assert from 'node:assert/strict'
import {readFileSync, existsSync} from 'node:fs'
import {scenes} from './tour.mjs'
import {base, manifest, readState} from './discovery.mjs'

const dir = process.argv[2]
const pages = readState(dir+'/'+manifest)
const sitemap = readFileSync(dir+'/sitemap.xml','utf8')
const paths = Object.keys(pages)
const local = new URL(base).pathname
assert.ok(pages[''] && pages['en/'])
assert.equal([...sitemap.matchAll(/<loc>/g)].length,paths.length)
const html = Object.fromEntries(paths.map(path=>[path,readFileSync(dir+'/'+path+'index.html','utf8')]))
function downloads(path) {
  const page = html[path]
  const links = [...page.matchAll(/<a data-arch="([^"]*)" href="([^"]+)"/g)]
  assert.ok(links.length, 'No downloads on '+base+path)
  assert.equal(new Set(links.map(m=>m[2])).size,links.length,'Duplicate downloads on '+base+path)
  assert.equal([...page.matchAll(/ MiB<\/span>/g)].length,links.length,'Missing download sizes on '+base+path)
  return links.map(([,arch,url])=>[arch,url])
}

for (const path of paths) {
  const page = html[path]
  const url = base+path
  assert.ok(sitemap.includes(`<loc>${url}</loc><lastmod>${pages[path].lastmod}</lastmod>`))
  assert.ok(page.includes(`rel="canonical" href="${url}"`))
  const slug = path.replace(/^en\//,'')
  for (const [lang,prefix] of [['zh-CN',''],['en','en/']]) {
    assert.ok(pages[prefix+slug])
    assert.ok(page.includes(`hreflang="${lang}" href="${base+prefix+slug}"`))
  }
  const ld = JSON.parse(page.match(/<script type="application\/ld\+json">(.*?)<\/script>/)[1])
  if (slug) {
    assert.equal(ld['@type'],'BreadcrumbList')
    assert.equal(ld.itemListElement.at(-1).item,url)
  } else {
    assert.equal(ld['@type'],'SoftwareApplication')
    assert.equal(ld.url,url)
    assert.match(ld.datePublished,/^\d{4}-\d{2}-\d{2}$/)
    assert.ok(page.includes(`<summary>v${ld.softwareVersion} <time datetime="${ld.datePublished}">`))
    const demos = [...page.matchAll(/<video [^>]*src="([^"]+)"/g)].map(m=>m[1])
    assert.deepEqual(demos,scenes.map(([name])=>local+'assets/'+name+'.mp4'))
    for (const [name,guide] of scenes) {
      assert.ok(page.includes('src="'+local+'assets/'+name+'.webp"'))
      assert.ok(page.includes('href="'+local+path+guide+'/"'))
    }
    // Each platform guide lists the packages available for this release.
    const packages = ['macos','windows','linux'].flatMap(os=>downloads(path+os+'/'))
    assert.deepEqual(downloads(path).sort(),packages.sort(),'Download mismatch on '+url)
  }
  for (const tag of ['google-site-verification','msvalidate.01'])
    assert.equal(page.includes('name="'+tag+'"'),path==='')
  for (const [,link] of page.matchAll(/(?:href|src)="(.*?)"/g)) {
    const target = new URL(link,url)
    if (target.origin!==new URL(base).origin) continue
    assert.ok(target.pathname.startsWith(local),link)
    const rel = target.pathname.slice(local.length)
    if (rel.startsWith('assets/')) assert.ok(existsSync(dir+'/'+rel),link)
    else {
      assert.ok(pages[rel],link)
      if (target.hash) assert.ok(html[rel].includes('id="'+target.hash.slice(1)+'"'),link)
    }
  }
}
for (const file of ['README.md','README.en.md']) {
  for (const [,url] of readFileSync(file,'utf8').matchAll(/(https:\/\/pengstem\.github\.io\/NetdiskGo\/[^")\s]*)/g))
    assert.ok(pages[url.slice(base.length)],url)
}
console.log('Verified',paths.length,'pages and both README files')
