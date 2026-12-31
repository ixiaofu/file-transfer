import AVFoundation
import Photos
import SwiftUI

struct PageFrame<Extra: View, Body: View>: View {
  let title: String
  @ViewBuilder let extra: () -> Extra
  @ViewBuilder let content: () -> Body
  var body: some View {
    VStack(spacing: 12) {
      HStack {
        Bar(title: title)
        extra().frame(minHeight: 44).foregroundStyle(Color.aqua)
      }.padding(.top, 4)
      ScrollView {
        LazyVStack(alignment: .leading, spacing: 12, content: content).padding(.bottom, 36)
      }.scrollDismissesKeyboard(.interactively)
    }.padding(.horizontal, 18).frame(maxWidth: 760)
  }
}
struct Search: View {
  @Binding var text: String
  var prompt: String
  var body: some View {
    HStack {
      Image(systemName: "magnifyingglass").foregroundStyle(Color.hint)
      TextField(prompt, text: $text).manualInput().autocorrectionDisabled()
      if !text.isEmpty {
        Button {
          text = ""
        } label: {
          Image(systemName: "xmark.circle.fill")
        }
      }
    }.field()
  }
}
struct PeerCell: View {
  @EnvironmentObject var s: Store
  let d: Peer
  @State private var confirm = false
  var body: some View {
    HStack(spacing: 10) {
      Button {
        s.pick(d)
      } label: {
        HStack {
          Art(d.Image).scaledToFit().frame(width: 48, height: 48)
          VStack(alignment: .leading, spacing: 4) {
            Text(d.Name).fontWeight(.medium).lineLimit(1)
            Text(d.Addr).caption().lineLimit(1).minimumScaleFactor(0.7)
          }
          Spacer()
          if s.screen.selected == d.ID {
            Image(systemName: "checkmark.circle.fill").foregroundStyle(Color.aqua)
          }
        }.contentShape(Rectangle())
      }.buttonStyle(.plain)
      if d.Online {
        Button {
          confirm = true
        } label: {
          Image(systemName: "minus.circle").frame(width: 44, height: 44)
        }.accessibilityLabel("断开连接")
      } else {
        Button("重连") { s.add(d) }.frame(minHeight: 44)
      }
    }.card(12)
      .confirmationDialog(
        "断开与 " + d.Name + " 的连接？未完成的任务将中断。", isPresented: $confirm, titleVisibility: .visible
      ) {
        Button("断开连接", role: .destructive) { s.execute("disconnect", ["id": d.ID]) }
      }
  }
}
struct PeerList: View {
  @EnvironmentObject var s: Store
  @State private var query = ""
  var body: some View {
    let list = s.screen.devices.filter {
      query.isEmpty || ($0.Name + " " + $0.Addr).localizedCaseInsensitiveContains(query)
    }
    Search(text: $query, prompt: "搜索设备名称或 IP")
    if list.isEmpty {
      ContentUnavailableView(
        query.isEmpty ? "暂无设备" : "没有匹配的设备", systemImage: "laptopcomputer.and.iphone",
        description: Text("使用对方的 IP 和端口建立连接"))
      Button("添加设备") { s.add() }.buttonStyle(ActionStyle())
    }
    ForEach([true, false], id: \.self) { online in
      let group = list.filter { $0.Online == online }
      if !group.isEmpty {
        Text((online ? "在线" : "离线") + " · \(group.count)").font(.headline).padding(.top, 6)
        ForEach(group) { d in PeerCell(d: d) }
      }
    }
  }
}
struct Devices: View {
  @EnvironmentObject var s: Store
  var body: some View {
    PageFrame(title: "设备管理") {
      Button("添加设备") { s.add() }
    } content: {
      HStack(spacing: 12) {
        Button {
          s.panel = .code
        } label: {
          Label("本机设备码", systemImage: "qrcode")
        }.buttonStyle(ActionStyle(primary: false))
        Button {
          s.panel = .scan
        } label: {
          Label("扫一扫", systemImage: "qrcode.viewfinder")
        }.buttonStyle(ActionStyle(primary: false))
      }
      PeerList()
      Text("本机地址").font(.headline).padding(.top)
      Button {
        s.copy(s.address)
      } label: {
        HStack {
          Text(s.address)
          Spacer()
          Image(systemName: "doc.on.doc")
        }.card()
      }.buttonStyle(.plain)
      Text("已连接 \(s.screen.devices.filter(\.Online).count) / 1000 · 选择设备后返回主页").caption()
    }
  }
}
struct PasswordField: View {
  @Binding var text: String
  let hint: String
  @State private var shown = false
  var body: some View {
    HStack {
      Group {
        if shown {
          TextField(hint, text: $text).manualInput()
        } else {
          SecureField(hint, text: $text).manualInput()
        }
      }
      .textInputAutocapitalization(.never).autocorrectionDisabled()
      Button {
        shown.toggle()
      } label: {
        Image(systemName: shown ? "eye.slash" : "eye").frame(width: 40, height: 44)
      }.accessibilityLabel(shown ? "隐藏密码" : "显示密码")
    }.field()
  }
}
struct AddPeer: View {
  @EnvironmentObject var s: Store
  var body: some View {
    VStack(alignment: .leading, spacing: 12) {
      HStack {
        Text("添加设备").font(.title2.bold())
        Spacer()
        Button("取消") { s.panel = nil }
      }
      Text("IP 地址")
      TextField("请输入对方 IP", text: $s.ip).manualInput().keyboardType(.numbersAndPunctuation)
        .autocorrectionDisabled().field()
      Text("端口")
      TextField("9000", text: $s.port).manualInput().keyboardType(.numberPad).field()
      Text("连接密码（选填）")
      PasswordField(text: $s.secret, hint: "对方未设置密码时留空")
      Text("仅记住设备地址，不保存对方密码。").caption()
      Button(s.connecting ? "正在连接…" : "连接设备") { s.connect() }.buttonStyle(ActionStyle()).disabled(
        s.ip.isEmpty || s.connecting)
    }
  }
}
struct History: View {
  @EnvironmentObject var s: Store
  @State private var query = ""
  @State private var confirm = false
  var body: some View {
    let groups = Dictionary(
      grouping: s.transfers.rows.filter {
        query.isEmpty || ($0.title + " " + $0.name).localizedCaseInsensitiveContains(query)
      }, by: { Calendar.current.startOfDay(for: $0.date) })
    PageFrame(title: "历史记录") {
      Button("清空") { confirm = true }.disabled(!s.transfers.canDelete)
        .confirmationDialog(
          "清空所有已结束的记录？已保存的文件和照片不会删除。", isPresented: $confirm, titleVisibility: .visible
        ) { Button("清空记录", role: .destructive) { s.execute("delete") } }
    } content: {
      Search(text: $query, prompt: "搜索文件或设备")
      if groups.isEmpty {
        ContentUnavailableView(
          query.isEmpty ? "暂无历史记录" : "没有匹配的任务", systemImage: "clock.arrow.circlepath")
      }
      ForEach(groups.keys.sorted(by: >), id: \.self) { date in
        Text(
          Calendar.current.isDateInToday(date)
            ? "今天" : date.formatted(date: .abbreviated, time: .omitted)
        ).font(.headline).padding(.top, 6)
        Jobs(jobs: groups[date] ?? [])
      }
    }
  }
}
struct LocalSettings: View {
  @EnvironmentObject var s: Store
  var body: some View {
    PageFrame(title: "本机设置") {
      Button("保存") { s.save() }
    } content: {
      HStack(alignment: .center, spacing: 12) {
        Button {
          s.panel = .address
        } label: {
          VStack(alignment: .leading, spacing: 10) {
            Label("本机 · " + s.model, systemImage: s.model == "iPad" ? "ipad" : "iphone").font(
              .headline)
            Label(s.address, systemImage: "network").lineLimit(1).minimumScaleFactor(0.75)
          }.frame(maxWidth: .infinity, alignment: .leading).contentShape(Rectangle())
        }.buttonStyle(.plain)
        Button {
          s.copy(s.address)
        } label: {
          Image(systemName: "doc.on.doc").frame(width: 44, height: 44)
        }.accessibilityLabel("复制地址")
      }.card()
      Text("连接设置").font(.headline).padding(.top, 4)
      VStack(alignment: .leading, spacing: 10) {
        Text("监听端口")
        TextField("9000", text: $s.localPort).manualInput().keyboardType(.numberPad).field()
        Text("本机密码（选填）")
        PasswordField(text: $s.localSecret, hint: s.screen.password ? "已设置，留空保持不变" : "未设置")
          .disabled(s.removePassword)
        if s.screen.password { Toggle("移除本机密码", isOn: $s.removePassword) }
        Text("密码更改仅对新连接生效。").caption()
      }.card()
      Text("文件接收").font(.headline).padding(.top, 4)
      VStack(alignment: .leading, spacing: 14) {
        Button {
          s.panel = .directory
        } label: {
          HStack {
            Text("保存位置")
            Spacer()
            Text(URL(fileURLWithPath: s.folder).lastPathComponent).lineLimit(1).caption()
            Image(systemName: "chevron.right")
          }.frame(minHeight: 44)
        }
        if s.folder != Store.downloads.path {
          Button("恢复默认下载目录") { s.chooseFolder(Store.downloads) }
        }
        Divider()
        Button {
          s.panel = .access
        } label: {
          HStack {
            Text("管理访问权限")
            Spacer()
            Image(systemName: "chevron.right")
          }.frame(minHeight: 44)
        }
        Text("纯图片任务自动保存到相册。其余文件默认存放在“文件”中的本机 FileTransfer / Downloads。更换目录仅影响新任务。").caption()
      }.card()
      if !s.screen.ready { Text(s.screen.problem).foregroundStyle(Color.salmon) }
    }
  }
}
struct Access: View {
  @EnvironmentObject var s: Store
  var body: some View {
    VStack(alignment: .leading, spacing: 18) {
      Text("管理访问权限").font(.title2.bold())
      Text(s.allowed ? "访问条件已就绪。请确认端口可用。" : "完成以下授权后才能使用传输功能。").caption()
      row("照片 · 完全访问", s.photosOK)
      row("文件 · 下载目录", s.folderOK)
      row("本地网络", s.networkOK)
      CameraPermissionRow()
      if !s.folderOK {
        Button("恢复默认下载目录") { s.chooseFolder(Store.downloads) }.buttonStyle(ActionStyle())
        Button("重新选择文件夹") { s.panel = .directory }.buttonStyle(ActionStyle(primary: false))
      }
      if !s.photosOK || !s.networkOK {
        Button("打开系统设置") {
          if let url = URL(string: UIApplication.openSettingsURLString) {
            UIApplication.shared.open(url)
          }
        }.buttonStyle(ActionStyle())
      }
      Button("重新检查") { Task { await s.authorize() } }.buttonStyle(ActionStyle(primary: false))
      if s.allowed && !s.screen.ready {
        Button("修改端口") {
          s.panel = nil
          s.path = [.settings]
        }
      }
    }
  }
  func row(_ label: String, _ ok: Bool) -> some View {
    HStack {
      Text(label)
      Spacer()
      Text(ok ? "可用" : "需要授权").foregroundStyle(ok ? Color.mint : .orange)
    }.frame(minHeight: 36)
  }
}
struct Details: View {
  @EnvironmentObject var s: Store
  let id: String
  @State private var confirm = false
  @State private var showAlbum = false
  @State private var openingFiles = false
  var body: some View {
    PageFrame(title: "任务详情") {
    } content: {
      if let j = s.transfers.rows.first(where: { $0.id == id })?.value {
        let d = s.screen.devices.first { $0.ID == j.Peer }
        HStack {
          figure(j.Items.first?.Image ?? "file/generic.png", j.Title)
          Spacer()
          figure(d?.Image ?? "device/generic.png", j.Name)
        }.frame(height: 165).background {
          Stream(sending: j.Sent && j.active, receiving: !j.Sent && j.active, detail: true)
        }
        VStack(spacing: 8) {
          Text(j.active ? (j.Sent ? "正在发送" : "正在接收") : j.State).font(.title2.bold())
            .foregroundStyle(j.color)
          Text(
            j.complete
              ? (j.Album ? "已保存到系统相册" : j.Sent ? "对方已确认保存" : "已保存到接收目录")
              : j.active ? speed(j.Rate) : j.Reason
          ).caption()
        }.multilineTextAlignment(.center).frame(maxWidth: .infinity)
        actions(j, d)
        Text((j.Items.count > 1 || j.Items.first?.Dir == true) ? "文件夹进度" : "文件进度").font(.headline)
          .padding(.top, 10)
        VStack(spacing: 12) {
          HStack {
            Text(sizeString(j.Bytes) + " / " + sizeString(j.Total))
            Spacer()
            Text("\(Int(j.progress*100))%")
          }
          Meter(
            progress: j.progress, color: j.color, active: j.active,
            finished: j.complete ? j.Finished : 0)
        }.card()
        Text(
          (j.Sent ? "发送至 " : "接收自 ") + j.Name + "  ·  "
            + j.date.formatted(date: .abbreviated, time: .shortened)
        ).caption()
        ForEach(j.Items) { f in
          HStack {
            Art(f.Image).scaledToFit().frame(width: 38, height: 38)
            VStack(alignment: .leading) {
              Text(!j.Sent && !f.Local.isEmpty ? f.Local : f.Path).font(.subheadline).lineLimit(2)
                .truncationMode(.middle)
              if !f.Dir { Text(sizeString(f.Offset) + " / " + sizeString(f.Size)).caption() }
              if f.Size > 0 && !f.Done {
                Meter(
                  progress: Double(f.Offset) / Double(f.Size), color: j.color,
                  active: j.active && f.Offset > 0)
              }
            }
            Spacer()
            Text(
              f.Done
                ? (f.Dir ? "已创建" : j.Album && !j.complete ? "待入册" : "传输完成")
                : f.Offset == 0 && j.active ? "排队中" : j.State
            ).caption()
          }.card(12)
        }
        if j.ended {
          Button("删除记录", role: .destructive) { confirm = true }.frame(
            maxWidth: .infinity, minHeight: 48
          )
          .confirmationDialog("只删除记录，保留已保存内容", isPresented: $confirm, titleVisibility: .visible) {
            Button("删除", role: .destructive) {
              s.execute("delete", ["id": j.ID]) { if !s.path.isEmpty { s.path.removeLast() } }
            }
          }
        }
      } else {
        ContentUnavailableView("记录不存在", systemImage: "doc")
      }
    }.sheet(isPresented: $showAlbum) {
      AlbumGrid(id: id).scrollIndicators(.hidden, axes: .vertical)
    }
  }
  func figure(_ icon: String, _ name: String) -> some View {
    VStack {
      Art(icon).scaledToFit().frame(width: 105, height: 105).background(alignment: .bottom) {
        Halo().frame(width: 112, height: 30).offset(y: 6)
      }
      Text(name).font(.subheadline.bold()).lineLimit(1).truncationMode(.middle)
    }.frame(maxWidth: 165)
  }
  @ViewBuilder func actions(_ j: Job, _ d: Peer?) -> some View {
    if j.complete && !j.Sent {
      Button(j.Album ? "查看照片" : "查看文件") {
        if j.Album {
          showAlbum = true
        } else {
          guard !openingFiles else { return }
          openingFiles = true
          Task {
            defer { openingFiles = false }
            await s.viewReceivedFiles(j.ID)
          }
        }
      }.buttonStyle(ActionStyle()).disabled(openingFiles)
    } else if j.Sent && (j.active || j.State == "排队中") {
      Button("暂停发送") { s.execute("pause", ["id": j.ID]) }.buttonStyle(ActionStyle(primary: false))
    } else if ["传输失败", "传输中断", "已暂停"].contains(j.State) {
      if j.State == "已暂停" && !j.Sent {
        Text("等待发送方继续").caption()
      } else {
        Button(d?.Online == true ? (j.State == "已暂停" ? "继续发送" : "恢复") : "重新连接") {
          if d?.Online == true { s.execute("resume", ["id": j.ID]) } else { s.add(d) }
        }.buttonStyle(ActionStyle())
      }
    }
  }
}
struct AlbumGrid: View {
  let id: String
  @State private var assets = [PHAsset]()
  var body: some View {
    ScrollView {
      if assets.isEmpty { ContentUnavailableView("照片已移除或不可访问", systemImage: "photo") }
      LazyVGrid(columns: [GridItem(.adaptive(minimum: 145))]) {
        ForEach(assets, id: \.localIdentifier) { item in AlbumImage(item: item) }
      }
    }.padding().onAppear {
      let ids = UserDefaults.standard.stringArray(forKey: "album." + id) ?? []
      PHAsset.fetchAssets(withLocalIdentifiers: ids, options: nil).enumerateObjects { a, _, _ in
        assets.append(a)
      }
    }
  }
}
struct AlbumImage: View {
  let item: PHAsset
  @State private var img: UIImage?
  var body: some View {
    Group { if let img { Image(uiImage: img).resizable().scaledToFit() } else { ProgressView() } }
      .frame(height: 150).onAppear {
        PHImageManager.default().requestImage(
          for: item, targetSize: CGSize(width: 620, height: 620), contentMode: .aspectFit,
          options: nil
        ) { value, _ in img = value }
      }
  }
}
struct SheetBody: View {
  @EnvironmentObject var s: Store
  var item: Panel
  var body: some View {
    switch item {
    case .code: LocalCode()
    case .scan: ScanPanel()
    case .files, .folders, .directory:
      FilePicker(mode: item) { urls in
        s.panel = nil
        if item.id == "directory" {
          if let url = urls.first { s.chooseFolder(url) }
        } else {
          s.sendFiles(urls, to: s.pickID)
        }
      }.ignoresSafeArea()
    case .photos:
      PhotoPicker { ps in
        s.panel = nil
        s.sendFiles(providers: ps, to: s.pickID)
      }.ignoresSafeArea()
    case .browse:
      // Browsing a received folder must never send the selected file or change settings.
      FilePicker(mode: item) { _ in
        if case .browse = s.panel { s.panel = nil }
      }.ignoresSafeArea()
    default:
      ScrollView {
        VStack(alignment: .leading, spacing: 16) {
          switch item {
          case .add: AddPeer()
          case .access: Access()
          case .peers:
            Text("选择设备").font(.title2.bold())
            PeerList()
            Button("管理设备") {
              s.panel = nil
              s.path = [.devices]
            }.buttonStyle(ActionStyle(primary: false))
          case .sources:
            Text("发送至 " + (s.screen.target?.Name ?? "")).font(.headline)
            Button("从相册选择") { s.panel = .photos }.buttonStyle(ActionStyle())
            Button("从文件选择") { s.panel = .files }.buttonStyle(ActionStyle(primary: false))
            Button("取消") { s.panel = nil }.frame(maxWidth: .infinity, minHeight: 44)
          case .address:
            Text("切换显示地址").font(.headline)
            ForEach(s.addresses, id: \.self) { address in
              Button(address) { s.execute("apply", ["address": address]) { s.panel = nil } }
                .buttonStyle(ActionStyle(primary: false))
            }
          default: EmptyView()
          }
        }.padding(24).padding(.top, 12)
      }.scrollDismissesKeyboard(.interactively).presentationDetents(
        item.id == "sources" ? [.height(310)] : [.large])
    }
  }
}

