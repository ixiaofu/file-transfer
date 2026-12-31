# FileTransfer · iPhone 与 iPad

[打开 Xcode 工程](FileTransfer.xcodeproj) · [项目结构与构建](#项目结构与构建) · [流程图](../流程图/五端互传业务流程图.html#page-13) · [设计稿](design/concepts/iOS设计稿.html) · [切图](design/concepts/slices/index.html) · [验收记录](verification/README.md)

一个原生 SwiftUI 应用，支持 iOS 17 和 iPadOS 17 及以上。iPhone 使用竖屏，iPad 支持横竖屏和窗口宽度变化。两端共用同一个工程、Bundle ID、传输核心和发布包。界面采用苹方与暗夜流光主题，收件显示紫色流光，发件显示青色流光。开启系统“减弱动态效果”后减少位移动画。

## 本机设备码

打开“设备管理 → 本机设备码”。二维码使用当前局域网 IPv4 地址、监听端口和可选密码。已设置密码时请重新输入本机密码，正确后显示设备码。扫码者可以读取密码，请仅向可信设备展示。关闭弹窗可以停止展示，已拍下的码仍可使用，若需失效请更换密码。更改本机地址或端口后请重新生成。

在 iPhone 或 iPad 的“设备管理 → 扫一扫”中扫描。首次使用请求相机权限，已拒绝时跳转到系统设置。也可以在“本机设置 → 管理访问权限”中授权。相机权限不影响其他功能。合法设备码会触发一次连接，成功后自动选中设备。失败保留原选择，已在线设备复用连接。不打开网址或其他二维码。

[出示流程](../流程图/五端互传业务流程图.html#page-19) · [扫码流程](../流程图/五端互传业务流程图.html#page-20) · [本次验证](verification/device-code.md)

## 安装

- 在 Xcode 中打开 `FileTransfer.xcodeproj`，选择 FileTransfer 和目标设备。主应用的标识为 `com.lyWildcard.FileTransfer`，已启用自动管理签名。工程附有真机和 Apple 芯片模拟器的静态库，直接编译 SwiftUI 无需额外安装 Go。
- `FileTransfer.app` 与 `FileTransfer.ipa` 是同一份 arm64 Release 开发签名产物。仅能在当前开发描述文件允许的设备上安装。没有 App Store、企业或通用分发签名。
- Apple 芯片 Mac 上的模拟器使用 `FileTransfer-Simulator.zip`。先解压，再将里面的应用拖入对应的模拟器窗口。

## 使用

1. 初次打开时允许照片完全访问和本地网络。程序会实际检查接收目录的读写能力。缺少必要权限时不会开始监听，可进入“管理访问权限”修复后重新检查。
2. 两台设备接入同一可信局域网。任选一方进入“设备管理 → 添加设备”，输入对方首页显示的 IP、端口和可选密码。默认端口 9000，密码为空。在“本机设置”中可修改。使用未加密的局域网 WebSocket，已连接的设备可直接发来内容，建议设置密码。
3. 选择一个在线目标，发送文件、照片、文件夹或多行文本。也可以拖入文件。设备不提供远程目录浏览。新文本覆盖本机的上一条接收文本，点复制后才写入剪贴板。
4. 所有收发任务共享 10 个并发文件名额，最多同时连接 1000 台设备，心跳间隔 3 秒。文件夹按原目录逐项传输，保留点号文件、隐藏标记和空目录。重名时另加序号。发送前需要本机留有暂存空间，发送成功后清理暂存副本。
5. 接收端自动入队。普通任务在“文件 → 我的 iPhone 或我的 iPad → FileTransfer → Downloads”中可见。iOS 不授予整个“文件”应用的磁盘访问权。要使用其他下载目录，请在“本机设置 → 保存位置”中选定可读写的本地文件夹。更改仅影响新任务。
6. 全部文件均为受支持图片的任务先接收到私有中转目录，检查完整性后整批写入系统照片，成功后移除中转副本。含任一非图片文件的任务整体留在文件夹内，包括隐藏文件。图片损坏、相册权限或空间不足时保留断点，恢复后再试。
8. 在已完成的接收任务中点“查看文件”，优先打开系统“文件”。如果系统不接受跳转，会出现文件浏览器，选取或取消都会返回详情，不会发送文件。已入相册的任务点“查看照片”。多项任务打开[接收时的保存目录](../流程图/五端互传业务流程图.html#page-21)。
7. 点击队列或历史记录中的任务查看进度和已保存内容。发送方可暂停、继续。断网后重新连接原设备继续传输，有密码时可能需要重新输入。请尽量保持前台运行，尤其是大文件传输。系统可在后台暂停网络服务，应用不会持续常驻后台。

## 项目结构与构建

沿用 win 目录布局。根目录放原生界面、桥接源码、工程、Go 模块和编译产物。`transfer/` 放收发核心和测试，`artwork/` 放封面映射及资源，`design/concepts/states/` 放全部设计稿，`design/concepts/slices/` 放应用读取的切图及索引，`verification/` 放运行截图与验证记录。平台专用目录包含 `Core/`、`Assets.xcassets/` 和 `UITests/`。

首次构建或修改 Go 源码后，在本目录执行下列命令，生成真机和模拟器所需的静态库及头文件。需要安装 Xcode、iOS SDK 和 Go 1.25 或更新版本。当前验证使用 Apple 芯片 Mac。

```sh
export DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer
go vet ./transfer ./artwork
go test -race -count=1 ./transfer ./artwork
bash build-core.sh
xcodebuild -project FileTransfer.xcodeproj -scheme FileTransfer -configuration Release -destination 'generic/platform=iOS' build
```

[第三方许可](THIRD_PARTY.txt) · [设计与复查说明](design/concepts/prompts.md)
