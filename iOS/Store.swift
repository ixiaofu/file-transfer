import Network
import Observation
import Photos
import SwiftUI

struct Settings: Decodable, Equatable {
  var Port = 9000, Folder = "", Address = ""
}
struct Peer: Decodable, Identifiable, Equatable {
  var ID, Name, Model, Addr, Image: String
  var Online: Bool
  var id: String { self.ID }
}
struct Entry: Decodable, Identifiable, Equatable {
  var Path, Image, Local: String
  var Size, Offset: Int64
  var Dir, Done: Bool
  var id: String { Path }
}
struct Job: Decodable, Identifiable, Equatable {
  var ID, Peer, Name, Title, State, Reason, Folder: String
  var Album, Sent: Bool
  var Created, Finished, Rate, Total, Bytes: Int64
  var Items: [Entry]
  var id: String { self.ID }
  var active: Bool { State == "传输中" }
  var complete: Bool { State == "传输完成" }
  var ended: Bool { complete || State == "传输失败" }
  var date: Date { Date(timeIntervalSince1970: Double(Created) / 1000) }
  var progress: Double { complete ? 1 : Double(Bytes) / Double(max(1, Total)) }
  var color: Color {
    complete
      ? Flow.green : active ? (Sent ? Flow.cyan : Flow.violet) : State == "传输失败" ? .salmon : .orange
  }
}
struct Screen: Decodable, Equatable {
  var config = Settings(), ready = false, password = false, problem = ""
  var devices: [Peer] = [], tasks: [Job] = []
  var slots = 0, selected = "", text = "", from = "", notice = "", noticeID = 0
  var target: Peer? { devices.first { $0.ID == selected } }
}
// Only a row and the open detail screen observe its progress. Navigation,
// text editing and the history index do not depend on byte counters.
@Observable final class LiveJob: Identifiable {
  let id: String
  let title: String
  let name: String
  let date: Date
  var value: Job
  init(_ job: Job) {
    id = job.ID
    title = job.Title
    name = job.Name
    date = job.date
    value = job
  }
}

struct Traffic: Equatable {
  var sending = false, receiving = false, other = false
  var up: Int64 = 0, down: Int64 = 0, finished: Int64 = 0
  var idle: Bool { !sending && !receiving }

  init(_ screen: Screen = Screen()) {
    var found = false
    for job in screen.tasks {
      let selected = job.Peer == screen.selected
      if selected && !found {
        found = true
        if job.complete { finished = job.Finished }
      }
      guard job.active else { continue }
      if !job.Sent {
        receiving = true
        other = other || !selected
        down += job.Rate
      } else if selected {
        sending = true
        up += job.Rate
      }
    }
  }
}

// Build the diff off the main actor, including comparisons of folder manifests.
struct TransferUpdate {
  let next: Screen
  let metadataChanged, rebuildIndex, canDelete, prune: Bool
  let changed: [Int]
  let traffic: Traffic
  init(_ next: Screen, after previous: Screen) {
    self.next = next
    var a = previous
    var b = next
    a.tasks = []
    b.tasks = []
    a.slots = 0
    b.slots = 0
    metadataChanged = a != b
    traffic = Traffic(next)
    canDelete = next.tasks.contains(where: { $0.ended })
    rebuildIndex = !previous.tasks.elementsEqual(next.tasks) {
      $0.ID == $1.ID && $0.Title == $1.Title && $0.Name == $1.Name && $0.Created == $1.Created
    }
    if rebuildIndex {
      changed = []
      let completed = Set(previous.tasks.lazy.filter { $0.Sent && $0.complete }.map(\.ID))
      prune = next.tasks.contains { $0.Sent && $0.complete && !completed.contains($0.ID) }
    } else {
      let dirty = next.tasks.indices.filter { previous.tasks[$0] != next.tasks[$0] }
      changed = dirty
      prune = dirty.contains {
        next.tasks[$0].Sent && next.tasks[$0].complete && !previous.tasks[$0].complete
      }
    }
  }
}

