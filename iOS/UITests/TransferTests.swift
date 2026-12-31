import CoreImage
import XCTest

final class TransferTests: XCTestCase {
  func testNavigation() throws {
    #if !targetEnvironment(simulator)
      throw XCTSkip("Use a disposable simulator")
    #else
      continueAfterFailure = false
      let app = XCUIApplication()
      app.launchEnvironment["FT_TEST_PORT"] = "41162"
      app.resetAuthorizationStatus(for: .photos)
      addUIInterruptionMonitor(withDescription: "测试设备的照片与局域网访问") { alert in
        guard alert.label.contains("FileTransfer") else { return false }
        for title in ["允许完全访问", "Allow Full Access", "允许", "Allow"] {
          let b = alert.buttons[title].firstMatch
          if b.exists {
            b.tap()
            return true
          }
        }
        return false
      }
      app.launch()
      let system = XCUIApplication(bundleIdentifier: "com.apple.springboard")
      _ = system.alerts.firstMatch.waitForExistence(timeout: 8)
      for _ in 0..<12 {

        for text in ["允许完全访问", "允许完全访问所有照片", "允许", "Allow Full Access", "Allow"] {
          let target = system.alerts.containing(
            NSPredicate(format: "label CONTAINS %@", "FileTransfer")
          ).buttons[text].firstMatch
          if target.exists && target.isHittable {
            target.tap()
            break
          }
        }
        if app.staticTexts["本机就绪"].exists && !system.alerts.firstMatch.exists { break }
        Thread.sleep(forTimeInterval: 0.5)
      }
      func shot(_ name: String) {
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
      }
      XCTAssertTrue(app.staticTexts["本机就绪"].waitForExistence(timeout: 10))
      let counter = NSPredicate(format: "label BEGINSWITH %@", "并发文件")
      XCTAssertTrue(app.staticTexts.matching(counter).firstMatch.waitForExistence(timeout: 4))
      XCTAssertFalse(app.buttons.matching(counter).firstMatch.exists)
      shot("首页")
      if UIDevice.current.userInterfaceIdiom == .pad {
        XCUIDevice.shared.orientation = .landscapeLeft
        Thread.sleep(forTimeInterval: 1.3)
        XCTAssertGreaterThan(app.frame.width, app.frame.height)
        XCTAssertTrue(app.staticTexts["本机就绪"].exists)
        shot("横屏")
        XCUIDevice.shared.orientation = .portrait
        Thread.sleep(forTimeInterval: 1)
      } else {
        app.buttons["接收文本"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["最新收到的文本将显示在这里"].waitForExistence(timeout: 3))
        app.buttons["发送文本"].firstMatch.tap()
      }
      let editor = app.textViews.firstMatch
      XCTAssertTrue(editor.waitForExistence(timeout: 4))
      if editor.exists {
        editor.tap()
        editor.typeText("Project\nReview")
        shot("收发文本")
      }
      XCTAssertTrue(app.buttons["设备管理"].waitForExistence(timeout: 10))
      app.buttons["设备管理"].tap()
      XCTAssertTrue(app.buttons["添加设备"].firstMatch.waitForExistence(timeout: 4))
      Thread.sleep(forTimeInterval: 0.6)
      shot("设备管理")
      XCTAssertTrue(app.buttons["扫一扫"].firstMatch.exists)
      app.buttons["本机设备码"].firstMatch.tap()
      XCTAssertTrue(app.images["设备二维码"].waitForExistence(timeout: 6))
      Thread.sleep(forTimeInterval: 0.5)
      shot("设备码")
      let image = CIImage(image: XCUIScreen.main.screenshot().image)!
      let detector = CIDetector(
        ofType: CIDetectorTypeQRCode, context: nil,
        options: [CIDetectorAccuracy: CIDetectorAccuracyHigh])
      let codes =
        detector?.features(in: image).compactMap { ($0 as? CIQRCodeFeature)?.messageString } ?? []
      XCTAssertTrue(codes.contains { $0.hasPrefix("FileTransfer:1:") && $0.hasSuffix(":41162") })
      app.buttons["关闭"].firstMatch.tap()
      XCTAssertTrue(app.buttons["扫一扫"].firstMatch.waitForExistence(timeout: 3))
      app.buttons["添加设备"].firstMatch.tap()
      XCTAssertTrue(app.textFields.firstMatch.waitForExistence(timeout: 4))
      shot("添加设备")
      app.buttons["取消"].firstMatch.tap()
      app.buttons["返回，设备管理"].tap()
      XCTAssertTrue(app.buttons["历史记录"].waitForExistence(timeout: 5))
      app.buttons["历史记录"].tap()
      XCTAssertTrue(app.buttons["返回，历史记录"].waitForExistence(timeout: 4))
      XCTAssertTrue(app.textFields.firstMatch.waitForExistence(timeout: 5))
      shot("历史记录")
      app.buttons["返回，历史记录"].tap()
      XCTAssertTrue(app.buttons["本机设置"].waitForExistence(timeout: 5))
      app.buttons["本机设置"].tap()
      XCTAssertTrue(app.buttons["保存"].waitForExistence(timeout: 4))
      shot("本机设置")
      app.buttons["保存"].tap()
      XCTAssertTrue(app.buttons["历史记录"].waitForExistence(timeout: 5))
    #endif
  }

