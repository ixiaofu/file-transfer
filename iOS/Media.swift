import ImageIO
import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

private struct ImportBatch: Decodable {
  let id: String
  let paths: [String]
}

// Called from the Go receiver on a worker thread. All images belong to one
// Photos transaction. A saved placeholder list covers a lost finish receipt.
@_cdecl("SaveAlbum")
public func saveAlbum(_ raw: UnsafePointer<CChar>) -> Int32 {
  autoreleasepool {
    guard PHPhotoLibrary.authorizationStatus(for: .readWrite) == .authorized else { return 2 }
    guard
      let req = try? JSONDecoder().decode(
        ImportBatch.self, from: Data(bytes: raw, count: strlen(raw))),
      !req.paths.isEmpty
    else { return 0 }
    let key = "album." + req.id
    if let saved = UserDefaults.standard.stringArray(forKey: key), saved.count == req.paths.count,
      PHAsset.fetchAssets(withLocalIdentifiers: saved, options: nil).count == saved.count
    {
      return 1
    }
    let urls = req.paths.map { URL(fileURLWithPath: $0) }
    for url in urls {
      guard let src = CGImageSourceCreateWithURL(url as CFURL, nil), CGImageSourceGetCount(src) > 0,
        CGImageSourceCopyPropertiesAtIndex(src, 0, nil) != nil
      else { return 3 }
    }
    do {
      var ids = [String]()
      try PHPhotoLibrary.shared().performChangesAndWait {
        for u in urls {
          let add = PHAssetCreationRequest.forAsset()
          add.addResource(with: .photo, fileURL: u, options: nil)
          if let id = add.placeholderForCreatedAsset?.localIdentifier { ids.append(id) }
        }
        UserDefaults.standard.set(ids, forKey: key)
      }
      return 1
    } catch {
      UserDefaults.standard.removeObject(forKey: key)
      return 0
    }
  }
}

