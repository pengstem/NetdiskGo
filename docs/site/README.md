# NetdiskGo 官网

在仓库根目录运行以下命令，需要 Node.js 22 或更新版本以及 GitHub CLI。生成目录独立于客户端安装包。

```sh
gh api repos/pengstem/NetdiskGo/releases/latest > /tmp/netdiskgo-release.json
node docs/site/build.mjs /tmp/netdiskgo-release.json build/www/NetdiskGo
python3 -m http.server 8000 --bind 127.0.0.1 --directory build/www
```

打开 http://127.0.0.1:8000/NetdiskGo/ 。中英文指南在 guides.mjs，安装包名称与发布流程对应，缺少文件时构建会停止。首页使用模拟网盘截图，湖景与演示相册由 AI 生成。分享图 social.jpg 是静态首页预览。传输测试的复现程序在 ../relay-bench。

Pages 工作流在站点更新及主分支 CI 成功后部署。仅在部署成功后向 IndexNow 提交项目目录下的页面。站点地图位于 https://pengstem.github.io/NetdiskGo/sitemap.xml 。根站点由独立仓库管理。
