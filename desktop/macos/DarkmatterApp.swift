


import AppKit
import Foundation
import WebKit
import AVFoundation
import Speech

// One reviewed, on-device dictation per foreground workspace. A page message
// alone cannot start the microphone, even if macOS permission already exists.
final class WorkspaceDictation: NSObject, WKScriptMessageHandlerWithReply {
    private var generation = UUID()
    private var reply: ((Any?, String?) -> Void)?
    private var engine: AVAudioEngine?
    private var request: SFSpeechAudioBufferRecognitionRequest?
    private var task: SFSpeechRecognitionTask?
    private var recognizer: SFSpeechRecognizer?
    private var transcript = ""
    private var sheet: NSAlert?
    var accepts: ((WKScriptMessage) -> Bool)?

    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage,
                               replyHandler: @escaping (Any?, String?) -> Void) {
        guard accepts?(message) == true, let window = message.webView?.window,
              let action = message.body as? String else { replyHandler(nil, "Unavailable"); return }
        if action == "cancel" || action == "finish" {
            if action == "finish", engine != nil {
                // Drain the last syllables before returning the draft.
                stopAudio()
                let token = generation
                DispatchQueue.main.asyncAfter(deadline: .now() + 2) { [weak self] in
                    guard let self, self.generation == token else { return }
                    self.end(self.transcript)
                }
            } else { end("") }
            replyHandler(nil, nil)
            return
        }
        guard action == "start", reply == nil, window.isKeyWindow, window.attachedSheet == nil,
              let speech = SFSpeechRecognizer(), speech.supportsOnDeviceRecognition else {
            replyHandler(nil, "Use system Dictation")
            return
        }
        let token = generation
        reply = replyHandler
        recognizer = speech
        let alert = NSAlert()
        sheet = alert
        alert.messageText = "Dictate a question to Amnion?"
        alert.informativeText = "Use this Mac’s microphone for up to 45 seconds. Speech is recognized on this device. Review the draft before running it."
        alert.addButton(withTitle: "Start dictation")
        alert.addButton(withTitle: "Cancel")
        alert.beginSheetModal(for: window) { [weak self] result in
            guard let self, token == self.generation else { return }
            self.sheet = nil
            guard result == .alertFirstButtonReturn else { self.end(""); return }
            SFSpeechRecognizer.requestAuthorization { state in
                DispatchQueue.main.async {
                    guard token == self.generation else { return }
                    guard state == .authorized else { self.end(nil); return }
                    AVCaptureDevice.requestAccess(for: .audio) { granted in
                        DispatchQueue.main.async {
                            guard token == self.generation else { return }
                            guard granted, window.isKeyWindow, NSApp.isActive else { self.end(nil); return }
                            self.listen(token)
                        }
                    }
                }
            }
        }
    }

    private func listen(_ token: UUID) {
        guard let speech = recognizer, speech.isAvailable, speech.supportsOnDeviceRecognition else {
            end(nil); return
        }
        let audio = AVAudioEngine()
        let node = audio.inputNode
        let format = node.outputFormat(forBus: 0)
        guard format.channelCount > 0, format.sampleRate > 0 else { end(nil); return }
        let buffer = SFSpeechAudioBufferRecognitionRequest()
        buffer.requiresOnDeviceRecognition = true
        buffer.shouldReportPartialResults = true
        engine = audio
        request = buffer
        node.installTap(onBus: 0, bufferSize: 1024, format: format) { samples, _ in buffer.append(samples) }
        task = speech.recognitionTask(with: buffer) { [weak self] result, error in
            DispatchQueue.main.async {
                guard let self, self.generation == token else { return }
                if let result { self.transcript = result.bestTranscription.formattedString }
                if result?.isFinal == true { self.end(self.transcript) }
                else if error != nil { self.end(nil) }
            }
        }
        do { try audio.start() } catch { end(nil); return }
        DispatchQueue.main.asyncAfter(deadline: .now() + 45) { [weak self] in
            guard let self, self.generation == token else { return }
            self.end(self.transcript)
        }
    }

    private func stopAudio() {
        engine?.stop()
        engine?.inputNode.removeTap(onBus: 0)
        engine = nil
        request?.endAudio()
        request = nil
    }

    func cancelRecording() {
        if task != nil { end("") }
    }

    func end(_ text: String?) {
        guard let callback = reply else { return }
        generation = UUID()
        reply = nil
        if let panel = sheet?.window, let parent = panel.sheetParent { parent.endSheet(panel) }
        sheet = nil
        stopAudio()
        task?.cancel()
        task = nil
        recognizer = nil
        transcript = ""
        callback(text, text == nil ? "Dictation unavailable" : nil)
    }
}



