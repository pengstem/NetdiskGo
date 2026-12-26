import {execFileSync, spawnSync} from 'node:child_process'

// Keep the original app captures intact. Only encode variants for the website.
export function buildImages(dir) {
  const convert = spawnSync('magick',['-version']).status===0 ? 'magick' : 'convert'
  function encode(src, name, width, quality) {
    const options = quality ? ['-quality',String(quality)] : ['-define','webp:lossless=true']
    execFileSync(convert,[src,'-resize',width+'x>','-strip',...options,dir+'/'+name+'.webp'])
  }
  encode('resources/icon.png','icon',128)
  execFileSync(convert,['resources/icon.png','-resize','180x180','-strip',dir+'/apple-touch-icon.png'])
  encode('docs/site/lake.webp','lake',1586,80)
  encode('docs/site/lake.webp','lake-small',800,76)
  encode('docs/site/photos.webp','photos',1024,86)
  encode('docs/site/photos.webp','photos-small',512,82)
  encode('docs/screenshots/grid.png','grid',1820)
  encode('docs/screenshots/grid.png','grid-small',920)
  for (const file of ['preview-pdf','transfers','share','settings-dark','player','relay','relay-small','quark-browser','switch-accounts','list'])
    encode('docs/screenshots/'+file+'.png',file,1180)
}