@Observable final class TransferFeed {
  private(set) var rows: [LiveJob] = []
  private(set) var traffic = Traffic()
  private(set) var slots = 0
  private(set) var canDelete = false
  func apply(_ update: TransferUpdate) {
    if update.rebuildIndex {
      let prior = Dictionary(uniqueKeysWithValues: rows.map { ($0.id, $0) })
      rows = update.next.tasks.map { job in
        guard let row = prior[job.ID], row.title == job.Title, row.name == job.Name,
          row.date == job.date
        else { return LiveJob(job) }
        if row.value != job { row.value = job }
        return row
      }
    } else {
      for index in update.changed { rows[index].value = update.next.tasks[index] }
    }
    if traffic != update.traffic { traffic = update.traffic }
    if slots != update.next.slots { slots = update.next.slots }
    if canDelete != update.canDelete { canDelete = update.canDelete }
  }
}

enum Page: Hashable {
  case devices, history, settings
  case detail(String)
}
enum Panel: Identifiable {
  case code, scan, access, peers, address, add, sources, files, folders, directory, photos
  case browse(URL)
  var id: String { String(describing: self) }
}
struct Failure: LocalizedError {
  let errorDescription: String?
  init(_ text: String) { errorDescription = text }
}
enum Core {
  static func request(_ op: String, _ args: [String: Any] = [:]) throws -> Data {
    var request = args
    request["op"] = op
    let json = try JSONSerialization.data(withJSONObject: request)
    guard let raw = String(decoding: json, as: UTF8.self).withCString({ FTRequest($0) }) else {
      throw Failure("传输服务不可用")
    }
    defer { free(raw) }
    let data = Data(bytes: raw, count: strlen(raw))
    if data.starts(with: #"{"error":"#.utf8),
      let msg = try? JSONDecoder().decode([String: String].self, from: data)["error"]
    {
      throw Failure(msg)
    }
    return data
  }
  static func perform(_ op: String, _ args: [String: Any] = [:]) async throws {
    _ = try await Task.detached(priority: .userInitiated) { try request(op, args) }.value
  }
}
@MainActor
final class Store: ObservableObject {
  private(set) var screen = Screen()
  let transfers = TransferFeed()

