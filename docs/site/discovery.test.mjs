import test from 'node:test'
import assert from 'node:assert/strict'
import {mkdtempSync, rmSync, writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {join} from 'node:path'
import {base, changedURLs, pageState, publishFiles, readState, manifest} from './discovery.mjs'

test('a rebuild preserves dates until the page or its screenshots change',()=>{
  const first = pageState('v1',['shot'],null,'2026-01-02')
  const next = (html,image)=>pageState(html,[image],first,'2026-01-05')
  assert.deepEqual(next('v1','shot'),first)
  assert.equal(next('v1','new').lastmod,'2026-01-05')
  assert.equal(next('v2','shot').lastmod,'2026-01-05')
})

test('IndexNow gets only published changes, including removals',()=>{
  const a = {hash:'a'}, b = {hash:'b'}
  const before = {'':a,'en/':a,'old/':a}
  const after = {'':a,'en/':b,'linux/':a}
  assert.deepEqual(changedURLs(before,before),[])
  assert.deepEqual(changedURLs(before,after),[base+'en/',base+'linux/',base+'old/'])
  assert.deepEqual(changedURLs({},after),[base,base+'en/',base+'linux/'])
})

test('only relative project page paths are accepted from the prior deployment',t=>{
  const out = mkdtempSync(join(tmpdir(),'site-'))
  t.after(()=>rmSync(out,{recursive:true,force:true}))
  const entry = pageState('hello',[],null,'2026-01-02')
  const pages = {'':entry,'en/baidu-linux/':entry}
  publishFiles(out,pages)
  const path = join(out,manifest)
  assert.deepEqual(readState(path),pages)
  for (const invalid of ['../','/','//other.example/','%2e%2e/','en/?test','https://other.example/']) {
    writeFileSync(path,JSON.stringify({[invalid]:entry}))
    assert.throws(()=>readState(path))
  }
})