  // Run on a disposable simulator prepared by seed_received.py.
  func testReceivedFolder() throws {
    #if targetEnvironment(simulator)
      let app = XCUIApplication()
      app.launchEnvironment["FT_TEST_PORT"] = "41163"
      app.launch()
      let job = app.buttons.matching(NSPredicate(format: "label CONTAINS %@", "ReceivedFolder"))
        .firstMatch
      guard job.waitForExistence(timeout: 14) else {
        throw XCTSkip("Requires seeded receive history")
      }
      continueAfterFailure = false
      let system = XCUIApplication(bundleIdentifier: "com.apple.springboard")
      for _ in 0..<12 {

        for text in ["允许完全访问", "允许完全访问所有照片", "允许", "Allow Full Access", "Allow"] {
          let target = system.alerts.containing(
            NSPredicate(format: "label CONTAINS %@", "FileTransfer")
          ).buttons[text].firstMatch
          if target.exists && target.isHittable {
            target.tap()
            break
          }
        }
        if app.staticTexts["本机就绪"].exists && !system.alerts.firstMatch.exists { break }
        Thread.sleep(forTimeInterval: 0.5)
      }
      XCTAssertTrue(app.staticTexts["本机就绪"].waitForExistence(timeout: 8))
      if !job.isHittable { app.swipeUp() }
      XCTAssertTrue(job.isHittable)
      job.tap()
      let view = app.buttons["查看文件"]
      XCTAssertTrue(view.waitForExistence(timeout: 5))
      let files = XCUIApplication(bundleIdentifier: "com.apple.DocumentsApp")
      if !view.isHittable { app.swipeUp() }
      view.tap()
      if files.wait(for: .runningForeground, timeout: 4) {
        let sample = files.descendants(matching: .any).matching(
          NSPredicate(format: "label CONTAINS %@", "sample")
        ).firstMatch
        XCTAssertTrue(sample.waitForExistence(timeout: 10), "Expected the received folder in Files")
        app.activate()
      } else {
        let close = app.buttons.matching(
          NSPredicate(format: "label IN %@", ["Cancel", "取消", "Close", "关闭"])
        ).firstMatch
        XCTAssertTrue(close.waitForExistence(timeout: 8))
        XCTAssertFalse(app.otherElements["ActivityListView"].exists)
        close.tap()
      }
      Thread.sleep(forTimeInterval: 1.5)
      XCTAssertTrue(view.isHittable)
      XCTAssertEqual(app.sheets.count, 0)
      XCTAssertEqual(app.alerts.count, 0)
    #else
      throw XCTSkip("Simulator only")
    #endif
  }
  func testInputFocus() throws {
    #if !targetEnvironment(simulator)
      throw XCTSkip("Use a disposable simulator")
    #else
      continueAfterFailure = false
      let app = XCUIApplication()
      app.launchEnvironment["FT_TEST_PORT"] = "41165"
      app.launch()
      let system = XCUIApplication(bundleIdentifier: "com.apple.springboard")
      for _ in 0..<16 {
        if app.staticTexts["本机就绪"].exists && !system.alerts.firstMatch.exists { break }
        for label in ["允许完全访问", "允许", "Allow Full Access", "Allow"] {
          let b = system.alerts.containing(NSPredicate(format: "label CONTAINS %@", "FileTransfer"))
            .buttons[label].firstMatch
          if b.exists && b.isHittable {
            b.tap()
            break
          }
        }
        Thread.sleep(forTimeInterval: 0.5)
      }
      XCTAssertTrue(app.staticTexts["本机就绪"].waitForExistence(timeout: 10))
      let keyboard = app.keyboards.firstMatch
      func noKeyboard(_ message: String) {
        XCTAssertTrue(keyboard.waitForNonExistence(timeout: 3), message)
      }
      func edit(_ field: XCUIElement) {
        XCTAssertTrue(field.waitForExistence(timeout: 5))
        field.tap()
        XCTAssertTrue(keyboard.waitForExistence(timeout: 10))
      }
      let editor = app.textViews.firstMatch
      noKeyboard("Home entered with the keyboard open")
      edit(editor)
      editor.typeText("Keep\nDraft")
      app.staticTexts["FileTransfer"].firstMatch.tap()
      noKeyboard("Outside tap")
      edit(editor)
      app.buttons["设备管理"].firstMatch.tap()
      let add = app.buttons["添加设备"].firstMatch
      XCTAssertTrue(add.waitForExistence(timeout: 5))
      noKeyboard("Push to devices")
      edit(app.textFields.firstMatch)
      add.tap()
      let host = app.textFields["请输入对方 IP"].firstMatch
      XCTAssertTrue(host.waitForExistence(timeout: 5))
      noKeyboard("Sheet presentation")
      edit(host)
      app.staticTexts["IP 地址"].firstMatch.tap()
      noKeyboard("Tap on sheet label")
      edit(host)
      app.buttons["取消"].firstMatch.tap()
      XCTAssertTrue(add.waitForExistence(timeout: 5))
      noKeyboard("Sheet dismissal")
      edit(app.textFields.firstMatch)
      app.buttons["返回，设备管理"].firstMatch.tap()
      XCTAssertTrue(editor.waitForExistence(timeout: 5))
      noKeyboard("Back to home")
      XCTAssertEqual(editor.value as? String, "Keep\nDraft")
    #endif
  }

