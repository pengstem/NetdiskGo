import test from 'node:test'
import assert from 'node:assert/strict'
import {releaseHistory} from './releases.mjs'

const changes = '## Unreleased\nprivate\n## [1.0.1] - 2026-01-02\ndraft\n## [1.0.0] - 2026-01-01\n### 新增\n- `file`\n## [0.9.0] - 2025-12-30\n- old'
const release = {tag_name:'v1.0.0',published_at:'2026-01-03T14:11:00Z'}

test('prefer public notes, escape markup and exclude newer versions',()=>{
  const entries = releaseHistory({...release,body:'### 修复\r\n- <img onerror="bad"> &'},changes)
  assert.deepEqual(entries.map(e=>e.tag),['v1.0.0','v0.9.0'])
  assert.equal(entries[0].date,'2026-01-03')
  assert.equal(entries[0].html,'<h3>修复</h3><ul><li>&lt;img onerror="bad"&gt; &amp;</li></ul>')
})

test('fall back only to the matching changelog entry',()=>{
  assert.match(releaseHistory(release,changes)[0].html,/<code>file<\/code>/)
  assert.deepEqual(releaseHistory(release,'## Unreleased\nsecret'),[{tag:'v1.0.0',date:'2026-01-03',html:''}])
})
