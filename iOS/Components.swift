import SwiftUI

extension Color {
  init(hex: UInt32) {
    self.init(
      red: Double((hex >> 16) & 255) / 255, green: Double((hex >> 8) & 255) / 255,
      blue: Double(hex & 255) / 255)
  }
  static let aqua = Color(hex: 0x55eade), lilac = Color(hex: 0xc5a8ff), hint = Color(hex: 0xa4b7d0),
    salmon = Color(hex: 0xff989b), night = Color(hex: 0x071225), edge = Color(hex: 0x2d435d)
}
func sizeString(_ n: Int64) -> String {
  var v = Double(n)
  for u in ["B", "KB", "MB", "GB", "TB"] {
    if v < 1024 || u == "TB" { return u == "B" ? "\(n) B" : String(format: "%.1f %@", v, u) }
    v /= 1024
  }
  return "0 B"
}
func speed(_ n: Int64) -> String { n == 0 ? "0 MB/s" : sizeString(n) + "/s" }
struct Art: View {
  static let cache = NSCache<NSString, UIImage>()
  let image: UIImage
  init(_ name: String) {
    if let cached = Self.cache.object(forKey: name as NSString) {
      image = cached
    } else {
      let url = Bundle.main.bundleURL.appendingPathComponent("slices").appendingPathComponent(name)
      image = UIImage(contentsOfFile: url.path) ?? UIImage()
      Self.cache.setObject(image, forKey: name as NSString)
    }
  }
  var body: some View { Image(uiImage: image).resizable().accessibilityHidden(true) }
}
struct Card: ViewModifier {
  var padding: CGFloat
  func body(content: Content) -> some View {
    content.padding(padding).frame(maxWidth: .infinity, alignment: .leading)
      .background(
        LinearGradient(
          colors: [Color(hex: 0x172b45), Color(hex: 0x101f34)], startPoint: .topLeading,
          endPoint: .bottomTrailing), in: RoundedRectangle(cornerRadius: 18)
      )
      .overlay(RoundedRectangle(cornerRadius: 18).strokeBorder(Color.edge).allowsHitTesting(false))
  }
}
extension View {
  func card(_ p: CGFloat = 16) -> some View { modifier(Card(padding: p)) }
  func field() -> some View {
    padding(.horizontal, 14).frame(minHeight: 48).background(
      Color.night, in: RoundedRectangle(cornerRadius: 12)
    ).overlay(RoundedRectangle(cornerRadius: 12).strokeBorder(Color.edge).allowsHitTesting(false))
  }
  func caption() -> some View { font(.system(size: 13)).foregroundStyle(Color.hint) }
}
struct ActionStyle: ButtonStyle {
  var primary = true
  var small = false
  @Environment(\.isEnabled) var enabled
  func makeBody(configuration: Configuration) -> some View {
    configuration.label.font(.system(size: small ? 14 : 16, weight: .semibold)).lineLimit(1)
      .minimumScaleFactor(0.76)
      .padding(.horizontal, small ? 8 : 7).frame(width: small ? 96 : nil).frame(
        maxWidth: small ? nil : .infinity, minHeight: small ? 44 : 48
      )
      .foregroundStyle(primary ? Color.night : Color.white)
      .background(
        LinearGradient(
          colors: primary
            ? [Color(hex: 0x8affed), Color(hex: 0x20dad9)]
            : [Color(hex: 0x29415d), Color(hex: 0x182c44)], startPoint: .topLeading,
          endPoint: .bottomTrailing), in: RoundedRectangle(cornerRadius: 14)
      )
      .opacity(!enabled ? 0.43 : configuration.isPressed ? 0.7 : 1)
  }
}
struct Bar: View {
  @EnvironmentObject var store: Store
  let title: String
  var body: some View {
    HStack(spacing: 0) {
      if title.isEmpty {
        Art("brand/mark@2x.png").frame(width: 30, height: 14)
        Text("FileTransfer").font(.system(size: 21, weight: .semibold)).padding(.leading, 8)
          .lineLimit(1).minimumScaleFactor(0.75)
        Spacer(minLength: 0)
        entry("laptopcomputer.and.iphone", "设备管理", .devices)
        entry("clock.arrow.circlepath", "历史记录", .history)
        entry("gearshape", "本机设置", .settings)
      } else {
        Button {
          if !store.path.isEmpty { store.path.removeLast() }
        } label: {
          HStack(spacing: 10) {
            Image(systemName: "arrow.left")
            Text(title).font(.system(size: 21, weight: .semibold))
          }.frame(minHeight: 44).contentShape(Rectangle())
        }.accessibilityLabel("返回，" + title)
        Spacer()
      }
    }.font(.system(size: 20)).foregroundStyle(.white)
  }
  func entry(_ icon: String, _ name: String, _ page: Page) -> some View {
    Button {
      if page == .settings {
        store.localPort = String(store.screen.config.Port)
        store.folder = store.screen.config.Folder
        store.localSecret = ""
        store.removePassword = false
      }
      store.path.append(page)
    } label: {
      Image(systemName: icon).frame(width: 44, height: 44).contentShape(Rectangle())
    }.accessibilityLabel(name)
  }
}
// Same frame clock, palette and phases as mac/motion_darwin.go.
enum Flow {
  static let cyan = Color(hex: 0x48ebe8), violet = Color(hex: 0xc2a2ff)
  static let light = Color(hex: 0xf4f8ff), green = Color(hex: 0x59e6ad)
  static let tau = 2 * Double.pi
  static func phase(_ date: Date, _ period: Int64) -> Double {
    Double(Int64(date.timeIntervalSince1970 * 1000) % period) / Double(period)
  }
  static func pulse(_ date: Date) -> Double { 0.5 - 0.5 * cos(tau * phase(date, 1500)) }
  static func dot(
    _ c: inout GraphicsContext, _ x: Double, _ y: Double, _ r: Double,
    _ tint: Color, _ alpha: Double
  ) {
    c.fill(
      Path(ellipseIn: CGRect(x: x - r, y: y - r, width: 2 * r, height: 2 * r)),
      with: .color(tint.opacity(alpha / 255)))
  }
  static func glow(_ color: Color, from: Double, to: Double, alpha: Double)
    -> GraphicsContext.Shading
  {
    .linearGradient(
      Gradient(colors: [color.opacity(0), color.opacity(alpha / 255)]),
      startPoint: CGPoint(x: from, y: 0), endPoint: CGPoint(x: to, y: 0))
  }
}

