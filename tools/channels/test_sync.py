import hashlib
import unittest
import sync


def release():
    names = ['netdiskgo-1.2.3-arm64.dmg']
    for arch in ['amd64', 'arm64']:
        names.append(f'netdiskgo-1.2.3-linux-{arch}.tar.gz')
    names.append("netdiskgo-1.2.3-amd64.dmg")
    base = 'https://github.com/pengstem/NetdiskGo/releases/download/v1.2.3/'
    assets = [dict(name=name, digest='sha256:' + str(i)*64, browser_download_url=base+name)
              for i, name in enumerate(names)]
    return sync.Release(dict(tag_name='v1.2.3', draft=False, prerelease=False,
                             assets=assets))


class Packages(unittest.TestCase):
    def test_tap(self):
        r = release()
        old = '  version "1.2.2"\n  sha256 "' + 'a'*64 + '"'
        new = r.homebrew(old)
        self.assertEqual(new, r.homebrew(new))
        self.assertIn('0'*64, new)
        self.assertIn('3'*64, new)
        with self.assertRaises(ValueError):
            r.homebrew(old.replace('1.2.2', '1.10.0'))
        next(iter(r.assets.values()))['digest'] = 'sha256:bad'
        with self.assertRaises(ValueError):
            r.homebrew(old)

    def test_aur(self):
        r = release()
        pkg = 'pkgver=1.2.2\npkgrel=3\n'
        info = 'pkgver = 1.2.2\npkgrel = 3\nprovides = netdiskgo=1.2.2\n'
        for suffix in ['', '_x86_64', '_aarch64']:
            pkg += f"sha256sums{suffix}=('{'a'*64}')\n"
            info += f"sha256sums{suffix} = {'a'*64}\n"
        updated = r.aur(pkg, info, b'notice')
        self.assertEqual(updated, r.aur(*updated, b'notice'))
        for text in updated:
            self.assertNotIn('1.2.2', text)
            for digest in [hashlib.sha256(b'notice').hexdigest(), '1'*64, '2'*64]:
                self.assertIn(digest, text)
