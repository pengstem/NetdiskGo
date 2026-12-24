import hashlib
import os
import unittest
from unittest.mock import patch
import sync


def release():
    names = ['netdiskgo-1.2.3-arm64.dmg']
    for arch in ['amd64', 'arm64']:
        names.extend([f'netdiskgo-1.2.3-linux-{arch}.tar.gz', f'netdiskgo-setup-1.2.3-{arch}.exe'])
    names.append("netdiskgo-1.2.3-amd64.dmg")
    base = 'https://github.com/pengstem/NetdiskGo/releases/download/v1.2.3/'
    assets = [dict(name=name, digest='sha256:' + str(i)*64, browser_download_url=base+name)
              for i, name in enumerate(names)]
    return sync.Release(dict(tag_name='v1.2.3', draft=False, prerelease=False,
                             published_at='2026-02-03T12:00:00Z', assets=assets))


class Packages(unittest.TestCase):
    def test_tap(self):
        r = release()
        old = '  version "1.2.2"\n  sha256 "' + 'a'*64 + '"'
        new = r.homebrew(old)
        self.assertEqual(new, r.homebrew(new))
        self.assertIn('0'*64, new)
        self.assertIn('5'*64, new)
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
            for digest in [hashlib.sha256(b'notice').hexdigest(), '1'*64, '3'*64]:
                self.assertIn(digest, text)

    def test_installers(self):
        files = release().manifests()
        for text in files.values():
            self.assertIn('PackageVersion: 1.2.3\r\n', text)
            self.assertNotIn('@VERSION@', text)
        installer = files['pengstem.NetdiskGo.installer.yaml']
        self.assertIn('ReleaseDate: 2026-02-03', installer)
        for arch, digit in [('amd64','2'), ('arm64','4')]:
            self.assertIn(arch+'.exe\r\n    InstallerSha256: '+digit*64, installer)

    @patch('sync.api')
    def test_open_pr_is_not_duplicated(self, api):
        api.return_value = [{'html_url':'existing'}]
        sync.winget(release())
        api.assert_called_once()

    @patch.dict(os.environ, WINGET_AUTHORIZED='yes')
    @patch('sync.run')
    @patch('sync.api')
    def test_retry_after_branch_created(self, api, run):
        api.side_effect = [[], {'sha':'base'}, {'html_url':'new'}]
        run.side_effect = [sync.subprocess.CalledProcessError(1,'gh',output='HTTP/2.0 404'), '']
        sync.winget(release())
        self.assertEqual(api.call_args.args[1]['head'], 'pengstem:netdiskgo-1.2.3')