// AppKit normally uses bare Escape to leave full screen. Keep it inside
// the workspace, without taking keys from a sheet or an input method.
final class WorkspaceWindow: NSWindow {
    override func sendEvent(_ event: NSEvent) {
        if event.type == .keyDown, event.keyCode == 53, styleMask.contains(.fullScreen),
           event.modifierFlags.intersection([.command, .option, .control, .shift]).isEmpty,
           attachedSheet == nil, let web = contentView as? WKWebView,
           let view = firstResponder as? NSView, view === web || view.isDescendant(of: web),
           (view as? NSTextInputClient)?.hasMarkedText() != true {
            if !event.isARepeat {
                web.evaluateJavaScript("""
                    (document.activeElement || document).dispatchEvent(
                      new KeyboardEvent('keydown', {key:'Escape', code:'Escape', bubbles:true, cancelable:true}))
                    """, completionHandler: nil)
            }
            return
        }
        super.sendEvent(event)
    }
}

final class DarkmatterAppDelegate: NSObject, NSApplicationDelegate, WKNavigationDelegate, WKUIDelegate, WKScriptMessageHandler {
    private let dictation = WorkspaceDictation()

    func applicationWillResignActive(_ notification: Notification) {
        dictation.cancelRecording()
    }

    private var window: NSWindow!
    private var webView: WKWebView!
    private var serverProcess: Process?
    private var serverStdinPipe: Pipe?
    private var loopbackOriginURL: URL?
    private var parentWatchTimer: Timer?
    private var stdinEOFSource: DispatchSourceRead?
    private var sigIntSource: DispatchSourceSignal?
    private var sigTermSource: DispatchSourceSignal?

    func applicationDidFinishLaunching(_ notification: Notification) {
        installSignalHandlers()
        setupMenu()
        setupWindow()
        if let attachedURL = parseFlagValue("--url"), let parsed = parseLoopbackHTTPURL(attachedURL) {
            if let pidStr = parseFlagValue("--parent-pid"), let parentPID = Int32(pidStr), parentPID > 1 {
                startParentWatch(parentPID: parentPID)
            }
            startStdinEOFWatch()
            loadLoopbackURL(parsed)
            return
        }
        launchDarkmatterServer()
    }

    func applicationWillTerminate(_ notification: Notification) {
        dictation.end("")
        parentWatchTimer?.invalidate()
        parentWatchTimer = nil
        stdinEOFSource?.cancel()
        stdinEOFSource = nil
        stopServer()
    }

    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool {
        true
    }

    private func installSignalHandlers() {
        signal(SIGINT, SIG_IGN)
        signal(SIGTERM, SIG_IGN)
        let intSrc = DispatchSource.makeSignalSource(signal: SIGINT, queue: .main)
        intSrc.setEventHandler { [weak self] in
            self?.stopServer()
            NSApp.terminate(nil)
        }
        intSrc.resume()
        sigIntSource = intSrc

        let termSrc = DispatchSource.makeSignalSource(signal: SIGTERM, queue: .main)
        termSrc.setEventHandler { [weak self] in
            self?.stopServer()
            NSApp.terminate(nil)
        }
        termSrc.resume()
        sigTermSource = termSrc
    }

    private func parseFlagValue(_ flag: String) -> String? {
        let args = CommandLine.arguments
        guard let idx = args.firstIndex(of: flag), idx + 1 < args.count else { return nil }
        return args[idx + 1]
    }

    private func parseLoopbackHTTPURL(_ raw: String) -> URL? {
        guard let url = URL(string: raw),
              url.scheme?.lowercased() == "http",
              let host = url.host?.lowercased(),
              let port = url.port,
              port > 0
        else {
            return nil
        }
        guard host == "127.0.0.1" || host == "localhost" || host == "::1" else {
            return nil
        }
        return url
    }

    private func isSameExactOrigin(_ candidate: URL) -> Bool {
        guard let origin = loopbackOriginURL else { return false }
        guard candidate.scheme?.lowercased() == origin.scheme?.lowercased() else { return false }
        guard candidate.host?.lowercased() == origin.host?.lowercased() else { return false }
        let candPort = candidate.port ?? (candidate.scheme?.lowercased() == "https" ? 443 : 80)
        let origPort = origin.port ?? (origin.scheme?.lowercased() == "https" ? 443 : 80)
        return candPort == origPort
    }

