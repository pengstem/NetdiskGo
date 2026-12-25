"""Sync one package from a published GitHub release in an empty work directory."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
VERSION = r'\d+\.\d+\.\d+'


def run(*args, **kwargs):
    return subprocess.check_output(args, text=True, **kwargs).strip()


def replace(text, pattern, value):
    result, count = re.subn(pattern, lambda m: m[1] + value, text, flags=re.M)
    if count != 1:
        raise ValueError('Unexpected package format: ' + pattern)
    return result


class Release:
    def __init__(self, data):
        tag = data['tag_name']
        if data['draft'] or data['prerelease'] or not re.fullmatch('v' + VERSION, tag):
            raise ValueError('Expected a stable release')
        self.version = tag[1:]
        self.assets = {a['name']: a for a in data['assets']}

    def digest(self, name):
        asset = self.assets[name]
        url = f'https://github.com/pengstem/NetdiskGo/releases/download/v{self.version}/{name}'
        if asset['browser_download_url'] != url or not re.fullmatch('sha256:[a-f0-9]{64}', asset['digest']):
            raise ValueError('Invalid asset: ' + name)
        return asset['digest'][7:]

    def upgrade(self, text, pattern):
        old = re.search(pattern + '(' + VERSION + ')', text, re.M)[1]
        if tuple(map(int, old.split('.'))) > tuple(map(int, self.version.split('.'))):
            raise ValueError('Refusing to downgrade ' + old)
        return old

    def homebrew(self, text):
        self.upgrade(text, '^  version "')
        text = replace(text, '^(  version ")' + VERSION, self.version)
        arm = self.digest(f'netdiskgo-{self.version}-arm64.dmg')
        intel = self.digest(f'netdiskgo-{self.version}-amd64.dmg')
        if '  arch arm:' not in text:
            text = text.replace('  version "', '  arch arm: "arm64", intel: "amd64"\n\n  version "')
            text = text.replace('netdiskgo-#{version}.dmg', 'netdiskgo-#{version}-#{arch}.dmg')
        return replace(text, r'^(  sha256 )(?:arm: )?"[a-f0-9]{64}"(?:, intel: "[a-f0-9]{64}")?',
                       f'arm: "{arm}", intel: "{intel}"')

    def aur(self, pkg, info, notice):
        old = self.upgrade(pkg, '^pkgver=')
        if f'pkgver = {old}\n' not in info or not notice:
            raise ValueError('Inconsistent AUR metadata or missing NOTICE')
        if old != self.version:
            pkg = replace(pkg, r'^(pkgrel=)\d+', '1')
            info = replace(info, r'^(\s*pkgrel = )\d+', '1')
        pkg = replace(pkg, '^(pkgver=)' + VERSION, self.version)
        info = info.replace(old, self.version)
        for suffix, arch in [('', None), ('_x86_64', 'amd64'), ('_aarch64', 'arm64')]:
            digest = (self.digest(f'netdiskgo-{self.version}-linux-{arch}.tar.gz')
                      if arch else hashlib.sha256(notice).hexdigest())
            field = 'sha256sums' + suffix
            pkg = replace(pkg, rf"^({field}=\(')[a-f0-9]{{64}}", digest)
            info = replace(info, rf'^(\s*{field} = )[a-f0-9]{{64}}', digest)
        return pkg, info


def git_package(channel, release, key):
    if not key:
        raise ValueError('Missing SSH key for ' + channel)
    tap = channel == 'homebrew'
    url = ('git@github.com:pengstem/homebrew-tap.git' if tap else
           'ssh://aur@aur.archlinux.org/netdiskgo-bin.git')
    with tempfile.TemporaryDirectory() as tmp:
        private = Path(tmp) / 'key'
        private.write_text(key.strip() + '\n')
        private.chmod(0o600)
        env = dict(os.environ, GIT_SSH_COMMAND=(
            f'ssh -i {private} -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes '
            f'-o UserKnownHostsFile={ROOT}/known_hosts'))
        run('git', 'clone', '--depth=1', url, tmp + '/repo', env=env)
        repo = Path(tmp) / 'repo'
        if tap:
            cask = repo / 'Casks/netdiskgo.rb'
            cask.write_text(release.homebrew(cask.read_text()))
        else:
            pkg, info = repo / 'PKGBUILD', repo / '.SRCINFO'
            a, b = release.aur(pkg.read_text(), info.read_text(), Path('NOTICE').read_bytes())
            pkg.write_text(a)
            info.write_text(b)
        if not run('git', 'status', '--porcelain', cwd=repo):
            print('Already current')
            return
        run('git', '-c', 'user.name=github-actions[bot]', '-c',
            'user.email=41898282+github-actions[bot]@users.noreply.github.com',
            'commit', '-am', 'Update NetdiskGo to ' + release.version, cwd=repo)
        run('git', 'push', 'origin', 'HEAD', cwd=repo, env=env)


if __name__ == '__main__':
    channel = sys.argv[1]
    release = Release(json.loads(Path('release.json').read_text()))
    print(channel, release.version, flush=True)
    git_package(channel, release, os.environ.pop({'homebrew': 'TAP_KEY', 'aur': 'AUR_KEY'}[channel]))
