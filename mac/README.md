# FileTransfer · macOS

[复查结果与界面图](verification/README.md) · [交互设计稿](design/concepts/README.md) · [业务流程图](../流程图/五端互传业务流程图.html)

## 本机设备码

打开“设备管理 → 本机设备码”。二维码使用当前局域网 IPv4 地址、监听端口和可选密码。已设置密码时请重新输入本机密码，正确后显示设备码。扫码者可以读取密码，请仅向可信设备展示。关闭弹窗可以停止展示，已拍下的码仍可使用，若需失效请更换密码。更改本机地址或端口后请重新生成。

使用 iPhone、iPad 或 Android 的扫一扫添加这台电脑。桌面应用保留手动添加入口，不使用相机。

[出示流程](../流程图/五端互传业务流程图.html#page-19) · [扫码流程](../流程图/五端互传业务流程图.html#page-20) · [本次验证](verification/device-code.md)

## 使用

**1.0.2** 补全接收流光和完成反馈。未选择发送对象、当前发送对象与来件来源不同时，也能看到紫色接收流光。详见[动画复查](verification/README.md)。

**1.0.1** 修正了 Retina 和窗口缩放时的点击偏移，调整文字、图标及输入框对齐。应用界面使用苹果苹方，页面切换直接显示新内容。更新前请用 ⌘Q 完全退出旧版本。

建议把 FileTransfer-macOS.zip 复制到 Mac 本地解压，将完整的 FileTransfer.app 放入“应用程序”。复制时保留整个应用包。应用内含界面、图标、封面和传输核心，运行不需要安装 Go、Xcode、浏览器或额外依赖。

构建目标为 macOS 13 及以上，包含 arm64 和 x86_64。按项目要求使用 ad hoc 本地签名，没有 Developer ID 签名或公证。重新构建后，系统可能要求重新确认本地网络权限。权限识别机制参见 [Apple TN3179](https://developer.apple.com/documentation/technotes/tn3179-understanding-local-network-privacy)。

1. 打开应用。默认接收位置为当前用户的“下载”文件夹。程序检查本机接收目录和局域网访问。若系统询问，请按使用需要授权。未就绪时可在“本机设置 → 管理访问权限”重新选择本机目录、打开系统设置或重新检查。
2. 两台设备接入同一可信局域网。在其中一台的“设备管理”中填写另一台显示的 IP、端口和接收方设置的密码。默认端口为 9000，密码默认为空。Windows 端可直接使用 [Windows 版](../win/README.md)。
3. 选中在线目标后发送文件、文件夹或多行文本。也可从 Finder 将多个项目拖入主页。接收端自动入队。最近收到的文本会覆盖右栏，点击“复制”才写入系统剪贴板。
4. 收发共用 10 个文件并发名额。连接上限 1000，每 3 秒心跳，连续 3 次未响应转为离线。断线后重连原设备以继续，手动暂停由发送方解除。失败任务可由任一在线端发起恢复。
6. 在已完成的接收任务中点击“在 Finder 中显示”。访达会选中单个文件，或直接进入收到的文件夹。多项任务打开[接收时的保存目录](../流程图/五端互传业务流程图.html#page-21)。
5. ⌘, 打开设置。红色按钮或 ⌘W 默认关闭窗口并保留菜单栏和后台传输。可在设置中关闭这一行为。菜单栏可显示主窗口、查看当前速率、打开接收目录、复制地址和退出。⌘Q 真正退出，存在未结束任务时提示确认。

**请仅在可信局域网使用。** 应用使用未加密的 WebSocket。连接后双方都能直接发送内容，接收方自动保存。建议设置非空密码。修改密码不会中断现有连接。应用不提供远程目录浏览或自动执行文件的功能。

## 数据和文件

- 配置、设备、历史和断点位于 `~/Library/Application Support/FileTransfer/state.json`，文本仅保留在内存中。接收路径变更只影响新任务。
- 文件夹按相对路径逐项传输，保留空目录和隐藏项。Mac 点号文件和 Finder 隐藏标记会传给 Windows。重名时追加序号。为保持跨端兼容，链接、特殊文件、部分 Windows 禁止的路径会提示错误。
- 发送前预读文件计算 SHA-256。接收时先保存为 `.ft-*.partial`，内容一致且最终保存后回执。续传期间请勿移动源文件或清理断点文件。历史清空只移除本机已完成和失败记录，不会删除文件。
- 单任务清单最多 100000 项，单条 WebSocket 消息最多 64 MiB，包含序列化开销。文件数据每块 512 KiB。菜单栏和主页的速度分别为所有设备汇总和当前目标汇总。
- 可以手动连接或出示设备码。macOS 15 及以上通过应用自己的 Bonjour 服务类型观察本地网络授权状态，不发布服务或收集周围设备列表。

## 开发

使用 Go 1.25 或更新版本和 Xcode 的 macOS SDK。保留 artwork、design/concepts/slices 和 Info.plist 的相对位置。在 mac 目录执行以下命令，构建脚本默认更新本目录中的应用和 ZIP，也可以传入独立输出目录。

```sh
go mod verify
go vet ./...
go test -count=1 -race ./transfer ./artwork
bash build.sh
codesign --verify --strict --deep --verbose=2 FileTransfer.app
```

图形测试需要可用的 Mac 桌面和 Metal 设备。应用包测试使用临时配置和下载目录。AppKit 测试打开临时窗口，自动点击导航、设置与任务行，检查关闭、重开、菜单操作、取消各类选择面板、私有粘贴板拖放和退出。

```sh
mkdir -p /tmp/FileTransfer-render
FT_APP="$PWD/FileTransfer.app" FT_RENDER=/tmp/FileTransfer-render go test -trimpath -count=1 -v -run '^Test(Bundle|Render|DisplayScale|Scrollbar)$' .
go test -trimpath -tags integration -count=1 -v -run '^TestAppKit$' .
```

- main_darwin.go、home_darwin.go、pages_darwin.go、paint_darwin.go 实现 Gio 页面、输入、布局、动画与状态管理。
- native_darwin.go、appkit_darwin.m 和 bridge.h 对接 AppKit、系统菜单、选择面板、Finder、剪贴板及网络权限。
- transfer 以 Windows 的 filetransfer/1 协议实现为基础，增加权限就绪后再监听、Finder 隐藏标记和本机磁盘保存。两端源码独立，协议变更需同步验证。
- [第三方许可](THIRD_PARTY.txt)也包含在应用包中。
