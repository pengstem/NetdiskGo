// Only render the small Markdown subset produced by tools/release.
// GitHub release bodies are editable outside the repository.
function notesHTML(text) {
  const lines = text.trim().split(/\r?\n/)
  let html = '', list = false
  for (const line of lines) {
    const safe = line.trim().replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;')
      .replace(/`([^`]+)`/g,'<code>$1</code>')
    if (!safe) continue
    if (/^[-*] /.test(safe)) {
      if (!list) html += '<ul>'
      list = true
      html += '<li>'+safe.slice(2)+'</li>'
    } else {
      if (list) html += '</ul>'
      list = false
      html += safe.startsWith('### ') ? '<h3>'+safe.slice(4)+'</h3>' : '<p>'+safe+'</p>'
    }
  }
  return html+(list?'</ul>':'')
}

export function releaseHistory(release, changelog) {
  const date = new Date(release.published_at).toISOString().slice(0,10)
  const entries = changelog.split(/^## /m).flatMap(section=>{
    const m = section.match(/^\[(\d+\.\d+\.\d+)\] - (\d{4}-\d\d-\d\d)\r?\n/)
    return m ? [{tag:'v'+m[1],date:m[2],body:section.slice(m[0].length)}] : []
  })
  const tag = release.tag_name
  const i = entries.findIndex(entry=>entry.tag===tag)
  const body = release.body?.trim() || entries[i]?.body || ''
  // main may already contain the next release while its builds are still drafts.
  return [{tag,date,body}, ...(i<0 ? [] : entries.slice(i+1,i+5))]
    .map(({tag,date,body})=>({tag,date,html:notesHTML(body)}))
}