private enum Staging {
  static func batch() throws -> URL {
    let dest = URL.applicationSupportDirectory.appending(
      path: "FileTransfer/Outbox/" + UUID().uuidString, directoryHint: .isDirectory)
    try FileManager.default.createDirectory(at: dest, withIntermediateDirectories: true)
    return dest
  }
  static func copy(_ src: URL, to dir: URL, name: String? = nil) throws -> String {
    let scope = src.startAccessingSecurityScopedResource()
    defer { if scope { src.stopAccessingSecurityScopedResource() } }
    let raw = (name ?? src.lastPathComponent) as NSString
    let leaf = raw.lastPathComponent
    guard !["", ".", "..", "/"].contains(leaf), src.isFileURL else { throw Failure("文件名无效") }
    let ext = (leaf as NSString).pathExtension
    let base = (leaf as NSString).deletingPathExtension
    var dst = dir.appendingPathComponent(leaf)
    var i = 2
    while FileManager.default.fileExists(atPath: dst.path) {
      dst = dir.appendingPathComponent(base + " (\(i))" + (ext.isEmpty ? "" : "." + ext))
      i += 1
    }
    guard !dir.path.hasPrefix(src.standardizedFileURL.path + "/") else {
      throw Failure("不能发送应用暂存目录")
    }
    try FileManager.default.copyItem(at: src, to: dst)
    return dst.path
  }
  static func load(_ provider: NSItemProvider, into dest: URL) async throws -> String {
    guard
      let type = provider.registeredTypeIdentifiers.first(where: {
        guard let t = UTType($0) else { return false }
        return t.conforms(to: .folder) || (t.conforms(to: .data) && t != .fileURL)
      }) ?? provider.registeredTypeIdentifiers.first
    else { throw Failure("无法读取拖入的文件") }
    return try await withCheckedThrowingContinuation { cont in
      let suggested = provider.suggestedName
      provider.loadFileRepresentation(forTypeIdentifier: type) { url, err in
        guard let url else {
          cont.resume(throwing: err ?? Failure("文件尚未下载"))
          return
        }
        var name = suggested
        if let n = name, (n as NSString).pathExtension.isEmpty, !url.pathExtension.isEmpty {
          name = n + "." + url.pathExtension
        }
        do { cont.resume(returning: try copy(url, to: dest, name: name)) } catch {
          cont.resume(throwing: error)
        }
      }
    }
  }
}
extension Store {
  func sendFiles(_ urls: [URL] = [], providers: [NSItemProvider] = [], to peer: String) {
    guard !urls.isEmpty || !providers.isEmpty else { return }
    guard canSend, peer == screen.selected, !scanning else {
      error = "发送目标已变化或离线"
      return
    }
    scanning = true
    Task {
      defer { scanning = false }
      var pending: URL?
      do {
        let dest = try Staging.batch()
        pending = dest
        var paths = try await Task.detached(priority: .userInitiated) {
          try urls.map { url in
            let granted = url.startAccessingSecurityScopedResource()
            defer { if granted { url.stopAccessingSecurityScopedResource() } }
            var copied: Result<String, Error>?
            var failed: NSError?
            NSFileCoordinator().coordinate(
              readingItemAt: url, options: .withoutChanges, error: &failed
            ) { u in
              copied = Result { try Staging.copy(u, to: dest) }
            }
            if let failed { throw failed }
            guard let copied else { throw Failure("无法读取所选文件") }
            return try copied.get()
          }
        }.value
        for p in providers { paths.append(try await Staging.load(p, into: dest)) }
        guard canSend, peer == screen.selected else { throw Failure("设备已变化，请重新选择") }
        try await Core.perform("send", ["id": peer, "paths": paths])
        pending = nil
        await refresh()
      } catch {
        if let pending { try? FileManager.default.removeItem(at: pending) }
        self.error = error.localizedDescription
      }
    }
  }
}
struct FilePicker: UIViewControllerRepresentable {
  let mode: Panel
  let completion: ([URL]) -> Void
  final class Coordinator: NSObject, UIDocumentPickerDelegate {
    let done: ([URL]) -> Void
    init(_ done: @escaping ([URL]) -> Void) { self.done = done }
    func documentPicker(
      _ controller: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]
    ) { done(urls) }
    func documentPickerWasCancelled(_ controller: UIDocumentPickerViewController) { done([]) }
  }
  func makeCoordinator() -> Coordinator { Coordinator(completion) }
  func makeUIViewController(context: Context) -> UIDocumentPickerViewController {
    let vc: UIDocumentPickerViewController
    switch mode {
    case .browse(let folder):
      vc = UIDocumentPickerViewController(forOpeningContentTypes: [.item], asCopy: false)
      vc.directoryURL = folder
      vc.allowsMultipleSelection = false
    default:
      vc = UIDocumentPickerViewController(
        forOpeningContentTypes: [mode.id == "files" ? .data : .folder], asCopy: false)
      vc.allowsMultipleSelection = mode.id != "directory"
    }
    vc.delegate = context.coordinator
    return vc
  }
  func updateUIViewController(_ controller: UIDocumentPickerViewController, context: Context) {}
}
struct PhotoPicker: UIViewControllerRepresentable {
  let completion: ([NSItemProvider]) -> Void
  class Coordinator: NSObject, PHPickerViewControllerDelegate {
    var done: ([NSItemProvider]) -> Void
    init(_ done: @escaping ([NSItemProvider]) -> Void) { self.done = done }
    func picker(_ picker: PHPickerViewController, didFinishPicking results: [PHPickerResult]) {
      done(results.map(\.itemProvider))
    }
  }
  func makeCoordinator() -> Coordinator { Coordinator(completion) }
  func makeUIViewController(context: Context) -> PHPickerViewController {
    var cfg = PHPickerConfiguration(photoLibrary: .shared())
    cfg.selectionLimit = 0
    cfg.preferredAssetRepresentationMode = .current
    let vc = PHPickerViewController(configuration: cfg)
    vc.delegate = context.coordinator
    return vc
  }
  func updateUIViewController(_ controller: PHPickerViewController, context: Context) {}
}
extension Store {
  func viewReceivedFiles(_ id: String) async {
    struct Location: Decodable { let Directory: String }
    do {
      let folder = try await Task.detached(priority: .userInitiated) {
        let data = try Core.request("location", ["id": id])
        let location = try JSONDecoder().decode(Location.self, from: data)
        return URL(fileURLWithPath: location.Directory, isDirectory: true)
      }.value
      guard detail == id, panel == nil else { return }
      guard FileManager.default.isReadableFile(atPath: folder.path) else {
        error = "接收目录无法访问，请在“文件”中检查保存位置和访问权限"
        return
      }
      // Files may decline this scheme. Keep the encoded path, including # and spaces.
      var link = URLComponents(url: folder, resolvingAgainstBaseURL: false)
      link?.scheme = "shareddocuments"
      if let url = link?.url, await UIApplication.shared.open(url) { return }
      if detail == id, panel == nil { panel = .browse(folder) }
    } catch {
      if detail == id { self.error = error.localizedDescription }
    }
  }
}