    private func startParentWatch(parentPID: Int32) {
        parentWatchTimer = Timer.scheduledTimer(withTimeInterval: 0.4, repeats: true) { _ in
            if kill(parentPID, 0) != 0 && errno == ESRCH {
                NSApp.terminate(nil)
            }
        }
    }

    private func startStdinEOFWatch() {
        var st = stat()
        guard fstat(STDIN_FILENO, &st) == 0 else { return }
        let isPipe = (st.st_mode & S_IFMT) == S_IFIFO
        guard isPipe else { return }
        let src = DispatchSource.makeReadSource(fileDescriptor: STDIN_FILENO, queue: .main)
        src.setEventHandler {
            var buf = [UInt8](repeating: 0, count: 64)
            let n = read(STDIN_FILENO, &buf, buf.count)
            if n == 0 {
                NSApp.terminate(nil)
            }
        }
        src.resume()
        stdinEOFSource = src
    }

    @objc private func openSettings() {
        webView?.evaluateJavaScript("window.dispatchEvent(new Event('darkmatter:settings'))", completionHandler: nil)
    }

    // Web content can request a picker, never supply or retrieve a filesystem path.
    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) {
        guard message.frameInfo.isMainFrame,
              message.webView === webView, let url = message.frameInfo.request.url,
              isSameExactOrigin(url) else { return }
        switch message.name {
        case "chooseProjectFolder":
            chooseProjectFolder()
        case "openDarkmatterAccount":
            // Never accept a destination, account or workspace from the page.
            if let destination = URL(string: "https://decapodlabs.ai/darkmatter/") {
                NSWorkspace.shared.open(destination)
            }
        default:
            return
        }
    }

    static func saveProjectFolder(_ folder: URL, preference: URL) throws {
        let fm = FileManager.default
        try fm.createDirectory(at: preference.deletingLastPathComponent(), withIntermediateDirectories: true,
                               attributes: [.posixPermissions: 0o700])
        if fm.fileExists(atPath: preference.path) {
            let previous = try Data(contentsOf: preference)
            try previous.write(to: preference.appendingPathExtension("previous"), options: .atomic)
        }
        try Data(folder.path.utf8).write(to: preference, options: .atomic)
    }

    @objc private func chooseProjectFolder() {
        guard window.attachedSheet == nil else { return }
        let home = FileManager.default.homeDirectoryForCurrentUser
        let preference = home.appendingPathComponent("Library/Application Support/Darkmatter/scan-root")
        let current = (try? String(contentsOf: preference, encoding: .utf8)) ?? home.appendingPathComponent("src").path
        let picker = NSOpenPanel()
        picker.title = "Project Folder"
        picker.message = "Choose the parent folder of your projects. Darkmatter will scan its immediate subfolders the next time you launch without a source override."
        picker.prompt = "Use Folder"
        picker.canChooseDirectories = true
        picker.canChooseFiles = false
        picker.allowsMultipleSelection = false
        picker.directoryURL = URL(fileURLWithPath: current, isDirectory: true)
        picker.beginSheetModal(for: window) { result in
            guard result == .OK, let folder = picker.url, folder.isFileURL else { return }
            do {
                try Self.saveProjectFolder(folder, preference: preference)
            } catch {
                NSAlert(error: error).runModal()
            }
        }
    }

    @objc private func selectAllOrOpenAmnion(_ sender: NSMenuItem) {
        guard let view = webView, view.window?.isKeyWindow == true else {
            NSApp.sendAction(#selector(NSText.selectAll(_:)), to: nil, from: sender)
            return
        }
        let dispatch = "window.dispatchEvent(new Event('darkmatter:amnion', {cancelable:true}))"
        view.evaluateJavaScript(dispatch) { result, _ in
            if result as? Bool != false && view.window?.isKeyWindow == true {
                NSApp.sendAction(#selector(NSText.selectAll(_:)), to: nil, from: sender)
            }
        }
    }

    private func setupMenu() {
        let mainMenu = NSMenu()

        let appItem = NSMenuItem()
        let appMenu = NSMenu(title: "Darkmatter")
        appMenu.addItem(withTitle: "About Darkmatter", action: #selector(NSApplication.orderFrontStandardAboutPanel(_:)), keyEquivalent: "")
        appMenu.addItem(.separator())
        appMenu.addItem(withTitle: "Settings…", action: #selector(openSettings), keyEquivalent: ",").target = self
        appMenu.addItem(.separator())
        appMenu.addItem(withTitle: "Choose Project Folder…", action: #selector(chooseProjectFolder), keyEquivalent: "").target = self
        appMenu.addItem(withTitle: "Hide Darkmatter", action: #selector(NSApplication.hide(_:)), keyEquivalent: "h")
        appMenu.addItem(withTitle: "Quit Darkmatter", action: #selector(NSApplication.terminate(_:)), keyEquivalent: "q")
        appItem.submenu = appMenu
        mainMenu.addItem(appItem)

        let editItem = NSMenuItem()
        let editMenu = NSMenu(title: "Edit")
        editMenu.addItem(withTitle: "Undo", action: Selector(("undo:")), keyEquivalent: "z")
        editMenu.addItem(withTitle: "Redo", action: Selector(("redo:")), keyEquivalent: "Z")
        editMenu.addItem(.separator())
        editMenu.addItem(withTitle: "Cut", action: #selector(NSText.cut(_:)), keyEquivalent: "x")
        editMenu.addItem(withTitle: "Copy", action: #selector(NSText.copy(_:)), keyEquivalent: "c")
        editMenu.addItem(withTitle: "Paste", action: #selector(NSText.paste(_:)), keyEquivalent: "v")
        editMenu.addItem(withTitle: "Select All", action: #selector(selectAllOrOpenAmnion(_:)), keyEquivalent: "a").target = self
        editItem.submenu = editMenu
        mainMenu.addItem(editItem)

        let viewItem = NSMenuItem()
        let viewMenu = NSMenu(title: "View")
        viewMenu.addItem(withTitle: "Reload", action: #selector(reloadWebView), keyEquivalent: "r")
        viewMenu.addItem(withTitle: "Toggle Full Screen", action: #selector(NSWindow.toggleFullScreen(_:)), keyEquivalent: "f")
            .keyEquivalentModifierMask = [.control, .command]
        viewItem.submenu = viewMenu
        mainMenu.addItem(viewItem)

        NSApp.mainMenu = mainMenu
    }

    private func setupWindow() {
        let rect = NSRect(x: 0, y: 0, width: 1440, height: 920)
        window = WorkspaceWindow(
            contentRect: rect,
            styleMask: [.titled, .closable, .miniaturizable, .resizable, .fullSizeContentView],
            backing: .buffered,
            defer: false
        )
        window.title = "Darkmatter"
        window.titleVisibility = .hidden
        window.titlebarAppearsTransparent = true
        window.backgroundColor = NSColor(red: 0.035, green: 0.035, blue: 0.043, alpha: 1.0)
        window.center()

        let cfg = WKWebViewConfiguration()

        cfg.websiteDataStore = .nonPersistent()
        dictation.accepts = { [weak self] message in
            guard let self, message.frameInfo.isMainFrame, message.webView === self.webView,
                  let url = message.frameInfo.request.url else { return false }
            return self.isSameExactOrigin(url)
        }
        cfg.userContentController.addScriptMessageHandler(dictation, contentWorld: .page, name: "workspaceDictation")
        cfg.userContentController.add(self, name: "chooseProjectFolder")
        cfg.userContentController.add(self, name: "openDarkmatterAccount")
        if let build = Bundle.main.object(forInfoDictionaryKey: "CFBundleVersion") as? String,
           build.range(of: #"^[0-9]+(\.[0-9]+)*$"#, options: .regularExpression) != nil {
            let script = WKUserScript(source: "window.darkmatterDesktopBuild = '\(build)'",
                                      injectionTime: .atDocumentStart, forMainFrameOnly: true)
            cfg.userContentController.addUserScript(script)
        }
        cfg.preferences.setValue(false, forKey: "allowFileAccessFromFileURLs")
        webView = WKWebView(frame: rect, configuration: cfg)
        webView.navigationDelegate = self
        webView.uiDelegate = self
        webView.setValue(false, forKey: "drawsBackground")
        webView.autoresizingMask = [.width, .height]

        window.contentView = webView
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    @objc private func reloadWebView() {
        webView.reload()
    }

    private func resolveDarkmatterBinary() -> String {
        if let envBin = ProcessInfo.processInfo.environment["DARKMATTER_BIN"], !envBin.isEmpty, FileManager.default.isExecutableFile(atPath: envBin) {
            return envBin
        }
        if let res = Bundle.main.resourcePath {
            let bundled = (res as NSString).appendingPathComponent("darkmatter")
            if FileManager.default.isExecutableFile(atPath: bundled) {
                return bundled
            }
        }
        if let appDir = Bundle.main.bundleURL.deletingLastPathComponent().path as String? {
            let siblingBin = ((appDir as NSString).appendingPathComponent("../bin/darkmatter") as NSString).standardizingPath
            if FileManager.default.isExecutableFile(atPath: siblingBin) {
                return siblingBin
            }
        }
        for candidate in ["/opt/homebrew/bin/darkmatter", "/usr/local/bin/darkmatter"] {
            if FileManager.default.isExecutableFile(atPath: candidate) {
                return candidate
            }
        }
        return "/opt/homebrew/bin/darkmatter"
    }

    private func launchDarkmatterServer() {
        let bin = resolveDarkmatterBinary()
        guard FileManager.default.isExecutableFile(atPath: bin) else {
            showStartupError("Darkmatter binary not found at \(bin). Install with: brew install decapodlabs/tap/darkmatter")
            return
        }

        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: bin)
        var args = ["-addr", "127.0.0.1:0", "-no-open", "-exit-on-stdin-eof"]
        let extraArgs = Array(CommandLine.arguments.dropFirst())
        if !extraArgs.isEmpty {
            args.append(contentsOf: extraArgs)
        }
        proc.arguments = args

        let inPipe = Pipe()
        proc.standardInput = inPipe
        serverStdinPipe = inPipe

        let outPipe = Pipe()
        proc.standardOutput = outPipe
        proc.standardError = outPipe

        var accumulated = ""
        let handle = outPipe.fileHandleForReading
        handle.readabilityHandler = { [weak self] fh in
            let data = fh.availableData
            guard !data.isEmpty, let chunk = String(data: data, encoding: .utf8) else { return }
            accumulated += chunk
            if let range = accumulated.range(of: #"http://127\.0\.0\.1:[0-9]+"#, options: .regularExpression) {
                let urlStr = String(accumulated[range])
                fh.readabilityHandler = nil
                DispatchQueue.main.async {
                    if let parsed = self?.parseLoopbackHTTPURL(urlStr) {
                        self?.loadLoopbackURL(parsed)
                    } else {
                        self?.showStartupError("Refused non-loopback server origin.")
                    }
                }
            }
        }

        do {
            try proc.run()
            serverProcess = proc
        } catch {
            showStartupError("Failed to launch Darkmatter server: \(error.localizedDescription)")
        }
    }

    private func loadLoopbackURL(_ url: URL) {
        loopbackOriginURL = url
        webView.load(URLRequest(url: url))
    }

    private func showStartupError(_ message: String) {
        let escaped = message
            .replacingOccurrences(of: "&", with: "&amp;")
            .replacingOccurrences(of: "<", with: "&lt;")
            .replacingOccurrences(of: ">", with: "&gt;")
        let html = """
        <!doctype html><html><body style="background:#09090b;color:#eef1f7;font-family:-apple-system,sans-serif;padding:48px;">
        <h2>Darkmatter</h2><p style="color:#a1a1aa;">\(escaped)</p></body></html>
        """
        webView.loadHTMLString(html, baseURL: nil)
    }

    private func stopServer() {
        serverStdinPipe?.fileHandleForWriting.closeFile()
        serverStdinPipe = nil
        guard let proc = serverProcess, proc.isRunning else {
            serverProcess = nil
            return
        }
        proc.terminate()
        let deadline = Date().addingTimeInterval(2.5)
        while proc.isRunning && Date() < deadline {
            Thread.sleep(forTimeInterval: 0.05)
        }
        if proc.isRunning {
            kill(proc.processIdentifier, SIGKILL)
        }
        serverProcess = nil
    }




    func webView(
        _ webView: WKWebView,
        decidePolicyFor navigationAction: WKNavigationAction,
        decisionHandler: @escaping (WKNavigationActionPolicy) -> Void
    ) {
        guard let url = navigationAction.request.url else {
            decisionHandler(.cancel)
            return
        }
        if navigationAction.targetFrame?.isMainFrame == true { dictation.end("") }
        if url.absoluteString == "about:blank" {
            decisionHandler(.allow)
            return
        }
        if isSameExactOrigin(url) {
            decisionHandler(.allow)
            return
        }
        if url.scheme?.lowercased() == "https", let host = url.host, !host.isEmpty {
            NSWorkspace.shared.open(url)
            decisionHandler(.cancel)
            return
        }
        decisionHandler(.cancel)
    }

    func webView(
        _ webView: WKWebView,
        createWebViewWith configuration: WKWebViewConfiguration,
        for navigationAction: WKNavigationAction,
        windowFeatures: WKWindowFeatures
    ) -> WKWebView? {
        if let url = navigationAction.request.url, url.scheme?.lowercased() == "https", let host = url.host, !host.isEmpty {
            NSWorkspace.shared.open(url)
        }
        return nil
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.regular)
let delegate = DarkmatterAppDelegate()
app.delegate = delegate
app.run()