private func cameraSettings() {
  if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) }
}
struct CameraPermissionRow: View {
  @Environment(\.scenePhase) private var phase
  @State private var status = AVCaptureDevice.authorizationStatus(for: .video)
  var body: some View {
    HStack {
      Text("相机 · 仅扫一扫")
      Spacer()
      Button(status == .authorized ? "已授权" : status == .notDetermined ? "去授权" : "打开设置") {
        if status == .notDetermined {
          Task {
            _ = await AVCaptureDevice.requestAccess(for: .video)
            status = AVCaptureDevice.authorizationStatus(for: .video)
          }
        } else {
          cameraSettings()
        }
      }.frame(minHeight: 44)
    }.onChange(of: phase) { _, p in
      if p == .active { status = AVCaptureDevice.authorizationStatus(for: .video) }
    }
  }
}
struct LocalCode: View {
  @EnvironmentObject var s: Store
  @Environment(\.scenePhase) var phase
  @State private var password = ""
  @State private var img: UIImage?
  @State private var problem = ""
  @State private var busy = false
  @State private var generation = UUID()
  private func reset() {
    generation = UUID()
    img = nil
    password = ""
    busy = false
    problem = ""
  }
  private func generate() {
    guard !busy else { return }
    let secret = password
    let ip = String(s.address.split(separator: ":").first ?? "")
    let ticket = generation
    password = ""
    busy = true
    problem = ""
    Task {
      defer { if generation == ticket { busy = false } }
      do {
        let bytes = try await Task.detached {
          let data = try Core.request("code", ["ip": ip, "secret": secret])
          let r = try JSONDecoder().decode([String: String].self, from: data)
          guard let b = Data(base64Encoded: r["image"] ?? "") else { throw Failure("生成失败") }
          return b
        }.value
        if generation == ticket { img = UIImage(data: bytes) }
      } catch { if generation == ticket { problem = error.localizedDescription } }
    }
  }
  var body: some View {
    ScrollView {
      VStack(spacing: 18) {
        Text("本机设备码").font(.title2.bold())
        if let img {
          Image(uiImage: img).interpolation(.none).resizable().scaledToFit().frame(maxWidth: 300)
            .clipShape(RoundedRectangle(cornerRadius: 14)).accessibilityLabel("设备二维码")
          Text(s.address).monospacedDigit().font(.headline)
          Text(s.screen.password ? "含连接密码，仅向可信设备展示" : "使用 FileTransfer 扫一扫连接").foregroundStyle(
            s.screen.password ? Color.orange : Color.hint)
        } else if s.screen.password {
          Text("请输入已保存的本机密码").caption()
          SecureField("本机密码", text: $password).manualInput().field().textContentType(.password)
          Text("扫码者将获得密码，仅向可信设备展示").foregroundStyle(.orange)
          Button("显示设备码") { generate() }.buttonStyle(ActionStyle()).disabled(
            busy || password.isEmpty)
        }
        if !problem.isEmpty { Text(problem).foregroundStyle(Color.salmon) }
        if busy { ProgressView() }
        Button("关闭") { s.panel = nil }.buttonStyle(ActionStyle(primary: false))
      }.padding(24).padding(.top, 16).multilineTextAlignment(.center)
    }.presentationDetents([.height(570), .large])
      .task(id: s.address) {
        reset()
        if !s.screen.password { generate() }
      }
      .onDisappear { reset() }
      .onChange(of: phase) { _, p in
        if p != .active { reset() } else if !s.screen.password { generate() }
      }
  }
}
struct ScanPanel: View {
  @EnvironmentObject var s: Store
  @Environment(\.scenePhase) var phase
  @State private var authorized = false
  @State private var problem = ""
  @State private var blocked = false
  @State private var started = false
  @State private var busy = false
  private func permission() async {
    let permission = AVCaptureDevice.authorizationStatus(for: .video)
    if permission == .notDetermined {
      authorized = await AVCaptureDevice.requestAccess(for: .video)
    } else {
      authorized = permission == .authorized
      if !authorized && !started { cameraSettings() }
    }
    started = true
  }
  private func read(_ text: String) {
    guard !blocked, !busy else { return }
    blocked = true
    busy = true
    Task {
      defer { busy = false }
      do {
        try await Core.perform("scan", ["text": text])
        await s.refresh()
        s.panel = nil
        s.path = []
        s.toast("扫码成功，已选中设备")
      } catch {
        problem = error.localizedDescription
        await s.refresh()
      }
    }
  }
  var body: some View {
    ScrollView {
      VStack(spacing: 20) {
        Text("扫一扫").font(.title2.bold())
        if authorized {
          if busy {
            ProgressView("正在连接设备…")
          } else if !blocked {
            LiveCode(
              read: read,
              failed: {
                problem = "相机不可用，请检查设备或手动添加"
                blocked = true
              }
            )
            .aspectRatio(1, contentMode: .fit).frame(maxWidth: 360).clipShape(
              RoundedRectangle(cornerRadius: 22)
            )
            .overlay(RoundedRectangle(cornerRadius: 22).stroke(Color.aqua, lineWidth: 2))
            Text("将 FileTransfer 设备码放入框内").caption()
          } else {
            Text(problem).foregroundStyle(.orange)
            Button("重新扫描") {
              blocked = false
              problem = ""
            }.buttonStyle(ActionStyle())
          }
        } else if started {
          Text("相机仅用于读取设备码，不授权也可手动添加和收发文件。").multilineTextAlignment(.center)
          Button("打开系统设置") { cameraSettings() }.buttonStyle(ActionStyle())
        } else {
          ProgressView()
        }
        Button("取消") { s.panel = nil }.buttonStyle(ActionStyle(primary: false)).disabled(busy)
      }.padding(24).padding(.top, 16)
    }.task { await permission() }.onChange(of: phase) { _, p in
      if p == .active && started {
        authorized = AVCaptureDevice.authorizationStatus(for: .video) == .authorized
      }
    }
    .interactiveDismissDisabled(busy)
  }
}
private final class Preview: UIView, AVCaptureMetadataOutputObjectsDelegate {
  override class var layerClass: AnyClass { AVCaptureVideoPreviewLayer.self }
  let session = AVCaptureSession(), queue = DispatchQueue(label: "FileTransfer.QR")
  var receive: ((String) -> Void)?
  func metadataOutput(
    _ output: AVCaptureMetadataOutput, didOutput objects: [AVMetadataObject],
    from connection: AVCaptureConnection
  ) {
    guard let code = objects.first as? AVMetadataMachineReadableCodeObject, code.type == .qr,
      let text = code.stringValue
    else { return }
    let f = receive
    receive = nil
    f?(text)
  }
}
private struct LiveCode: UIViewRepresentable {
  let read: (String) -> Void, failed: () -> Void
  func makeUIView(context: Context) -> Preview {
    let view = Preview()
    view.receive = read
    let s = view.session
    guard let c = AVCaptureDevice.default(for: .video),
      let input = try? AVCaptureDeviceInput(device: c), s.canAddInput(input)
    else {
      DispatchQueue.main.async { failed() }
      return view
    }
    s.addInput(input)
    let output = AVCaptureMetadataOutput()
    guard s.canAddOutput(output) else {
      DispatchQueue.main.async { failed() }
      return view
    }
    s.addOutput(output)
    guard output.availableMetadataObjectTypes.contains(.qr) else {
      DispatchQueue.main.async { failed() }
      return view
    }
    output.setMetadataObjectsDelegate(view, queue: .main)
    output.metadataObjectTypes = [.qr]
    let layer = view.layer as! AVCaptureVideoPreviewLayer
    layer.session = s
    layer.videoGravity = .resizeAspectFill
    view.queue.async { s.startRunning() }
    return view
  }
  static func dismantleUIView(_ uiView: Preview, coordinator: ()) {
    uiView.receive = nil
    let session = uiView.session
    uiView.queue.async { session.stopRunning() }
  }
  func updateUIView(_ uiView: Preview, context: Context) {}
}
