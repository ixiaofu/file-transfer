import SwiftUI
import UniformTypeIdentifiers

struct Home: View {
  @EnvironmentObject var s: Store
  @State private var dropping = false
  @Environment(\.accessibilityReduceMotion) var reduced
  var body: some View {
    GeometryReader { g in
      let wide = g.size.width >= 700
      let inset: CGFloat = wide ? 32 : 18
      VStack(spacing: 0) {
        Bar(title: "").padding(.vertical, 4)
        ScrollView {
          LazyVStack(spacing: 12) {
            HStack {
              Circle().fill(s.screen.ready ? Color.mint : Color.orange).frame(width: 8, height: 8)
              Text(s.screen.ready ? "本机就绪" : "本机未就绪")
              Spacer()
              Button {
                s.copy(s.address)
              } label: {
                Label(s.address, systemImage: "doc.on.doc").labelStyle(.titleAndIcon).frame(
                  minHeight: 40)
              }
            }.caption()
            Hero(wide: wide)
            HStack(spacing: 12) {
              Button {
                s.pickID = s.screen.selected
                s.panel = .sources
              } label: {
                Label("发送文件", systemImage: "plus")
              }.buttonStyle(ActionStyle())
              Button {
                s.pickID = s.screen.selected
                s.panel = .folders
              } label: {
                Label("发送文件夹", systemImage: "folder")
              }.buttonStyle(ActionStyle(primary: false))
            }.disabled(!s.canSend || s.scanning)
            if s.scanning {
              HStack {
                ProgressView()
                Text("正在读取文件清单…")
              }.caption()
            }
            if wide {
              HStack(spacing: 14) {
                TextCard(inbox: false, wide: true)
                TextCard(inbox: true, wide: true)
              }
            } else {
              TextCard(inbox: s.inbox, wide: false)
            }
            HStack {
              Text("传输队列").font(.headline)
              Spacer()
              Text("并发文件  \(s.transfers.slots) / 10")
                .caption().monospacedDigit().frame(minHeight: 40)
            }
            if s.transfers.rows.isEmpty {
              Text("暂无传输任务").caption().frame(maxWidth: .infinity, minHeight: 65).card()
            }
            Jobs(jobs: Array(s.transfers.rows.prefix(100)))
          }.padding(.bottom, 28)
        }.scrollDismissesKeyboard(.interactively)
      }.frame(maxWidth: 920).padding(.horizontal, inset).frame(maxWidth: .infinity)
        .onDrop(of: [UTType.fileURL, .data, .folder], isTargeted: $dropping) { ps in
          guard s.canSend, !s.scanning else { return false }
          s.sendFiles(providers: ps, to: s.screen.selected)
          return true
        }
        .overlay {
          if dropping && s.canSend {
            ZStack {
              Color.night.opacity(0.94)
              VStack(spacing: 18) {
                Image(systemName: "tray.and.arrow.down").font(.largeTitle)
                Text("松手即可发送").font(.title2)
                Text("发送至 " + (s.screen.target?.Name ?? ""))
              }.foregroundStyle(Color.aqua).frame(maxWidth: .infinity, maxHeight: .infinity)
                .overlay(
                  RoundedRectangle(cornerRadius: 24).stroke(
                    style: StrokeStyle(lineWidth: 2, dash: [8, 6])
                  ).foregroundStyle(Color.aqua)
                ).padding(25)
            }.allowsHitTesting(false)
          }
        }
    }
  }
}
struct Hero: View {
  @EnvironmentObject var s: Store
  let wide: Bool
  var body: some View {
    let peer = s.screen.target
    let traffic = s.transfers.traffic
    let other = traffic.other
    GeometryReader { geo in
      let side = min(wide ? 200.0 : 100.0, geo.size.width * 0.26)
      ZStack {
        Stream(
          sending: traffic.sending, receiving: traffic.receiving, other: other && !traffic.sending
        )
        .frame(height: wide ? 230 : 148)
        HStack(spacing: 0) {
          device(
            s.model == "iPad" ? "device/ipad.png" : "device/iphone.png", "我的 " + s.model, false,
            side)
          VStack(spacing: 4) {
            if traffic.idle {
              if peer?.Online == true, traffic.finished > 0 {
                let until = Date(timeIntervalSince1970: Double(traffic.finished) / 1000 + 4)
                TimelineView(.explicit([.distantPast, until])) { _ in
                  Text(Date() < until ? "传输完成" : "已连接").foregroundStyle(Flow.green).font(.headline)
                }
              } else {
                Text(peer == nil ? "未选择" : peer?.Online == true ? "已连接" : "已离线").foregroundStyle(
                  peer?.Online == true ? Flow.green : Color.white
                ).font(.headline)
              }
              if peer != nil && peer?.Online != true {
                Button("重新连接") { s.add(peer) }.foregroundStyle(Color.aqua).frame(minHeight: 44)
              }
            } else {
              HStack(spacing: wide ? 18 : 3) {
                if !other || traffic.sending { rate(traffic.up, true) }
                rate(traffic.down, false)
              }
            }
            if other { Text("来自其他设备").font(.caption2).foregroundStyle(Color.lilac) }
          }.frame(width: geo.size.width - side * 2).offset(
            y: traffic.idle ? (wide ? -28 : -32) : (wide ? -64 : -39))
          Button {
            s.panel = .peers
          } label: {
            device(peer?.Image ?? "device/generic.png", peer?.Name ?? "选择设备", true, side)
          }.buttonStyle(.plain)
        }
      }.frame(width: geo.size.width, height: geo.size.height)
    }.frame(height: wide ? 230 : 148)
  }
  func device(_ image: String, _ name: String, _ picker: Bool, _ width: CGFloat) -> some View {
    VStack(spacing: 7) {
      Art(image).scaledToFit().frame(width: min(width, wide ? 150 : 91), height: wide ? 150 : 91)
        .background(alignment: .bottom) {
          Halo().frame(width: wide ? 176 : 106, height: wide ? 48 : 29)
            .offset(y: 6)
        }
      HStack(spacing: 2) {
        Text(name).lineLimit(1).truncationMode(.middle).minimumScaleFactor(0.75)
        if picker { Image(systemName: "chevron.down").font(.caption2) }
      }
      .font(.system(size: wide ? 17 : 13, weight: .semibold))
      .frame(width: width, height: wide ? 23 : 19)
    }.frame(width: width)
      .contentShape(Rectangle())
  }
  func rate(_ bytes: Int64, _ sent: Bool) -> some View {
    let txt = speed(bytes).split(separator: " ")
    return VStack(spacing: 1) {
      Text(sent ? "↗ 发送" : "↙ 接收").font(.system(size: wide ? 15 : 12)).foregroundStyle(
        sent ? Flow.cyan : Flow.violet)
      HStack(alignment: .lastTextBaseline, spacing: 2) {
        Text(txt.first ?? "0").font(.system(size: wide ? 32 : 18, weight: .medium))
          .monospacedDigit()
        Text(txt.last ?? "MB/s").font(.system(size: wide ? 13 : 9)).foregroundStyle(Color.hint)
      }.lineLimit(1).minimumScaleFactor(0.6)
    }.frame(maxWidth: .infinity)
  }
}
struct TextCard: View {
  @EnvironmentObject var s: Store
  let inbox: Bool, wide: Bool
  var body: some View {
    VStack(spacing: 9) {
      HStack(spacing: 5) {
        if wide {
          Text(inbox ? "↙  接收文本" : "↗  发送文本").foregroundStyle(inbox ? Color.lilac : .aqua).bold()
            .frame(height: 40)
        } else {
          ForEach([false, true], id: \.self) { b in
            Button {
              s.inbox = b
              if b { s.messageUnread = false }
            } label: {
              Text((b ? "接收文本" : "发送文本") + (b && s.messageUnread ? " •" : "")).fontWeight(.medium)
                .foregroundStyle(b == inbox ? (b ? Color.lilac : .aqua) : Color.hint)
                .padding(.horizontal, 12).frame(height: 36)
                .background(
                  b == inbox ? Color.edge : .clear, in: RoundedRectangle(cornerRadius: 10)
                ).frame(height: 44)
            }
          }
        }
        Spacer()
      }
      Group {
        if inbox {
          ScrollView {
            Text(s.screen.text.isEmpty ? "最新收到的文本将显示在这里" : s.screen.text).frame(
              maxWidth: .infinity, alignment: .leading
            ).textSelection(.enabled)
          }
        } else {
          TextEditor(text: $s.draft).manualInput()
            .scrollIndicators(.hidden, axes: .vertical).scrollContentBackground(.hidden)
            .onChange(of: s.draft) { _, _ in s.feedback = "" }
            .overlay(alignment: .topLeading) {
              if s.draft.isEmpty {
                Text("输入要发送的文本").foregroundStyle(Color.hint).padding(.top, 8).padding(.leading, 4)
                  .allowsHitTesting(false)
              }
            }
        }
      }.frame(height: inbox ? 64 : 80).padding(.vertical, inbox ? 20 : 12).padding(
        .horizontal, inbox ? 20 : 16
      ).background(Color.night, in: RoundedRectangle(cornerRadius: 12)).overlay(
        RoundedRectangle(cornerRadius: 12).strokeBorder(Color.edge).allowsHitTesting(false))
      HStack {
        Text(
          inbox
            ? (s.screen.from.isEmpty ? "仅显示最新一条文本" : "来自 " + s.screen.from)
            : (s.feedback.isEmpty ? "保留换行，发送全部内容" : s.feedback)
        ).caption().lineLimit(2)
        Spacer()
        Button {
          if inbox { s.copy(s.screen.text) } else { s.sendText() }
        } label: {
          HStack(alignment: .center, spacing: 7) {
            Image(systemName: inbox ? "doc.on.doc" : "paperplane")
              .frame(width: 16, height: 16).accessibilityHidden(true)
            Text(inbox ? "复制" : s.sending ? "发送中" : "发送")
          }.frame(maxWidth: .infinity, alignment: .center)
        }.buttonStyle(ActionStyle(primary: !inbox, small: true)).layoutPriority(1).disabled(
          inbox ? s.screen.text.isEmpty : !s.canSend || s.draft.isEmpty || s.sending)
      }
    }.card(13)
  }
}
