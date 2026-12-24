"""Prepare the release footer and README links from the uploaded packages."""
import json
import os
import sys
from pathlib import Path


def downloads(release, english=False):
    tag = release["tagName"]
    version = tag.removeprefix("v")
    # Draft asset URLs can contain a temporary tag. Use the final tag.
    repo = os.environ.get("GITHUB_REPOSITORY", "pengstem/NetdiskGo")
    base = f"https://github.com/{repo}/releases/download/{tag}"
    assets = {a["name"] for a in release["assets"]}

    def link(label, name):
        if name not in assets:
            raise ValueError(f"Missing release asset: {name}")
        return f"[{label}]({base}/{name})"

    rows = ["| System | Processor | Download |" if english else "| 系统 | 芯片 | 直接下载 |",
            "| --- | --- | --- |"]
    for arch, chip in [("arm64", "Apple silicon" if english else "Apple 芯片（M 系列）"), ("amd64", "Intel")]:
        dmg = link("DMG", f"netdiskgo-{version}-{arch}.dmg")
        rows.append(f"| macOS | {chip} | {dmg} |")
    chips = [("amd64", "Intel / AMD (x64)"),
             ("arm64", "ARM64 (Snapdragon)" if english else "ARM64（如骁龙）")]
    for arch, chip in chips:
        exe = link("Installer" if english else "安装版", f"netdiskgo-setup-{version}-{arch}.exe")
        zipfile = link("Portable ZIP" if english else "便携版 ZIP", f"NetdiskGo-{version}-windows-{arch}.zip")
        rows.append(f"| Windows | {chip} | {exe} · {zipfile} |")
    for arch, chip in chips:
        deb = link("DEB", f"netdiskgo_{version}_{arch}.deb")
        rows.append(f"| Debian / Ubuntu | {chip} | {deb} |")
    for arch, chip in chips:
        cpu = "x86_64" if arch == "amd64" else arch
        image = link("AppImage", f"netdiskgo-{version}-linux-{cpu}.AppImage")
        archive = link("tar.gz", f"netdiskgo-{version}-linux-{arch}.tar.gz")
        rows.append(f"| Linux | {chip} | {image} · {archive} |")
    rows.extend(["", "On Mac, check ** → About This Mac**. On Windows, check **Settings → System → About → System type**. On Linux, run `uname -m` (`x86_64` = Intel / AMD, `aarch64` = ARM64)." if english else
                 "不确定芯片型号？Mac 打开苹果菜单 →「关于本机」。Windows 打开「设置 → 系统 → 系统信息」查看「系统类型」。Linux 运行 `uname -m`，`x86_64` 选 Intel / AMD，`aarch64` 选 ARM64。"])
    return "\n".join(rows)


if __name__ == "__main__":
    release = json.load(sys.stdin)
    for filename in ("README.md", "README.en.md"):
        path = Path(filename)
        before, rest = path.read_text().split("<!-- downloads -->")
        _, after = rest.split("<!-- /downloads -->")
        table = downloads(release, filename == "README.en.md")
        path.write_text(f"{before}<!-- downloads -->\n\n{table}\n\n<!-- /downloads -->{after}")
    body = release["body"].split("\n<!-- downloads -->")[0].rstrip()
    print(f"{body}\n\n<!-- downloads -->\n## 直接下载\n\n{downloads(release)}")
