# FileTransfer

[![Windows 10 x64](assets/badges/windows.svg)](win/README.md)
[![macOS 13+](assets/badges/macos.svg)](mac/README.md)
[![iOS 17+](assets/badges/ios.svg)](iOS/README.md)
[![iPadOS 17+](assets/badges/ipados.svg)](iOS/README.md)
[![Android 11+ ARM64](assets/badges/android.svg)](Android/README.md)

**English** · [简体中文](README.zh-CN.md) · [MIT License](LICENSE)

Send files, folders, and multiline text directly between Windows, macOS, iPhone, iPad, and Android devices on the same local network. Every device can send and receive. No account or central server is required.

![FileTransfer on Windows showing simultaneous uploads and downloads](win/design/concepts/states/motion/win/motion-home.png)

[macOS preview](transfer/assets/mac.png) · [iPhone](transfer/assets/iphone-01.png) · [iPad](transfer/assets/ipad-01.png) · [Android](Android/verification/layout-phone-active.png) · [Transfer animation](win/verification/transfer.gif)

## Installation packages

The app and platform guides use Simplified Chinese. Git excludes local builds. See [Build from source](#build-from-source) and the [LAN publishing guide](SERVER.md).

| Platform | Local output | Installation |
| --- | --- | --- |
| [Windows x64](win/README.md) | `win/FileTransfer.exe` | Run the standalone executable. This build is unsigned. |
| [macOS 13+](mac/README.md) | `mac/FileTransfer-macOS.zip` | Extract the universal app for Apple silicon and Intel. It is ad hoc signed and has not been notarized. |
| [iOS 17+ and iPadOS 17+](iOS/README.md) | `iOS/FileTransfer.ipa` | One development-signed build for both devices. Only devices covered by its provisioning profile can install it. For other devices, build with your own signing team in Xcode. |
| [Android 11+ on ARM64](Android/README.md) | `Android/FileTransfer.apk` | Install the development-signed APK on a phone or tablet. |

Publishing generates `transfer/downloads/SHA256.txt`. The iOS Simulator package for Apple silicon is `iOS/FileTransfer-Simulator.zip`.

If an older development APK was signed with a different key, Android blocks in-place updates. Back up app data before reinstalling.

## First transfer

> [!IMPORTANT]
> Use FileTransfer only on a trusted network. WebSocket traffic is unencrypted, and connected devices automatically accept incoming files. The default password is empty. Set a password before connecting and share your device QR code only with trusted people, since it can contain that password.

1. Open FileTransfer on both devices and grant the requested file or photo access. Keep the mobile app in the foreground during large transfers.
2. Open **设备管理** (Devices). Choose **添加设备** (Add device) and enter the other device's IP address, port (default `9000`), and password if set. Alternatively, display **本机设备码** (Device QR code) on either device and use **扫一扫** (Scan) on an iPhone, iPad, or Android device.
3. Select one online device. Send files or a folder, drag items into the window, or enter text and press **发送** (Send). Received text replaces the previous message. Use **复制** (Copy) to put it on the clipboard.
4. Check the queue for progress. Open **历史记录** (History) to find older transfers by date. Deleting a record leaves the saved files intact.

## Reading a transfer

Cyan particles travel to the right when sending. Violet particles travel to the left when receiving, even if you have not selected a destination. Simultaneous transfers use two lanes. The highlight stays within the transferred portion of the progress bar. Pausing a task stops the flow. With reduced motion enabled, the dots pulse in place.

Open a completed incoming task from the queue or history and choose **查看文件** (View files). A single file opens its containing folder, a received folder opens directly, and multiple items open the original destination. The app uses Explorer, Finder, Files, or the Android file manager. Mobile photo imports retain **查看照片** (View photos).

[Compare native frames offline](流程图/五端传输动效对照.html) · [Windows](win/design/concepts/states/motion/win/motion-home.png) · [macOS](mac/design/concepts/states/motion/mac/motion-home.png) · [iPhone](iOS/design/concepts/states/motion/iOS/motion-home.png) · [iPad](iOS/design/concepts/states/motion/iPad/motion-home.png) · [Android](Android/design/concepts/states/motion/Android/motion-home.png)

## Transfer behavior

- **Queue and recovery.** Uploads and downloads share 10 file slots. The home screen shows the latest 100 tasks. Reconnect to the same device to resume an interrupted transfer. The sender resumes manually paused tasks.
- **Folders and integrity.** FileTransfer preserves empty directories and dotfiles without creating a ZIP archive. It verifies file contents with SHA-256. Keep source files and partial downloads in place until the transfer finishes.
- **Save locations.** Desktop and Android builds default to the downloads folder. In the Files app, open `FileTransfer/Downloads` under On My iPhone or On My iPad. Change the destination in **本机设置** (Settings).
- **Mobile photos.** If every file in a transfer is a supported image, the mobile app saves them to the system photo library. Mixed transfers stay together in the selected folder.

## Build from source

Each platform directory is a separate Go module with its own `transfer/` core and `artwork/` resources. Use Go 1.25 or later to build the core. Run each command from the indicated directory.

| Directory | Toolchain | Build |
| --- | --- | --- |
| [win/](win/) | Go, Gio, Win32 on Windows x64 | Generate the icon resource using the [Windows guide](win/README.md#构建与回归), then run `go build -trimpath -ldflags="-H=windowsgui -s -w" -o FileTransfer.exe .` |
| [mac/](mac/) | Go, Gio, AppKit, Xcode with the macOS SDK | `bash build.sh` |
| [iOS/](iOS/) | SwiftUI, Xcode with the iOS SDK | Run `bash build-core.sh` before the first build and after Go changes. Open `FileTransfer.xcodeproj`, select your team and run the FileTransfer scheme. |
| [Android/](Android/) | JDK 17, Android SDK 35, Build Tools 35.0.0, Bash, zip | Set `JAVA_HOME` and `ANDROID_HOME`. Run `REBUILD_CORE=1 bash build.sh` for the first build and after Go changes. Use `bash build.sh` to reuse the local core. |

### Tests and contributing

Run the core and artwork tests in each platform directory you change.

```sh
go mod verify
go test ./transfer ./artwork
```

For protocol changes, check all four copies of the core and test transfers between different platforms. In a pull request, list the devices tested and include screenshots for UI changes. When reporting a bug, include the sending and receiving platforms and steps to reproduce it. Omit passwords and device QR codes.

## Project resources

- [Transfer flows (PDF)](流程图/五端互传业务流程图.pdf) · [Editable diagrams](流程图/五端互传业务流程图.drawio) · [Device QR format](流程图/设备码协议.md)
- [Static download site](transfer/) · [Site entry point](transfer/index.html)
- Verification reports for [Windows](win/verification/README.md), [macOS](mac/verification/README.md), [iPhone and iPad](iOS/verification/README.md), and [Android](Android/verification/README.md)

## License

FileTransfer is distributed under the [MIT License](LICENSE). Third-party components retain their own licenses. See the notices for [Windows](win/THIRD_PARTY.txt), [macOS](mac/THIRD_PARTY.txt), [iOS and iPadOS](iOS/THIRD_PARTY.txt), [Android](Android/THIRD_PARTY.txt), and [Lucide icons](transfer/assets/Lucide-LICENSE.txt).