  func testBusyQueue() throws {
    #if !targetEnvironment(simulator)
      throw XCTSkip("Use a disposable simulator")
    #else
      continueAfterFailure = false
      let app = XCUIApplication()
      app.launchEnvironment["FT_TEST_LOAD"] = "1"
      app.launch()
      func shot(_ name: String) {
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
      }
      let send = app.buttons["发送"].firstMatch
      XCTAssertTrue(send.waitForExistence(timeout: 10))
      let peer = app.buttons.matching(NSPredicate(format: "label CONTAINS %@", "产品设计工作室"))
        .firstMatch
      let local = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "我的 i"))
        .firstMatch
      let original = send.frame
      let left = local.frame
      let right = peer.frame
      shot("idle")
      send.tap()
      let pending = app.buttons["发送中"].firstMatch
      XCTAssertTrue(pending.waitForExistence(timeout: 2))
      XCTAssertEqual(pending.frame.width, original.width, accuracy: 0.5)
      XCTAssertEqual(pending.frame.minX, original.minX, accuracy: 0.5)
      XCTAssertEqual(peer.frame, right)
      XCTAssertEqual(local.frame, left)
      shot("busy")
      XCTAssertTrue(send.waitForExistence(timeout: 8))
      XCTAssertEqual(send.frame, original)
      let scroller = app.scrollViews.firstMatch
      scroller.swipeUp()
      scroller.swipeUp()
      shot("scrolled")
      let task = app.buttons.matching(NSPredicate(format: "label CONTAINS %@", "压力测试"))
        .allElementsBoundByIndex.first { $0.isHittable }
      try XCTUnwrap(task).tap()
      let back = app.buttons["返回，任务详情"].firstMatch
      XCTAssertTrue(back.waitForExistence(timeout: 4))
      shot("detail")
      back.tap()
      app.buttons["历史记录"].firstMatch.tap()
      XCTAssertTrue(app.buttons["返回，历史记录"].waitForExistence(timeout: 4))
      scroller.swipeUp()
      app.buttons["返回，历史记录"].firstMatch.tap()
      app.buttons["本机设置"].firstMatch.tap()
      XCTAssertTrue(app.buttons["复制地址"].waitForExistence(timeout: 4))
      shot("settings")
    #endif
  }
}
