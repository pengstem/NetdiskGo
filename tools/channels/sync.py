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
UPSTREAM = 'microsoft/winget-pkgs'
FORK = 'pengstem/winget-pkgs'


def run(*args, **kwargs):
    return subprocess.check_output(args, text=True, **kwargs).strip()


def api(path, data=None):
    args = ['gh', 'api', 'repos/' + path]
    if data is not None:
        args += ['--input', '-']
    return json.loads(run(*args, input=json.dumps(data) if data is not None else None))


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
        self.date = data['published_at'][:10]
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

    def manifests(self):
        values = {'VERSION': self.version, 'DATE': self.date}
        for arch in ('amd64', 'arm64'):
            values[arch.upper()] = self.digest(f'netdiskgo-setup-{self.version}-{arch}.exe').upper()
        files = {}
        for path in sorted((ROOT / 'winget').glob('*.yaml.in')):
            text = re.sub('@([A-Z0-9]+)@', lambda m: values[m[1]], path.read_text())
            files[path.stem] = text.replace('\n', '\r\n')
        if len(files) != 4:
            raise ValueError('Incomplete WinGet manifests')
        return files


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


def winget(release):
    version = release.version
    files = release.manifests()
    directory = 'manifests/p/pengstem/NetdiskGo/' + version
    branch = 'netdiskgo-' + version
    title = 'New version: pengstem.NetdiskGo version ' + version
    # Include the original hand-submitted package. Never duplicate an open PR.
    for pr in api(UPSTREAM + '/pulls?state=open&per_page=100&head=pengstem:' + branch):
        print(pr['html_url'])
        return
    if version == '0.18.0':
        initial = api(UPSTREAM + '/pulls/513363')
        if initial['state'] == 'open' or initial['merged_at']:
            print(initial['html_url'])
            return
    base = api(UPSTREAM + '/commits/master')
    parent = base['sha']
    # A missing path is normal. Authentication, rate limits and other errors must fail.
    def present(path):
        try:
            run('gh', 'api', '--include', '--silent', 'repos/' + path)
            return True
        except subprocess.CalledProcessError as err:
            if ' 404' in err.output.split('\n')[0]:
                return False
            raise

    if present(UPSTREAM + '/contents/' + directory + '?ref=' + parent):
        print('Already merged')
        return
    if not os.environ.get('WINGET_AUTHORIZED'):
        raise ValueError('Set the WINGET_TOKEN Actions secret to submit a WinGet PR')
    if not present(FORK + '/git/ref/heads/' + branch):
        entries = [dict(path=directory + '/' + name, mode='100644', type='blob', content=text)
                   for name, text in files.items()]
        tree = api(FORK + '/git/trees', dict(base_tree=base['commit']['tree']['sha'], tree=entries))
        commit = api(FORK + '/git/commits', dict(message=title, tree=tree['sha'], parents=[parent]))
        api(FORK + '/git/refs', dict(ref='refs/heads/' + branch, sha=commit['sha']))
    pr = api(UPSTREAM + '/pulls', dict(title=title, head='pengstem:' + branch,
                                     base='master', body='https://github.com/pengstem/NetdiskGo/releases/tag/v' + version))
    print(pr['html_url'])


if __name__ == '__main__':
    channel = sys.argv[1]
    release = Release(json.loads(Path('release.json').read_text()))
    print(channel, release.version, flush=True)
    if channel == 'winget':
        winget(release)
    else:
        git_package(channel, release, os.environ.pop({'homebrew': 'TAP_KEY', 'aur': 'AUR_KEY'}[channel]))
