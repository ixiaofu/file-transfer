# FileTransfer 局域网发布

- 官网为 [FileTransfer](http://192.168.1.199:8081/transfer/index.html)，使用 HTTP 8081。
- 通过 SSH 连接 `root@192.168.1.199`，端口为 22。当前开发机使用工程根目录的 `transfer-server.local.json`，其中包含登录密码，仅供本机发布使用。该文件已加入 `.gitignore`。
- nginx 静态根目录为 `/root/undercover-nginx/html`，页面位于 `transfer/index.html`。下载目录为 `/root/undercover-nginx/html/transfer/downloads`。

## 发布顺序

1. 安装包和校验清单仅在本地生成。首次发布前创建 `transfer/downloads/`，将下表中的产物复制到该目录，保持文件名不变。重新生成并核对 `SHA256.txt`。
2. 上传四个文件与校验清单至站点外的暂存目录。先校验，再备份旧文件，逐个替换下载目录中的对应文件，最后替换校验清单。
3. 从官网重新下载四个文件，核对 SHA-256 与本地清单。只发布下载目录中的指定文件，保留页面资源及其他站点内容。

| 平台 | 工程产物 |
| --- | --- |
| Windows x64 | `win/FileTransfer.exe` |
| macOS 通用版 | `mac/FileTransfer-macOS.zip` |
| iPhone 和 iPad | `iOS/FileTransfer.ipa` |
| Android ARM64 | `Android/FileTransfer.apk` |

IPA 只提供文件下载。HTTP 页面不提供 iOS 在线安装。不要将本地连接配置复制到 nginx 目录。
