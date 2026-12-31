import SwiftUI

@main
struct FileTransferApp: App {
  @StateObject var s = Store()
  @Environment(\.scenePhase) var phase
  var body: some Scene {
    WindowGroup {
      NavigationStack(path: $s.path) {
        Home().surface()
          .navigationDestination(for: Page.self) { page in
            Group {
              switch page {
              case .devices: Devices()
              case .settings: LocalSettings()
              case .history: History()
              case .detail(let id): Details(id: id)
              }
            }.surface().navigationBarBackButtonHidden()
          }
      }
      .background(OutsideInputTap())
      .disabled(!s.screen.ready && s.path.isEmpty)
      .accessibilityHidden(!s.screen.ready && s.path.isEmpty)
      .overlay {
        if !s.screen.ready && s.path.isEmpty {
          ZStack {
            Color.night.ignoresSafeArea()
            if s.checking {
              ProgressView("检查访问权限…")
            } else {
              Access().padding(20).frame(maxWidth: 530)
            }
          }
        }
      }
      .overlay(alignment: .top) {
        if !s.banner.isEmpty {
          Text(s.banner).font(.subheadline).padding(12).background(
            .ultraThinMaterial, in: Capsule()
          ).padding(.top, 6).allowsHitTesting(false)
        }
      }
      .sheet(item: $s.panel, onDismiss: { s.secret = "" }) { item in
        SheetBody(item: item).surface().presentationDragIndicator(.visible)
          .alert(
            "提示", isPresented: Binding(get: { !s.error.isEmpty }, set: { if !$0 { s.error = "" } })
          ) {
            Button("知道了") { s.error = "" }
          } message: {
            Text(s.error)
          }
      }
      .alert(
        "提示",
        isPresented: Binding(
          get: { !s.error.isEmpty && s.panel == nil }, set: { if !$0 { s.error = "" } })
      ) {
        Button("知道了") { s.error = "" }
      } message: {
        Text(s.error)
      }
      .font(.system(size: 16)).foregroundStyle(.white).tint(Color.aqua).preferredColorScheme(.dark)
      .environmentObject(s)
      .task { await s.run() }
      .onChange(of: phase) { old, new in
        if new != .active { endTextEditing() }
        if new == .background { s.background() }
        if new == .active && !s.checking {
          s.endBackground()
          Task { await s.authorize() }
        }
      }
    }
  }
}
extension View {
  func surface() -> some View {
    frame(maxWidth: .infinity, maxHeight: .infinity).background(
      LinearGradient(
        colors: [Color(hex: 0x0c1c32), Color.night], startPoint: .top, endPoint: .bottom
      ).ignoresSafeArea()
    ).toolbar(.hidden, for: .navigationBar)
      .scrollIndicators(.hidden, axes: .vertical)
  }
}

@MainActor
func endTextEditing() {
  UIApplication.shared.sendAction(
    #selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
}

// One observer per app window also covers the space between controls in sheets.
// Let the original view receive taps, text selection and scroll gestures normally.
private struct OutsideInputTap: UIViewRepresentable {
  final class Observer: UIView, UIGestureRecognizerDelegate {
    private lazy var tap: UITapGestureRecognizer = {
      let gesture = UITapGestureRecognizer(target: self, action: #selector(dismissInput))
      gesture.cancelsTouchesInView = false
      gesture.delaysTouchesEnded = false
      gesture.delegate = self
      return gesture
    }()

    override func willMove(toWindow newWindow: UIWindow?) {
      tap.view?.removeGestureRecognizer(tap)
      newWindow?.addGestureRecognizer(tap)
      super.willMove(toWindow: newWindow)
    }

    func gestureRecognizer(_ gestureRecognizer: UIGestureRecognizer, shouldReceive touch: UITouch)
      -> Bool
    {
      var view = touch.view
      while let current = view {
        if current is UITextField || (current as? UITextView)?.isEditable == true { return false }
        view = current.superview
      }
      return true
    }

    func gestureRecognizer(
      _ gestureRecognizer: UIGestureRecognizer,
      shouldRecognizeSimultaneouslyWith otherGestureRecognizer: UIGestureRecognizer
    ) -> Bool { true }

    @objc private func dismissInput() { window?.endEditing(true) }
  }

  func makeUIView(context: Context) -> Observer {
    let view = Observer()
    view.isUserInteractionEnabled = false
    return view
  }
  func updateUIView(_ uiView: Observer, context: Context) {}
}

private struct ManualInput: ViewModifier {
  @FocusState private var editing: Bool
  func body(content: Content) -> some View {
    content.focused($editing)
      .onAppear { editing = false }
      .onDisappear { editing = false }
  }
}

extension View {
  func manualInput() -> some View { modifier(ManualInput()) }
}