struct Stream: View {
  var sending: Bool
  var receiving: Bool
  var detail = false
  var other = false
  @Environment(\.accessibilityReduceMotion) var reduced
  var body: some View {
    GeometryReader { g in
      Art("effects/flow-wave.png").frame(width: g.size.width, height: g.size.height)
        .opacity(detail ? 0.65 : sending || receiving ? 1 : 0.63)
        .mask(
          LinearGradient(
            colors: [.clear, .white, .white, .clear], startPoint: .top, endPoint: .bottom))
      if sending || receiving {
        TimelineView(.animation(minimumInterval: 1 / 30.0)) { frame in
          Canvas(rendersAsynchronously: true) { ctx, size in
            if sending { draw(&ctx, size, frame.date, true) }
            if receiving { draw(&ctx, size, frame.date, false) }
          }
        }
      }
    }.allowsHitTesting(false).accessibilityHidden(true)
  }
  func draw(_ ctx: inout GraphicsContext, _ size: CGSize, _ date: Date, _ send: Bool) {
    let w = Double(size.width)
    let h = Double(size.height)
    let dir: Double = send ? 1 : -1
    let extent: Double = detail ? 846 : 874
    let span = w * extent / 1586
    let start = (w - span) / 2
    let unit = min(0.83, max(0.46, w / 1050))
    let mid = h * (detail ? 173.0 / 328 : other ? 190.0 / 338 : 172.0 / 338)
    let center = mid - (sending && receiving ? dir * 7 * unit : 0)
    let color = send ? Flow.cyan : Flow.violet
    let phase = send ? Flow.phase(date, 1550) : 1 - Flow.phase(date, 2000)
    var ax = detail || other ? w / 2 : w * (send ? 628 : 957) / 1586
    let ay = mid - (detail ? 17 : other ? 27 : 23) * unit
    if reduced {
      Flow.dot(&ctx, ax, ay, 18 * unit, color, 16 + 40 * Flow.pulse(date))
    } else {
      ax += (phase - 0.5) * 24 * unit
    }
    var arrow = Path()
    for dx in [-6.0, 1.0] {
      let x = ax + dir * dx * 1.5 * unit
      arrow.move(to: CGPoint(x: x, y: ay - 7.5 * unit))
      arrow.addLine(to: CGPoint(x: x + dir * 7.5 * unit, y: ay))
      arrow.addLine(to: CGPoint(x: x, y: ay + 7.5 * unit))
    }
    ctx.stroke(
      arrow, with: .color(color),
      style: StrokeStyle(lineWidth: 3.15 * unit, lineCap: .round, lineJoin: .round))
    func wave(_ q: Double) -> Double { center - cos(q * Flow.tau) * 24 * unit }
    for i in 0..<5 {
      let seed = (Double(i) + 0.5) / 5
      let q = (seed + (reduced ? 0 : phase)).truncatingRemainder(dividingBy: 1)
      let x = start + q * span
      let y = wave(q)
      // Taper three nested ribbons along the preceding section of the orbit.
      // The visible length is 74% of one particle spacing, including on phones.
      let length = min(0.148, send ? q : 1 - q)
      let intensity = reduced ? 0.52 + 0.48 * (0.5 - 0.5 * cos(Flow.tau * phase)) : 1
      let fade = min(1, min(q, 1 - q) * 18) * intensity
      guard length > 0 && fade > 0 else { continue }
      let tail = x - dir * length * span
      let samples = 14
      let spine = (0...samples).map { i -> CGPoint in
        let t = q - dir * length * Double(i) / Double(samples)
        return CGPoint(x: start + t * span, y: wave(t))
      }
      func ribbon(_ ctx: inout GraphicsContext, _ radius: Double, _ tint: Color, _ alpha: Double) {
        var path = Path()
        path.move(to: spine[samples])
        for i in (0..<samples).reversed() {
          var p = spine[i]
          p.y -= radius * unit * Double(samples - i) / Double(samples)
          path.addLine(to: p)
        }
        for i in 0...samples {
          var p = spine[i]
          p.y += radius * unit * Double(samples - i) / Double(samples)
          path.addLine(to: p)
        }
        path.closeSubpath()
        ctx.fill(path, with: Flow.glow(tint, from: tail, to: x, alpha: alpha * fade))
      }
      ribbon(&ctx, 9, color, 52)
      ribbon(&ctx, 4.2, color, 248)
      ribbon(&ctx, 1.65, Flow.light, 245)
      Flow.dot(&ctx, x, y, 10 * unit, color, 21 * fade)
      Flow.dot(&ctx, x, y, 6 * unit, color, 66 * fade)
      Flow.dot(&ctx, x, y, 4 * unit, color, 255 * fade)
      let core = CGRect(x: x - 3 * unit, y: y - 2 * unit, width: 6 * unit, height: 4 * unit)
      ctx.fill(
        Path(roundedRect: core, cornerRadius: 2 * unit), with: .color(Flow.light.opacity(fade)))
    }
  }
}

