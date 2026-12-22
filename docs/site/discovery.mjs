import {createHash} from 'node:crypto'
import {readFileSync, writeFileSync} from 'node:fs'

export const base = 'https://pengstem.github.io/NetdiskGo/'
export const key = '75fa0cf3a2c94b7b952817bd7e2db89e'
export const manifest = 'page-state.json'

export function readState(filename) {
  if (!filename) return {}
  const state = JSON.parse(readFileSync(filename,'utf8'))
  if (!state || typeof state!=='object' || Array.isArray(state)) throw Error('Invalid page state')
  for (const [path,entry] of Object.entries(state)) {
    if (!/^([a-z0-9-]+\/)*$/.test(path) || !/^[a-f0-9]{64}$/.test(entry.hash) ||
        !/^\d{4}-\d{2}-\d{2}$/.test(entry.lastmod) || !Number.isFinite(Date.parse(entry.lastmod)))
      throw Error('Invalid page state entry: '+path)
  }
  return state
}

// lastmod tracks the published page, not the timestamp of the workflow run.
export function pageState(html, assets, previous, today) {
  const hash = createHash('sha256').update(html)
  for (const image of assets) hash.update(image)
  const digest = hash.digest('hex')
  return {hash:digest,lastmod:previous?.hash===digest ? previous.lastmod : today}
}

export function changedURLs(before, after) {
  const paths = new Set([...Object.keys(after),...Object.keys(before)])
  return [...paths].filter(path=>after[path]?.hash!==before[path]?.hash).map(path=>base+path)
}

export function publishFiles(out, pages) {
  const entries = Object.entries(pages).map(([path,{lastmod}])=>
    '  <url><loc>'+base+path+'</loc><lastmod>'+lastmod+'</lastmod></url>')
  writeFileSync(out+'/sitemap.xml','<?xml version="1.0" encoding="UTF-8"?>\n'+
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'+entries.join('\n')+'\n</urlset>\n')
  writeFileSync(out+'/'+manifest,JSON.stringify(pages,null,2)+'\n')
  writeFileSync(out+'/'+key+'.txt',key)
}