  func apply(_ update: TransferUpdate) {
    if update.metadataChanged { objectWillChange.send() }
    screen = update.next
    transfers.apply(update)
  }
  @Published var path: [Page] = [] {
    willSet { if newValue != path { endTextEditing() } }
  }
  @Published var panel: Panel? {
    willSet { if newValue?.id != panel?.id { endTextEditing() } }
  }
  @Published var draft = ""
  @Published var inbox = false
  @Published var feedback = ""
  @Published var banner = ""
  @Published var error = ""
  @Published var ip = ""
  @Published var port = "9000"
  @Published var secret = ""
  @Published var connecting = false
  @Published var sending = false
  @Published var scanning = false
  @Published var localPort = "9000"
  @Published var localSecret = ""
  @Published var removePassword = false
  @Published var folder = ""
  @Published var addresses = [String]()
  @Published var photosOK = false
  @Published var folderOK = false
  @Published var networkOK = false
  @Published var checking = true
  @Published var messageUnread = false
  var browser: NWBrowser?
  var scope: URL?
  private var toastID = UUID(), started = false, refreshing = false
  private var applied = false
  private var backgroundID = UIBackgroundTaskIdentifier.invalid
  private var wasOnline = [Peer]()
  var pickID = ""
  private var ranScenario = false
  let model = UIDevice.current.userInterfaceIdiom == .pad ? "iPad" : "iPhone"
  static let root = URL.applicationSupportDirectory.appending(
    path: "FileTransfer", directoryHint: .isDirectory)
  static let downloads = URL.documentsDirectory.appending(
    path: "Downloads", directoryHint: .isDirectory)
  var address: String {
    (addresses.contains(screen.config.Address)
      ? screen.config.Address : addresses.first ?? "127.0.0.1") + ":" + String(screen.config.Port)
  }
  var canSend: Bool { screen.ready && screen.target?.Online == true }
  var allowed: Bool { folderOK && networkOK && photosOK }
  var detail: String {
    if case .detail(let key) = path.last { return key }
    return ""
  }
  func toast(_ s: String) {
    let id = UUID()
    toastID = id
    banner = s
    Task {
      try? await Task.sleep(for: .seconds(3))
      if toastID == id { banner = "" }
    }
  }
  func copy(_ text: String) {
    UIPasteboard.general.string = text
    toast("已复制")
  }
  func run() async {
    guard !started else { return }
    started = true
    #if DEBUG && targetEnvironment(simulator)
      if ProcessInfo.processInfo.environment["FT_TEST_LOAD"] == "1" {
        await previewQueue()
        return
      }
    #endif
    do {
      try FileManager.default.createDirectory(at: Self.downloads, withIntermediateDirectories: true)
      let args = ["dir": Self.root.path, "folder": Self.downloads.path, "model": model]
      let initial = try await Task.detached(priority: .userInitiated) {
        let first = try JSONDecoder().decode(Screen.self, from: Core.request("start", args))
        return TransferUpdate(first, after: Screen())
      }.value
      apply(initial)
      localPort = String(screen.config.Port)
      #if DEBUG && targetEnvironment(simulator)
        if let n = ProcessInfo.processInfo.environment["FT_TEST_PORT"] { localPort = n }
      #endif
      folder = screen.config.Folder
      restoreFolder()
      await authorize()
      while !Task.isCancelled {
        await refresh()
        try await Task.sleep(for: .milliseconds(screen.slots > 0 ? 210 : 420))
      }
    } catch is CancellationError {} catch {
      self.error = error.localizedDescription
      checking = false
    }
  }
  func refresh() async {
    guard !refreshing else { return }
    refreshing = true
    defer { refreshing = false }
    do {
      let id = detail
      let previous = screen
      let update = try await Task.detached(priority: .utility) {
        let snapshot = try JSONDecoder().decode(Screen.self, from: Core.request("view", ["id": id]))
        return TransferUpdate(snapshot, after: previous)
      }.value
      let next = update.next
      if next.noticeID != screen.noticeID && !next.notice.isEmpty { toast(next.notice) }
      if next.text != screen.text || next.from != screen.from {
        messageUnread = !inbox
        toast("收到来自 " + next.from + " 的文本")
      }
      if update.prune { Task { try? await Core.perform("prune") } }
      apply(update)
    } catch { self.error = error.localizedDescription }
  }
  func restoreFolder() {
    if let bookmark = UserDefaults.standard.data(forKey: "receiveBookmark") {
      var stale = false
      if let url = try? URL(
        resolvingBookmarkData: bookmark, options: .withoutUI, relativeTo: nil,
        bookmarkDataIsStale: &stale), url.startAccessingSecurityScopedResource()
      {
        scope = url
        folder = url.path
        if stale { saveBookmark(url) }
      }
    }
  }
  func saveBookmark(_ url: URL) {
    UserDefaults.standard.set(
      try? url.bookmarkData(
        options: .minimalBookmark, includingResourceValuesForKeys: nil, relativeTo: nil),
      forKey: "receiveBookmark")
  }
  func chooseFolder(_ url: URL) {
    let acquired = url.startAccessingSecurityScopedResource()
    guard Self.writable(url) else {
      if acquired { url.stopAccessingSecurityScopedResource() }
      error = "此目录不可读写，请重新选择"
      return
    }
    if acquired { scope = url }
    folder = url.path
    folderOK = true
    if !screen.ready { Task { await openListener() } }
  }
  static func writable(_ url: URL) -> Bool {
    let tmp = url.appendingPathComponent(".ft-check-" + UUID().uuidString)
    do {
      _ = try FileManager.default.contentsOfDirectory(atPath: url.path)
      try Data([1]).write(to: tmp)
      defer { try? FileManager.default.removeItem(at: tmp) }
      return try Data(contentsOf: tmp) == Data([1])
    } catch { return false }
  }
  func authorize() async {
    guard started, !folder.isEmpty else { return }
    checking = true
    photosOK = await PHPhotoLibrary.requestAuthorization(for: .readWrite) == .authorized
    folderOK = Self.writable(URL(fileURLWithPath: folder))
    addresses = (try? JSONDecoder().decode([String].self, from: Core.request("addresses"))) ?? []
    if !photosOK || !folderOK { try? await Core.perform("suspend", ["text": "请恢复照片和文件权限"]) }
    browser?.stateUpdateHandler = nil
    browser?.cancel()
    let probe = NWBrowser(for: .bonjour(type: "_filetransfer._tcp", domain: "local."), using: .tcp)
    browser = probe
    probe.stateUpdateHandler = { [weak self, weak probe] state in
      Task { @MainActor in
        guard let self, let probe, self.browser === probe else { return }
        switch state {
        case .ready:
          self.networkOK = true
          await self.openListener()
        case .failed, .waiting:
          self.networkOK = false
          self.checking = false
          try? await Core.perform("suspend", ["text": "本地网络不可用，请检查系统权限和 Wi-Fi"])
        default: break
        }
      }
    }
    probe.start(queue: .main)
    Task {
      try? await Task.sleep(for: .seconds(5))
      if self.browser === probe { checking = false }
    }
  }
  func openListener() async {
    defer { checking = false }
    guard allowed else { return }
    do {
      let args: [String: Any] = [
        "port": applied ? String(screen.config.Port) : localPort,
        "folder": applied && screen.ready ? screen.config.Folder : folder,
      ]
      try await Core.perform("apply", args)
      if !screen.ready { persistFolder() }
      applied = true
      await refresh()
      if panel?.id == Panel.access.id { panel = nil }
      let peers = wasOnline
      wasOnline = []
      for d in peers where !screen.devices.contains(where: { $0.ID == d.ID && $0.Online }) {
        let (host, p) = Self.split(d.Addr)
        try? await Core.perform("reconnect", ["ip": host, "port": p])
      }
      #if DEBUG && targetEnvironment(simulator)
        await runScenario()
      #endif
    } catch {
      self.error = error.localizedDescription
      path = [.settings]
    }
  }
  func persistFolder() {
    if let scope, scope.path == folder {
      saveBookmark(scope)
    } else {
      UserDefaults.standard.removeObject(forKey: "receiveBookmark")
    }
  }
  func save() {
    guard allowed else {
      error = "请先完成必要授权"
      return
    }
    guard let num = Int(localPort), (1...65535).contains(num) else {
      error = "端口范围为 1 到 65535"
      return
    }
    var args = ["port": localPort, "folder": folder]
    if removePassword || !localSecret.isEmpty { args["secret"] = removePassword ? "" : localSecret }
    execute("apply", args) {
      self.persistFolder()
      self.applied = true
      self.localSecret = ""
      self.removePassword = false
      self.path = []
      self.toast("已保存设置")
    }
  }
  func background() {
    guard started else { return }
    wasOnline = screen.devices.filter(\.Online)
    if backgroundID == .invalid {
      backgroundID = UIApplication.shared.beginBackgroundTask(withName: "保存传输进度") { [weak self] in
        Task { @MainActor in
          _ = try? Core.request("suspend", ["text": "返回前台后重新连接"])
          self?.endBackground()
        }
      }
    }
    Task {
      try? await Core.perform("flush")
      if screen.slots == 0 { endBackground() }
    }
  }
  func endBackground() {
    if backgroundID != .invalid {
      UIApplication.shared.endBackgroundTask(backgroundID)
      backgroundID = .invalid
    }
  }
  func execute(_ op: String, _ args: [String: Any] = [:], done: (() -> Void)? = nil) {
    Task {
      do {
        try await Core.perform(op, args)
        await refresh()
        done?()
      } catch { self.error = error.localizedDescription }
    }
  }
  func sendText() {
    guard canSend, !draft.isEmpty, !sending else { return }
    sending = true
    #if DEBUG && targetEnvironment(simulator)
      if ProcessInfo.processInfo.environment["FT_TEST_LOAD"] == "1" { return }
    #endif
    let text = draft
    let peer = screen.selected
    Task {
      defer { sending = false }
      do {
        try await Core.perform("text", ["id": peer, "text": text])
        feedback = "已送达"
      } catch { feedback = "未确认送达，请重发" }
    }
  }
  static func split(_ addr: String) -> (String, String) {
    guard let sep = addr.lastIndex(of: ":") else { return (addr, "9000") }
    return (
      String(addr[..<sep]).trimmingCharacters(in: CharacterSet(charactersIn: "[]")),
      String(addr[addr.index(after: sep)...])
    )
  }
  func add(_ device: Peer? = nil) {
    (ip, port) = Self.split(device?.Addr ?? ":9000")
    secret = ""
    error = ""
    panel = .add
  }
  func connect() {
    guard !connecting else { return }
    connecting = true
    Task {
      defer { connecting = false }
      do {
        try await Core.perform("connect", ["ip": ip, "port": port, "secret": secret])
        secret = ""
        panel = nil
        path = []
        await refresh()
        toast("已连接设备")
      } catch { self.error = error.localizedDescription }
    }
  }
  func pick(_ peer: Peer) {
    execute("select", ["id": peer.id]) {
      self.panel = nil
      self.path = []
    }
  }
}
#if DEBUG && targetEnvironment(simulator)
  extension Store {