struct FinishBurst: View {
  let finished: Int64
  @Environment(\.accessibilityReduceMotion) var reduced
  var body: some View {
    let start = Date(timeIntervalSince1970: Double(finished) / 1000)
    if finished > 0 && Date().timeIntervalSince(start) < 0.6 {
      TimelineView(.explicit((0...19).map { start.addingTimeInterval(Double($0) / 30) })) { frame in
        Canvas(rendersAsynchronously: true) { ctx, size in
          let t = frame.date.timeIntervalSince(start)
          guard t >= 0 && t < 0.6 else { return }
          let x = size.width / 2
          let y = size.height / 2
          if reduced {
            Flow.dot(&ctx, x, y, 10.4, Flow.green, 75 * (1 - t / 0.6))
            return
          }
          let radius = (9 + t * 34) * 0.65
          for i in 0..<8 {
            let a = Double(i) * Flow.tau / 8
            Flow.dot(
              &ctx, x + radius * cos(a), y + radius * sin(a), max(1, 3 - t * 4) * 0.65, Flow.green,
              255)
          }
        }
      }.frame(width: 44, height: 44).allowsHitTesting(false)
    }
  }
}

struct Meter: View {
  var progress: Double
  var color: Color
  var active: Bool
  var finished: Int64 = 0
  @Environment(\.accessibilityReduceMotion) var reduced
  var body: some View {
    let running = active && progress > 0 && progress < 1
    TimelineView(.animation(minimumInterval: 1 / 30.0, paused: !running)) { frame in
      Canvas(rendersAsynchronously: true) { ctx, size in
        let n = size.width * min(1, max(0, progress))
        ctx.fill(
          Path(roundedRect: CGRect(x: 0, y: 3, width: size.width, height: 6), cornerRadius: 3),
          with: .color(Color(hex: 0x314762)))
        guard n > 0 else { return }
        let fill = Path(roundedRect: CGRect(x: 0, y: 3, width: n, height: 6), cornerRadius: 3)
        ctx.fill(fill, with: .color(color))
        guard running else { return }
        if !reduced && n > 9 {
          let span = min(48, n / 2)
          let head = (n + span) * Flow.phase(frame.date, 1500)
          var clip = ctx
          clip.clip(to: fill)
          clip.fill(
            Path(CGRect(x: head - span, y: 3, width: span, height: 6)),
            with: Flow.glow(Flow.light, from: head - span, to: head, alpha: 160))
        }
        if n >= 6 {
          let a = Flow.pulse(frame.date)
          Flow.dot(&ctx, n - 3, 6, 5.25, color, 20 + 70 * a)
          Flow.dot(&ctx, n - 3, 6, 2.25, Flow.light, 100 + 155 * a)
        }
      }
    }.frame(height: 12).overlay(alignment: .trailing) {
      FinishBurst(finished: finished).offset(x: 19)
    }.accessibilityLabel("进度 \(Int(progress*100))%")
  }
}

