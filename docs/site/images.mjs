import {execFileSync, spawnSync} from 'node:child_process'

// Encode the icon and responsive hero backgrounds.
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
}