    func runScenario() async {
      let env = ProcessInfo.processInfo.environment
      guard !ranScenario, env["FT_TEST_PORT"] != nil else { return }
      ranScenario = true
      func record(_ text: String) {
        try? Data(text.utf8).write(to: Self.root.appendingPathComponent("qa.txt"), options: .atomic)
        print("FileTransfer QA", text)
      }
      do {
        if let n = env["FT_TEST_PEER"], Int(n) != nil {
          let prior = Set(screen.tasks.map(\.ID))
          record("Waiting for a new transfer")
          try await Core.perform("connect", ["ip": "127.0.0.1", "port": n, "secret": "fixture"])
          let current = try JSONDecoder().decode(Screen.self, from: Core.request("view"))
          try await Core.perform("text", ["id": current.selected, "text": model + " 发送回执\n第二行"])
          let url = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("移动端样本.txt")
          try Data((model + " 共享工程").utf8).write(to: url)
          await refresh()
          sendFiles([url], to: current.selected)
          for _ in 0..<240 {
            try await Task.sleep(for: .milliseconds(200))
            await refresh()
            let fresh = screen.tasks.filter { !prior.contains($0.ID) }
            let albums = fresh.filter { !$0.Sent && $0.Album && $0.complete }
            let mixed = fresh.filter { !$0.Sent && !$0.Album && $0.complete }
            if let album = albums.first, !mixed.isEmpty, screen.text == "桌面端发来消息",
              fresh.contains(where: { $0.Sent && $0.complete })
            {
              let ids = UserDefaults.standard.stringArray(forKey: "album." + album.ID) ?? []
              let count = PHAsset.fetchAssets(withLocalIdentifiers: ids, options: nil).count
              guard count == 2 else { throw Failure("Photos asset count " + String(count)) }
              record(
                "PASS " + model
                  + " received mixed folder, sent text and file, Photos count 2. Album ID "
                  + album.ID)
              return
            }
          }
          throw Failure("Timeout waiting for new tasks")
        } else {
          record("ready " + model + " " + address)
        }
        switch env["FT_SCENE"] {
        case "settings": path = [.settings]
        case "devices": path = [.devices]
        case "history": path = [.history]
        case "add":
          path = [.devices]
          panel = .add
        case "detail": if let j = screen.tasks.first(where: { $0.Album }) { path = [.detail(j.ID)] }
        case "text": inbox = true
        default: break
        }
      } catch { record("FAIL " + error.localizedDescription) }
    }

  }
  // The UI test drives a repeatable busy queue without touching user files or the network.
  extension Store {
    func previewQueue() async {
      let peer = Peer(
        ID: "qa", Name: "MacBook Pro — 产品设计工作室的超长设备名称 1234567890", Model: "Mac",
        Addr: "127.0.0.1:9000", Image: "device/macbook.png", Online: true)
      var sample = Screen()
      sample.ready = true
      sample.selected = peer.ID
      sample.devices = [peer]
      draft = "Keep draft"
      checking = false
      apply(TransferUpdate(sample, after: screen))
      while !Task.isCancelled && !sending { try? await Task.sleep(for: .milliseconds(50)) }
      let file = Entry(
        Path: "test.pdf", Image: "file/generic.png", Local: "", Size: 1_000_000_000, Offset: 0,
        Dir: false, Done: false)
      for index in 0..<300 {
        sample.tasks.append(
          Job(
            ID: "test-\(index)", Peer: peer.ID, Name: peer.Name, Title: "压力测试 \(index)",
            State: index < 10 ? "传输中" : "传输完成", Reason: "", Folder: "", Album: false,
            Sent: index % 2 == 1, Created: 1_730_000_000_000 - Int64(index), Finished: 0, Rate: 0,
            Total: file.Size, Bytes: 0, Items: [file]))
      }
      sample.slots = 10
      for tick in 1...900 {
        if Task.isCancelled { return }
        if tick == 33 {
          sending = false
          feedback = "已送达"
        }
        for i in 0..<10 {
          sample.tasks[i].Rate = Int64(2_345_678 + tick * 10004 + i)
          sample.tasks[i].Bytes = Int64(tick * 1_000_000)
          sample.tasks[i].Items[0].Offset = sample.tasks[i].Bytes
        }
        let previous = screen
        let next = sample
        let update = await Task.detached { TransferUpdate(next, after: previous) }.value
        apply(update)
        try? await Task.sleep(for: .milliseconds(150))
      }
    }
  }
#endif
