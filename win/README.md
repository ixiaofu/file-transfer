# FileTransfer · Windows x64

双击 本地构建生成的 `FileTransfer.exe` 即可使用。程序用 Go、Gio 和 Win32 实现，无需安装 Go、WebView 或浏览器。主程序内嵌图标、设备图、封面和光带。发布包为未签名的 64 位 Windows GUI 程序。

[功能与界面复查](verification/README.md) · [业务流程](../流程图/五端互传业务流程图.html) · [设计稿](design/concepts/README.md) · [切图](design/concepts/slices/README.md) · [第三方许可](THIRD_PARTY.txt)

## 本机设备码

打开“设备管理 → 本机设备码”。二维码使用当前局域网 IPv4 地址、监听端口和可选密码。已设置密码时请重新输入本机密码，正确后显示设备码。扫码者可以读取密码，请仅向可信设备展示。关闭弹窗可以停止展示，已拍下的码仍可使用，若需失效请更换密码。更改本机地址或端口后请重新生成。

使用 iPhone、iPad 或 Android 的扫一扫添加这台电脑。桌面应用保留手动添加入口，不使用相机。

[出示流程](../流程图/五端互传业务流程图.html#page-19) · [扫码流程](../流程图/五端互传业务流程图.html#page-20) · [本次验证](verification/device-code.md)

## 第一次互传

1. 两台 Windows 电脑接入同一可信局域网并打开程序。若出现 Windows 防火墙提示，仅允许在需要使用的专用网络上通信。
2. 在一台电脑的「本机设置」查看本机地址、监听端口和接收目录。默认端口为 TCP 9000，默认目录为当前用户的下载文件夹。多网卡时可切换用于展示和复制的地址。
3. 在另一台电脑的「设备管理」输入对方 IP、端口和对方设置的连接密码，点击「连接设备」。默认密码为空。只需建立一次连接，双方都能发送和接收。
4. 在主页选中一台在线设备，发送文件、文件夹或多行文本。也可以将文件与文件夹一起拖入主页。文本不写入历史记录。接收文本会覆盖右侧内容，点击「复制」才写入剪贴板。
6. 在已完成的接收任务中点击「打开所在目录」。资源管理器会打开单个文件所在的目录，或直接进入收到的文件夹。多项任务打开[接收时的保存目录](../流程图/五端互传业务流程图.html#page-21)。
5. 中断后重新连接原设备，程序自动尝试续传。手动暂停需由发送方继续。失败任务可以由任一端点击恢复。清空历史只清除本机已结束记录，保留文件和未完成任务。

**仅在可信局域网使用。** 连接后自动接收文件，不弹出接收确认。普通 WebSocket 不加密数据。建议先设置非空密码。密码变更仅对后续连接生效。程序不提供远程目录浏览或文件执行功能。关闭到托盘时仍保持监听，完全退出可使用托盘菜单。

## 传输动画

[查看动画预览](verification/transfer.gif)。主页光带显示传输方向，即使未选中来件来源也会提示正在接收。青色向右代表发送，淡紫色向左代表接收。队列和任务详情按各自的传输状态显示。暂停、中断和等待确认时停止流动。若 Windows 关闭了动画效果，传输中改为固定位置的明暗变化。

## 实现与边界

- 每 3 秒检测连接，连续 3 次无响应后离线。连接上限 1000，收发合计同时处理最多 10 个文件。首页最近 100 条，历史按日期展示全部任务。
- 保留隐藏属性和空目录，不压缩文件夹。同名追加序号。预读取源文件计算 SHA-256，大文件准备时间取决于磁盘速度。接收端先写临时文件，核对内容并保存后向发送端回执。清理磁盘时请保留未结束任务的 .ft-*.partial 文件。
- 设置、设备、文件任务和恢复信息位于 %APPDATA%\FileTransfer\state.json。接收目录变更只作用于新任务。配置中不保存连接对方时输入的密码，保留本机密码的派生值。
- 单任务最多 100000 个清单项。单条 WebSocket 消息上限 64 MiB，包括序列化开销，文件内容按 512 KiB 分块。跳过链接会使目录不完整，因此遇到链接和特殊文件会提示并停止提交。
- 使用项目定稿的暗夜流光主题。设计基准为 1586 × 992，在更小的工作区等比缩放以保留操作区。界面字形使用 Windows 系统字体，建议安装中文字体。此版本提供 Windows 端，其他系统需实现兼容的 filetransfer/1 协议。

## 构建与回归

从 win 目录执行，使用 Go 1.25 或更新版本。保留 artwork 和 design/concepts/slices 的相对路径。首次构建或更新图标后，先在 macOS 或 Windows 上生成图标资源。

```sh
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico design/concepts/slices/brand/filetransfer.ico -o resource_windows_amd64.syso
```

在 macOS 上交叉编译 Windows 版时执行以下命令。

```sh
go mod verify
go test -race ./transfer ./artwork
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-H=windowsgui -s -w" -o FileTransfer.exe .
```

Windows PowerShell 可直接运行以下命令。后两行在临时目录中启动独立测试实例并输出渲染图。

```powershell
go build -trimpath -ldflags="-H=windowsgui -s -w" -o FileTransfer.exe .
$env:FT_RENDER = (New-Item -ItemType Directory -Force -Path (Join-Path $env:TEMP 'FileTransfer-verify')).FullName
$env:FT_EXE = (Resolve-Path .\FileTransfer.exe).Path
go test -count=1 -timeout 120s -v ./...
```

- main_windows.go 管理窗口事件、导航、命令和反馈。
- home_windows.go、pages_windows.go、paint_windows.go、motion_windows.go 负责页面、文本编辑、动效和布局。
- native_windows.go、tray_windows.go、display_windows.go 对接 Windows 原生接口和渲染。
- transfer/ 提供对等连接、传输、任务调度、状态存储和自动化测试。artwork/ 负责设备和文件分类。
