# FileTransfer

[![Windows 10 x64](assets/badges/windows.svg)](win/README.md)
[![macOS 13+](assets/badges/macos.svg)](mac/README.md)
[![iOS 17+](assets/badges/ios.svg)](iOS/README.md)
[![iPadOS 17+](assets/badges/ipados.svg)](iOS/README.md)
[![Android 11+ ARM64](assets/badges/android.svg)](Android/README.md)

[English](README.md) · **简体中文** · [MIT 许可证](LICENSE)

FileTransfer 支持在同一局域网内的 Windows、macOS、iPhone、iPad 和 Android 设备之间直接传输文件、文件夹和多行文本。每台设备都能发送和接收，无需注册账号或搭建中心服务器。

![Windows 版 FileTransfer 同时发送和接收文件的界面](win/design/concepts/states/motion/win/motion-home.png)

[macOS 界面](transfer/assets/mac.png) · [iPhone](transfer/assets/iphone-01.png) · [iPad](transfer/assets/ipad-01.png) · [Android](Android/verification/layout-phone-active.png) · [传输动画](win/verification/transfer.gif)

## 安装包

应用界面和各平台指南均使用简体中文。安装包由本地构建生成，Git 只跟踪源码和构建所需的资源。请参阅[从源码构建](#从源码构建)和[局域网发布说明](SERVER.md)。

| 平台 | 本地产物 | 安装说明 |
| --- | --- | --- |
| [Windows x64](win/README.md) | `win/FileTransfer.exe` | 双击即可运行，所有资源已内置。当前版本未签名。 |
| [macOS 13 及以上](mac/README.md) | `mac/FileTransfer-macOS.zip` | 解压后将应用移至“应用程序”。通用版支持 Apple 芯片和 Intel 芯片，采用 ad hoc 本地签名，未经 Apple 公证。 |
| [iOS 17 和 iPadOS 17 及以上](iOS/README.md) | `iOS/FileTransfer.ipa` | iPhone 和 iPad 共用一个开发签名包，仅限描述文件包含的设备安装。其他设备请在 Xcode 中选择自己的开发团队重新签名构建。 |
| [Android 11 及以上，ARM64](Android/README.md) | `Android/FileTransfer.apk` | 手机和平板共用一个开发签名安装包。 |

发布时生成的 SHA-256 校验清单位于 `transfer/downloads/SHA256.txt`。Apple 芯片 Mac 使用的 iOS 模拟器包为 `iOS/FileTransfer-Simulator.zip`。

若旧版 Android 开发包的签名与新版不同，系统会阻止覆盖安装。重新安装前请先备份应用数据。

## 第一次传输

> [!IMPORTANT]
> 请仅在可信局域网中使用。WebSocket 传输未经加密，设备连接后会自动接收文件。默认密码为空，建议在连接前设置密码。设备码可能包含该密码，请仅向可信人员展示。

1. 在两台设备上打开 FileTransfer，按提示授予文件或照片访问权限。传输大文件时，请尽量让移动端应用保持在前台。
2. 打开「设备管理」，选择「添加设备」，输入对方的 IP 地址和端口（默认 `9000`）。如果对方设置了密码，请一并输入。也可以在一台设备上打开「本机设备码」，用 iPhone、iPad 或 Android 设备的「扫一扫」连接。
3. 选中一台在线设备。选择文件或文件夹发送，也可以直接拖入窗口。发送文本时，在输入框中填写内容并点击「发送」。新收到的文本会覆盖上一条，点击「复制」后才会写入剪贴板。
4. 在传输队列中查看进度，打开「历史记录」按日期查找以前的任务。删除记录不会删除已保存的文件。

## 查看传输进度和已收文件

青色流光向右表示发送，紫色流光向左表示接收。即使没有选中发送目标，也能看到来件。双向传输时两条轨道分开显示。进度条只在已传部分扫光，暂停时停止流动。开启系统的减弱动态效果后，光点留在原位，亮度随时间变化。

从队列或历史记录打开已完成的接收任务，点击「查看文件」。收到单个文件时打开所在目录，收到一个文件夹时直接进入，多项任务打开接收时的保存目录。各端使用资源管理器、访达、系统「文件」或 Android 文件管理器。已存入手机或平板相册的任务仍显示「查看照片」。

[离线逐帧对照](流程图/五端传输动效对照.html) · [Windows](win/design/concepts/states/motion/win/motion-home.png) · [macOS](mac/design/concepts/states/motion/mac/motion-home.png) · [iPhone](iOS/design/concepts/states/motion/iOS/motion-home.png) · [iPad](iOS/design/concepts/states/motion/iPad/motion-home.png) · [Android](Android/design/concepts/states/motion/Android/motion-home.png)

## 传输规则

- 发送和接收合计**最多同时传输 10 个文件**，首页显示最近 100 个任务。传输中断后，重新连接原设备即可续传。手动暂停的任务由发送方继续。
- **文件夹按原目录结构传输**，保留空目录和以点开头的隐藏文件，无需压缩成 ZIP。应用使用 SHA-256 校验文件内容。任务完成前请保留源文件和接收端的临时文件。
- 桌面端和 Android 默认将文件保存到**下载目录**。iPhone 和 iPad 可在“文件”应用的“我的 iPhone”或“我的 iPad”中打开 `FileTransfer/Downloads`。可在「本机设置」中更改接收目录。
- 当任务中的所有文件均为支持的图片格式时，移动端会将图片保存到**系统相册**。只要任务中包含其他类型的文件，所有内容就会一起保存在接收目录中。

## 从源码构建

每个平台目录都是独立的 Go 模块，分别包含 `transfer/` 传输核心和 `artwork/` 资源。构建传输核心需要 Go 1.25 或更高版本。请在对应目录中执行命令。

| 目录 | 构建环境 | 构建方法 |
| --- | --- | --- |
| [win/](win/) | Windows x64、Go、Gio、Win32 | 先按 [Windows 构建说明](win/README.md#构建与回归)生成图标资源，再执行 `go build -trimpath -ldflags="-H=windowsgui -s -w" -o FileTransfer.exe .` |
| [mac/](mac/) | Go、Gio、AppKit、包含 macOS SDK 的 Xcode | `bash build.sh` |
| [iOS/](iOS/) | SwiftUI、包含 iOS SDK 的 Xcode | 首次构建或修改 Go 代码后先运行 `bash build-core.sh`，再打开 `FileTransfer.xcodeproj`，选择开发团队并运行 FileTransfer 方案。 |
| [Android/](Android/) | JDK 17、Android SDK 35、Build Tools 35.0.0、Bash、zip | 设置 `JAVA_HOME` 和 `ANDROID_HOME`。首次构建或修改 Go 代码后执行 `REBUILD_CORE=1 bash build.sh`，复用已有核心时执行 `bash build.sh`。 |

### 测试与贡献

请在每个改动过的平台目录中运行传输核心和资源映射测试。

```sh
go mod verify
go test ./transfer ./artwork
```

修改传输协议时，请核对四份传输核心，并在不同平台之间测试互传。提交 Pull Request 时请列出测试过的设备，涉及界面调整时请附上截图。报告问题时，请注明收发两端的平台和复现步骤，并隐去密码和设备码。

## 项目资料

- [业务流程图（PDF）](流程图/五端互传业务流程图.pdf) · [可编辑流程图](流程图/五端互传业务流程图.drawio) · [设备码协议](流程图/设备码协议.md)
- [静态下载站源码](transfer/) · [网站入口](transfer/index.html)
- 各端验收记录包括 [Windows](win/verification/README.md)、[macOS](mac/verification/README.md)、[iPhone 和 iPad](iOS/verification/README.md) 以及 [Android](Android/verification/README.md)

## 开源许可

FileTransfer 采用 [MIT 许可证](LICENSE)。第三方组件保留各自的许可条款，详见 [Windows](win/THIRD_PARTY.txt)、[macOS](mac/THIRD_PARTY.txt)、[iOS 与 iPadOS](iOS/THIRD_PARTY.txt)、[Android](Android/THIRD_PARTY.txt) 和 [Lucide 图标](transfer/assets/Lucide-LICENSE.txt) 的许可声明。
