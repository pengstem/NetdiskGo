# NetdiskGo 官网

在仓库根目录运行以下命令，需要 Node.js 22 或更新版本、支持 WebP 的 ImageMagick 和 GitHub CLI。生成目录独立于客户端安装包。

```sh
gh api repos/pengstem/NetdiskGo/releases/latest > /tmp/netdiskgo-release.json
node --test docs/site/*.test.mjs
node docs/site/build.mjs /tmp/netdiskgo-release.json build/www/NetdiskGo
node docs/site/check.mjs build/www/NetdiskGo
python3 -m http.server 8000 --bind 127.0.0.1 --directory build/www
```

打开 http://127.0.0.1:8000/NetdiskGo/ 。安装包名称与发布流程对应，缺少文件时构建会停止。

## 版本与更新日志

正式版发布后，官网从 GitHub 最新正式版读取版本号、发布日期、安装包链接、大小和更新说明。中英文首页的更新日志均保留简体中文原文。正文为空时读取 `CHANGELOG.md` 中同版本的条目，另列出之前四个版本。编辑 GitHub Release 或提交更新日志也会触发构建。可以在 Actions 的 NetdiskGo website 中单独重跑。

## 内容与图片

- `guides.mjs` 和 `topics.mjs` 存放中英文指南，`related.mjs` 定义相关链接和插图。每页都要有对应语言版本。
- 应用截图使用模拟网盘，湖景与演示相册由 AI 生成。构建时从原图生成不同尺寸的 WebP。分享图 `social.jpg` 是静态首页预览。传输测试的复现程序在 `../relay-bench`。
- `check.mjs` 检查两个 README 的官网链接、页面间链接、语言配对、首页与各平台指南的下载链接和架构是否一致、结构化数据和站点验证标签。

## 部署与搜索通知

Pages 在站点更新及主分支 CI 成功后部署。工作流先读取上次上线的 `page-state.json`，其中只有项目相对路径、页面内容摘要和日期。首次上线时从空记录开始。将该文件的本地路径作为构建命令的第三个参数，即可在本地复现增量更新。

构建器按 HTML 和页面截图比较各语言版本。未改动的页面沿用上次的 UTC 日期，改动过的页面在 [站点地图](https://pengstem.github.io/NetdiskGo/sitemap.xml) 中记录本次构建日期。部署成功后，`notify.mjs` 只通知 IndexNow 新增、变更和移除的项目网址。重复构建不会再发请求。根站点由独立仓库管理。