struct Halo: View {
  @Environment(\.accessibilityReduceMotion) var reduced
  var body: some View {
    TimelineView(.animation(minimumInterval: 1 / 30.0, paused: reduced)) { t in
      Art("effects/halo-cyan-236.png").opacity(
        reduced ? 1 : 0.79 + 0.2 * sin(Flow.tau * Flow.phase(t.date, 3000)))
    }
  }
}
struct JobRow: View {
  let row: LiveJob
  var body: some View {
    let job = row.value
    HStack(spacing: 12) {
      Art(job.Items.first?.Image ?? "file/generic.png").scaledToFit().frame(width: 46, height: 46)
      VStack(alignment: .leading, spacing: 6) {
        HStack {
          Text(job.Title).fontWeight(.semibold).lineLimit(1).truncationMode(.middle)
          Spacer(minLength: 2)
          Text(job.active ? "\(Int(job.progress*100))%" : job.State).foregroundStyle(job.color)
            .font(.system(size: 13, weight: .medium)).fixedSize()
        }
        HStack(spacing: 5) {
          Image(systemName: job.Sent ? "arrow.up.right" : "arrow.down.left").foregroundStyle(
            job.Sent ? Flow.cyan : Flow.violet
          )
          .background {
            if job.active {
              TimelineView(.animation(minimumInterval: 1 / 30.0)) { t in
                Circle().fill(job.color.opacity((16 + 40 * Flow.pulse(t.date)) / 255)).frame(
                  width: 20, height: 20)
              }
            }
          }.overlay { if job.complete { FinishBurst(finished: job.Finished) } }
          Text(job.Name).lineLimit(1)
          Text("· " + (job.active ? speed(job.Rate) : sizeString(job.Total))).fixedSize()
          if job.Album && job.complete { Text("相册").foregroundStyle(.mint) }
        }.caption()
        if !job.ended { Meter(progress: job.progress, color: job.color, active: job.active) }
      }
      Image(systemName: "chevron.right").font(.caption).foregroundStyle(Color.hint)
    }.card(14).contentShape(Rectangle())
  }
}
struct Jobs: View {
  @EnvironmentObject var store: Store
  let jobs: [LiveJob]
  @State private var deletion: LiveJob?
  var body: some View {
    ForEach(jobs) { job in
      Button {
        store.path.append(.detail(job.id))
      } label: {
        JobRow(row: job)
      }
      .buttonStyle(.plain)
      .contextMenu { if job.value.ended { Button("删除记录", role: .destructive) { deletion = job } } }
    }.confirmationDialog(
      "仅删除记录，保留已保存的文件和照片",
      isPresented: Binding(get: { deletion != nil }, set: { if !$0 { deletion = nil } }),
      titleVisibility: .visible, presenting: deletion
    ) { j in
      Button("删除记录", role: .destructive) { store.execute("delete", ["id": j.id]) }
    }
  }
}
