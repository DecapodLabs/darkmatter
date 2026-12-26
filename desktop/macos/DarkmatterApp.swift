


import AppKit
import Foundation
import WebKit
import AVFoundation
import Speech

// Only the official Apple silicon Homebrew installation participates.
// A release may change the version and archive checksum, never the recipe.
struct DesktopRelease {
    let version: String
    let checksum: String

    static func newer(_ candidate: String, than current: String) -> Bool {
        func numbers(_ value: String) -> [Int]? {
            guard value.range(of: #"^[0-9]+\.[0-9]+\.[0-9]+$"#, options: .regularExpression) != nil else { return nil }
            let parts = value.split(separator: ".").compactMap { Int($0) }
            return parts.count == 3 ? parts : nil
        }
        guard let old = numbers(current), let new = numbers(candidate) else { return false }
        return old.lexicographicallyPrecedes(new)
    }

    static func parse(_ formula: String) -> DesktopRelease? {
        func field(_ key: String) -> String? {
            let lines = formula.split(separator: "\n").map { $0.trimmingCharacters(in: .whitespaces) }
                .filter { $0.hasPrefix(key + " \"") && $0.hasSuffix("\"") }
            guard lines.count == 1 else { return nil }
            return String(lines[0].dropFirst(key.count + 2).dropLast())
        }
        guard let version = field("version"), let checksum = field("sha256"),
              checksum.range(of: #"^[0-9a-f]{64}$"#, options: .regularExpression) != nil else { return nil }
        return DesktopRelease(version: version, checksum: checksum)
    }

    static func upgrade(from base: String, to candidate: String, running: String) -> DesktopRelease? {
        guard let old = parse(base), let next = parse(candidate), old.version == running,
              newer(next.version, than: running), old.checksum != next.checksum else { return nil }
        let expected = base.replacingOccurrences(of: "version \"\(running)\"", with: "version \"\(next.version)\"")
            .replacingOccurrences(of: old.checksum, with: next.checksum)
        return expected == candidate ? next : nil
    }

    static func arguments(_ args: [String], environment: [String: String]) -> [String]? {
        guard environment["DARKMATTER_BIN"] == nil,
              !["true","1"].contains(environment["DARKMATTER_AIR_GAP"]?.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() ?? "") else { return nil }
        var options = args
        if args.first == "--url" {
            guard args.count >= 5, args[2] == "--parent-pid", args[4] == "--workspace-resume" else { return nil }
            options = Array(args.dropFirst(5))
        }
        let keys = ["repo", "repos", "scan", "scan-dirs", "snapshot", "group", "fixture", "read-only"]
        return options.allSatisfy { arg in keys.contains { arg.hasPrefix("--" + $0 + "=") } } ? options : nil
    }
}

struct HomebrewUpdate {
    static let prefix = "/opt/homebrew"
    static let tap = prefix + "/Library/Taps/decapodlabs/homebrew-tap"
    static let formula = "decapodlabs/tap/darkmatter"
    static let opt = prefix + "/opt/darkmatter"
    static let cellar = prefix + "/Cellar/darkmatter/"
    static let app = "/libexec/Darkmatter.app"
    let running: String
    let recipe: String
    let arguments: [String]

    init?() {
        guard let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String,
              Bundle.main.bundleURL.resolvingSymlinksInPath().path == Self.cellar + version + Self.app,
              let original = try? String(contentsOfFile: Self.cellar + version + "/.brew/darkmatter.rb", encoding: .utf8),
              DesktopRelease.parse(original)?.version == version,
              let flags = DesktopRelease.arguments(Array(CommandLine.arguments.dropFirst()), environment: ProcessInfo.processInfo.environment)
        else { return nil }
        running = version
        recipe = original
        arguments = flags
    }

    enum Failure: Error { case unavailable }

    // Background worker only. Never invoke a shell, prompt for Git credentials
    // or pass the workspace environment to a package-manager command.
    private func run(_ path: String, _ arguments: [String]) throws -> String {
        let process = Process()
        process.executableURL = URL(fileURLWithPath: path)
        process.currentDirectoryURL = URL(fileURLWithPath: Self.tap)
        process.arguments = arguments
        process.environment = [
            "HOME": NSHomeDirectory(), "PATH": "/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin",
            "GIT_TERMINAL_PROMPT": "0", "HOMEBREW_NO_AUTO_UPDATE": "1",
            "HOMEBREW_NO_INSTALL_CLEANUP": "1", "HOMEBREW_NO_ANALYTICS": "1",
            "HOMEBREW_NO_ENV_HINTS": "1", "NONINTERACTIVE": "1"
        ]
        process.standardInput = FileHandle.nullDevice
        process.standardError = FileHandle.nullDevice
        let output = Pipe()
        process.standardOutput = output
        try process.run()
        let timeout = DispatchWorkItem { if process.isRunning { process.terminate() } }
        DispatchQueue.global().asyncAfter(deadline: .now() + 180, execute: timeout)
        defer { timeout.cancel() }
        let data = output.fileHandleForReading.readDataToEndOfFile()
        process.waitUntilExit()
        guard process.terminationStatus == 0 else { throw Failure.unavailable }
        return String(decoding: data, as: UTF8.self)
    }

    private func git(_ args: String...) throws -> String {
        try run("/usr/bin/git", args)
    }

    private func checkTap() throws {
        let origin = try git("remote", "get-url", "origin").trimmingCharacters(in: .newlines).lowercased()
        guard ["https://github.com/decapodlabs/homebrew-tap", "https://github.com/decapodlabs/homebrew-tap.git"].contains(origin),
              try git("branch", "--show-current") == "main\n",
              try git("status", "--porcelain").isEmpty else { throw Failure.unavailable }
    }

    func installed() -> String? {
        let keg = URL(fileURLWithPath: Self.opt).resolvingSymlinksInPath().path
        guard let local = try? String(contentsOfFile: keg + "/.brew/darkmatter.rb", encoding: .utf8),
              let next = DesktopRelease.upgrade(from: recipe, to: local, running: running),
              keg == Self.cellar + next.version,
              let plist = NSDictionary(contentsOfFile: keg + Self.app + "/Contents/Info.plist"),
              plist["CFBundleShortVersionString"] as? String == next.version else { return nil }
        return next.version
    }

    // The tap publishes one concise subject per release. Ignore unrelated
    // subjects and never display unbounded commit contents in the workspace.
    func summary(for version: String) -> String {
        let prefix = "Publish Darkmatter \(version) with "
        guard let subject = try? git("log", "-1", "--format=%s", "--", "Formula/darkmatter.rb"),
              subject.hasPrefix(prefix), subject.count <= 165 else { return "A new desktop release is ready." }
        let text = subject.dropFirst(prefix.count).trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty, text.rangeOfCharacter(from: .controlCharacters) == nil else { return "A new desktop release is ready." }
        return text.prefix(1).uppercased() + text.dropFirst()
    }

    func fetch() throws -> String? {
        if let version = installed() { return version }
        try checkTap()
        _ = try git("fetch", "--quiet", "--no-tags", "--no-recurse-submodules", "origin", "refs/heads/main:refs/remotes/origin/main")
        let revision = try git("rev-parse", "origin/main").trimmingCharacters(in: .newlines)
        guard try git("ls-tree", revision, "Formula/darkmatter.rb").hasPrefix("100644 blob ") else {
            throw Failure.unavailable
        }
        let proposed = try git("show", revision + ":Formula/darkmatter.rb")
        if proposed == recipe { return nil }
        guard let next = DesktopRelease.upgrade(from: recipe, to: proposed, running: running) else { throw Failure.unavailable }
        try checkTap()
        let changes = try git("diff", "--name-only", "HEAD", revision).split(separator: "\n")
        guard changes.allSatisfy({ ["Formula/darkmatter.rb", "README.md"].contains($0) }) else { throw Failure.unavailable }
        _ = try git("merge", "--ff-only", "--quiet", revision)
        try verifyFormula(next.version)
        _ = try run(Self.prefix + "/bin/brew", ["fetch", "--formula", Self.formula])
        return next.version
    }

    private func verifyFormula(_ version: String) throws {
        try checkTap()
        let file = try String(contentsOfFile: Self.tap + "/Formula/darkmatter.rb", encoding: .utf8)
        guard DesktopRelease.upgrade(from: recipe, to: file, running: running)?.version == version else { throw Failure.unavailable }
    }

    func install(_ version: String) throws -> URL {
        if installed() != version {
            try verifyFormula(version)
            _ = try run(Self.prefix + "/bin/brew", ["upgrade", "--formula", Self.formula])
        }
        guard installed() == version else { throw Failure.unavailable }
        let root = Self.cellar + version
        _ = try run("/usr/bin/codesign", ["--verify", "--deep", "--strict", root + Self.app])
        let report = try run(root + "/bin/darkmatter", ["--version"])
        guard report.hasPrefix("darkmatter " + version + " (DecapodLabs)\n") else { throw Failure.unavailable }
        return URL(fileURLWithPath: root + Self.app + "/Contents/MacOS/DarkmatterDesktop")
    }
}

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



// Security policy for the native isolated browser surface (#121 / #122).
// External web content runs in completely separate WKWebView instances with zero
// Darkmatter script message handlers, a separate nonPersistent websiteDataStore,
// and strict denial of Darkmatter loopback, file://, javascript:, data:, and metadata hosts.
struct IsolatedBrowserPolicy {
    enum Decision: Equatable {
        case allowEmbedded
        case openExternal
        case deny(String)
    }

    static let blockedSchemes: Set<String> = [
        "javascript", "file", "data", "blob", "vbscript", "about",
        "ftp", "ssh", "tel", "mailto", "ws", "wss", "chrome", "webkit"
    ]
    static let metadataHosts: Set<String> = [
        "169.254.169.254", "169.254.170.2", "100.100.100.200",
        "metadata.google.internal", "metadata", "fd00:ec2::254"
    ]
    static let externalHandoffHosts: Set<String> = [
        "accounts.google.com",
        "login.microsoftonline.com",
        "checkout.stripe.com",
        "billing.stripe.com"
    ]

    private static func isObfuscatedIPv4Host(_ host: String) -> Bool {
        if UInt64(host) != nil { return true }
        if host.hasPrefix("0x") || host.hasPrefix("0X"), UInt64(host.dropFirst(2), radix: 16) != nil { return true }
        let parts = host.split(separator: ".", omittingEmptySubsequences: false)
        if parts.count >= 2 && parts.count <= 4 {
            var allNumeric = true
            var hasObfuscated = false
            for p in parts {
                if p.isEmpty { return true }
                if p.hasPrefix("0x") || p.hasPrefix("0X") {
                    hasObfuscated = true
                    if UInt64(p.dropFirst(2), radix: 16) == nil { allNumeric = false; break }
                    continue
                }
                if p.count > 1 && p.hasPrefix("0") { hasObfuscated = true }
                if !p.allSatisfy({ $0 >= "0" && $0 <= "9" }) { allNumeric = false; break }
            }
            if allNumeric && (hasObfuscated || parts.count != 4) { return true }
        }
        return false
    }

    private static func parseIPv4Octets(_ host: String) -> [UInt8]? {
        let parts = host.split(separator: ".", omittingEmptySubsequences: false)
        guard parts.count == 4 else { return nil }
        var octets: [UInt8] = []
        for p in parts {
            guard !p.isEmpty, p.allSatisfy({ $0 >= "0" && $0 <= "9" }),
                  !(p.count > 1 && p.hasPrefix("0")),
                  let v = UInt8(p) else { return nil }
            octets.append(v)
        }
        return octets
    }

    private static func classifyIPv4(_ o: [UInt8]) -> String? {
        if o[0] == 127 { return "loopback" }
        if o[0] == 0 { return "unspecified" }
        if o[0] == 169 && o[1] == 254 { return "link_local" }
        if o[0] == 10 { return "private" }
        if o[0] == 172 && o[1] >= 16 && o[1] <= 31 { return "private" }
        if o[0] == 192 && o[1] == 168 { return "private" }
        if o[0] == 100 && o[1] >= 64 && o[1] <= 127 { return "cgnat" }
        if o[0] >= 224 { return "multicast" }
        return nil
    }

    private static func classifyIPv6(_ host: String) -> String? {
        var h = host.lowercased()
        if h.hasPrefix("[") && h.hasSuffix("]") { h = String(h.dropFirst().dropLast()) }
        if let pct = h.firstIndex(of: "%") { h = String(h[..<pct]) }
        guard h.contains(":") else { return nil }
        if h == "::1" || h == "0:0:0:0:0:0:0:1" { return "loopback" }
        if h == "::" || h == "0:0:0:0:0:0:0:0" { return "unspecified" }
        if h.hasPrefix("::ffff:") {
            let tail = String(h.dropFirst("::ffff:".count))
            if let v4 = parseIPv4Octets(tail) { return classifyIPv4(v4) ?? "ipv4_mapped" }
            let hexParts = tail.split(separator: ":")
            if hexParts.count == 2,
               let hi = UInt16(hexParts[0], radix: 16),
               let lo = UInt16(hexParts[1], radix: 16) {
                let v4: [UInt8] = [UInt8(hi >> 8), UInt8(hi & 0xff), UInt8(lo >> 8), UInt8(lo & 0xff)]
                return classifyIPv4(v4) ?? "ipv4_mapped"
            }
            return "private"
        }
        if h.hasPrefix("fe8") || h.hasPrefix("fe9") || h.hasPrefix("fea") || h.hasPrefix("feb") { return "link_local" }
        if h.hasPrefix("fc") || h.hasPrefix("fd") { return "private" }
        if h.hasPrefix("ff") { return "multicast" }
        return nil
    }

    static func evaluate(url: URL, darkmatterPort: Int?, allowedLocalPreviewPorts: Set<Int> = []) -> Decision {
        let rawStr = url.absoluteString
        if rawStr.count > 2048 || rawStr.contains("\\") || rawStr.unicodeScalars.contains(where: { $0.value <= 0x20 || $0.value == 0x7f }) {
            return .deny("control_or_whitespace_char")
        }
        guard let scheme = url.scheme?.lowercased(), !scheme.isEmpty else {
            return .deny("missing_scheme")
        }
        if blockedSchemes.contains(scheme) {
            return .deny("blocked_scheme")
        }
        guard scheme == "https" || scheme == "http" else {
            return .deny("unsupported_scheme")
        }
        if url.user != nil || url.password != nil {
            return .deny("embedded_credentials_denied")
        }
        guard let rawHost = url.host?.lowercased(), !rawHost.isEmpty else {
            return .deny("missing_host")
        }
        let cleanHost = rawHost.hasPrefix("[") && rawHost.hasSuffix("]")
            ? String(rawHost.dropFirst().dropLast()) : rawHost
        if metadataHosts.contains(cleanHost) {
            return .deny("metadata_endpoint_blocked")
        }
        if isObfuscatedIPv4Host(cleanHost) {
            return .deny("obfuscated_ip_blocked")
        }
        let effectivePort = url.port ?? (scheme == "https" ? 443 : 80)

        if let v4 = parseIPv4Octets(cleanHost), let cls = classifyIPv4(v4) {
            if cls == "loopback" {
                if let dmPort = darkmatterPort, effectivePort == dmPort {
                    return .deny("darkmatter_loopback_isolated")
                }
                if cleanHost == "127.0.0.1" && allowedLocalPreviewPorts.contains(effectivePort) {
                    return .allowEmbedded
                }
                return .deny("private_localhost_blocked")
            }
            if cls == "link_local" {
                return .deny("metadata_endpoint_blocked")
            }
            return .deny("private_network_blocked")
        }
        if let cls6 = classifyIPv6(cleanHost) {
            if cls6 == "loopback" {
                if let dmPort = darkmatterPort, effectivePort == dmPort {
                    return .deny("darkmatter_loopback_isolated")
                }
                if cleanHost == "::1" && allowedLocalPreviewPorts.contains(effectivePort) {
                    return .allowEmbedded
                }
                return .deny("private_localhost_blocked")
            }
            if cls6 == "link_local" {
                return .deny("metadata_endpoint_blocked")
            }
            return .deny("private_network_blocked")
        }

        if cleanHost == "localhost" {
            if let dmPort = darkmatterPort, effectivePort == dmPort {
                return .deny("darkmatter_loopback_isolated")
            }
            if allowedLocalPreviewPorts.contains(effectivePort) {
                return .allowEmbedded
            }
            return .deny("private_localhost_blocked")
        }
        if cleanHost.hasSuffix(".localhost") || cleanHost.hasSuffix(".local") ||
           cleanHost.hasSuffix(".internal") || cleanHost.hasSuffix(".home.arpa") || cleanHost.hasSuffix(".") {
            return .deny("local_or_internal_domain_blocked")
        }
        if scheme == "http" {
            return .deny("cleartext_remote_http_denied")
        }
        if externalHandoffHosts.contains(cleanHost) || (cleanHost == "github.com" && url.path.hasPrefix("/login")) {
            return .openExternal
        }
        return .allowEmbedded
    }

    static func evaluatePopup(url: URL, userInitiated: Bool, darkmatterPort: Int?, allowedLocalPreviewPorts: Set<Int> = []) -> Decision {
        guard userInitiated else {
            return .deny("popup_without_user_gesture")
        }
        switch evaluate(url: url, darkmatterPort: darkmatterPort, allowedLocalPreviewPorts: allowedLocalPreviewPorts) {
        case .deny(let reason):
            return .deny(reason)
        case .allowEmbedded, .openExternal:
            return .openExternal
        }
    }

    static func evaluateResponse(url: URL, canShowMIMEType: Bool, contentDisposition: String?, darkmatterPort: Int?, allowedLocalPreviewPorts: Set<Int> = []) -> Decision {
        if case .deny(let reason) = evaluate(url: url, darkmatterPort: darkmatterPort, allowedLocalPreviewPorts: allowedLocalPreviewPorts) {
            return .deny("redirect_target_denied:" + reason)
        }
        if let disp = contentDisposition?.lowercased(), disp.contains("attachment") {
            return .deny("untrusted_download_denied")
        }
        if !canShowMIMEType {
            return .deny("untrusted_download_denied")
        }
        return .allowEmbedded
    }
}

// Manages native isolated WKWebView tabs for external browsing (#122 / #121).
// Never registers Darkmatter message handlers or injects trusted scripts into external pages.
final class IsolatedBrowserManager: NSObject, WKNavigationDelegate, WKUIDelegate {
    private weak var hostWindow: NSWindow?
    private var darkmatterPortProvider: () -> Int?
    private var tabs: [String: WKWebView] = [:]
    private var activeTabId: String?
    private var lastFrame: NSRect = .zero
    private var isVisible = false
    private var suspendedByHost = false
    private var isolatedStore = WKWebsiteDataStore.nonPersistent()

    init(window: NSWindow, darkmatterPortProvider: @escaping () -> Int?) {
        self.hostWindow = window
        self.darkmatterPortProvider = darkmatterPortProvider
        super.init()
    }

    private func makeIsolatedWebView(frame: NSRect) -> WKWebView {
        let cfg = WKWebViewConfiguration()
        cfg.websiteDataStore = isolatedStore
        cfg.preferences.setValue(false, forKey: "allowFileAccessFromFileURLs")
        cfg.preferences.javaScriptCanOpenWindowsAutomatically = false
        // Zero WKScriptMessageHandlers and zero WKUserScripts: external pages cannot reach Darkmatter IPC.
        let view = WKWebView(frame: frame, configuration: cfg)
        view.navigationDelegate = self
        view.uiDelegate = self
        view.isHidden = true
        return view
    }

    func handleCommand(_ payload: [String: Any]) {
        guard let action = payload["action"] as? String else { return }
        switch action {
        case "openTab":
            guard let tabId = payload["tabId"] as? String,
                  let rawUrl = payload["url"] as? String,
                  let url = URL(string: rawUrl) else { return }
            let decision = IsolatedBrowserPolicy.evaluate(url: url, darkmatterPort: darkmatterPortProvider())
            switch decision {
            case .allowEmbedded:
                let view = tabs[tabId] ?? makeIsolatedWebView(frame: lastFrame)
                if tabs[tabId] == nil {
                    tabs[tabId] = view
                    hostWindow?.contentView?.addSubview(view)
                }
                activeTabId = tabId
                view.load(URLRequest(url: url))
                layoutTabs()
            case .openExternal:
                NSWorkspace.shared.open(url)
            case .deny:
                return
            }
        case "navigate":
            guard let tabId = payload["tabId"] as? String,
                  let rawUrl = payload["url"] as? String,
                  let url = URL(string: rawUrl),
                  let view = tabs[tabId] else { return }
            switch IsolatedBrowserPolicy.evaluate(url: url, darkmatterPort: darkmatterPortProvider()) {
            case .allowEmbedded:
                view.load(URLRequest(url: url))
            case .openExternal:
                NSWorkspace.shared.open(url)
            case .deny:
                return
            }
        case "activateTab":
            if let tabId = payload["tabId"] as? String, tabs[tabId] != nil {
                activeTabId = tabId
                layoutTabs()
            }
        case "closeTab":
            if let tabId = payload["tabId"] as? String, let view = tabs.removeValue(forKey: tabId) {
                view.stopLoading()
                view.removeFromSuperview()
                if activeTabId == tabId { activeTabId = tabs.keys.first }
                layoutTabs()
            }
        case "back":
            if let tabId = payload["tabId"] as? String { tabs[tabId]?.goBack() }
        case "forward":
            if let tabId = payload["tabId"] as? String { tabs[tabId]?.goForward() }
        case "reload":
            if let tabId = payload["tabId"] as? String { tabs[tabId]?.reload() }
        case "find":
            if let tabId = payload["tabId"] as? String, let query = payload["query"] as? String, !query.isEmpty {
                let cfg = WKFindConfiguration()
                cfg.caseSensitive = false
                tabs[tabId]?.find(query, configuration: cfg) { _ in }
            }
        case "setBounds":
            guard let content = hostWindow?.contentView else { return }
            let x = CGFloat((payload["x"] as? NSNumber)?.doubleValue ?? 0)
            let yTop = CGFloat((payload["y"] as? NSNumber)?.doubleValue ?? 0)
            let w = max(0, CGFloat((payload["width"] as? NSNumber)?.doubleValue ?? 0))
            let h = max(0, CGFloat((payload["height"] as? NSNumber)?.doubleValue ?? 0))
            let flippedY = max(0, content.bounds.height - yTop - h)
            lastFrame = NSRect(x: x, y: flippedY, width: w, height: h)
            if let vis = payload["visible"] as? Bool { isVisible = vis }
            layoutTabs()
        case "setVisible":
            if let vis = payload["visible"] as? Bool {
                isVisible = vis
                layoutTabs()
            }
        case "openExternal":
            if let rawUrl = payload["url"] as? String, let url = URL(string: rawUrl) {
                if case .deny = IsolatedBrowserPolicy.evaluate(url: url, darkmatterPort: darkmatterPortProvider()) {
                    return
                }
                NSWorkspace.shared.open(url)
            }
        case "clearData":
            clearAll()
        default:
            return
        }
    }

    func layoutTabs() {
        for (id, view) in tabs {
            let show = isVisible && !suspendedByHost && id == activeTabId && lastFrame.width > 10 && lastFrame.height > 10
            view.frame = lastFrame
            view.isHidden = !show
        }
    }

    func setHostSuspended(_ suspended: Bool) {
        suspendedByHost = suspended
        layoutTabs()
    }

    func clearAll() {
        for (_, view) in tabs {
            view.stopLoading()
            view.removeFromSuperview()
        }
        tabs.removeAll()
        activeTabId = nil
        isVisible = false
        isolatedStore = WKWebsiteDataStore.nonPersistent()
    }

    func webView(_ webView: WKWebView, decidePolicyFor navigationAction: WKNavigationAction,
                 decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        if #available(macOS 11.3, *) {
            if navigationAction.shouldPerformDownload {
                decisionHandler(.cancel)
                return
            }
        }
        guard let url = navigationAction.request.url else {
            decisionHandler(.cancel)
            return
        }
        if url.absoluteString == "about:blank" && navigationAction.navigationType == .other {
            decisionHandler(.allow)
            return
        }
        switch IsolatedBrowserPolicy.evaluate(url: url, darkmatterPort: darkmatterPortProvider()) {
        case .allowEmbedded:
            decisionHandler(.allow)
        case .openExternal:
            if navigationAction.navigationType == .linkActivated {
                NSWorkspace.shared.open(url)
            }
            decisionHandler(.cancel)
        case .deny:
            decisionHandler(.cancel)
        }
    }

    func webView(_ webView: WKWebView, decidePolicyFor navigationResponse: WKNavigationResponse,
                 decisionHandler: @escaping (WKNavigationResponsePolicy) -> Void) {
        guard let url = navigationResponse.response.url else {
            decisionHandler(.cancel)
            return
        }
        let httpResp = navigationResponse.response as? HTTPURLResponse
        let disp = httpResp?.value(forHTTPHeaderField: "Content-Disposition")
        switch IsolatedBrowserPolicy.evaluateResponse(
            url: url,
            canShowMIMEType: navigationResponse.canShowMIMEType,
            contentDisposition: disp,
            darkmatterPort: darkmatterPortProvider()
        ) {
        case .allowEmbedded:
            decisionHandler(.allow)
        case .openExternal, .deny:
            decisionHandler(.cancel)
        }
    }

    func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration,
                 for navigationAction: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let url = navigationAction.request.url {
            let userInitiated = navigationAction.navigationType == .linkActivated
            if case .openExternal = IsolatedBrowserPolicy.evaluatePopup(
                url: url,
                userInitiated: userInitiated,
                darkmatterPort: darkmatterPortProvider()
            ) {
                NSWorkspace.shared.open(url)
            }
        }
        return nil
    }
}

// AppKit normally uses bare Escape to leave full screen. Keep it inside
// the workspace, without taking keys from a sheet or an input method.
final class WorkspaceWindow: NSWindow {
    var onHostEscapeFocus: (() -> Void)?

    override func sendEvent(_ event: NSEvent) {
        if event.type == .keyDown, event.keyCode == 53,
           event.modifierFlags.contains([.control, .shift]), !event.isARepeat {
            onHostEscapeFocus?()
            return
        }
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

    func applicationDidHide(_ notification: Notification) {
        // Suspend isolated browser view rendering while app is hidden without killing
        // the shared local server or any active user terminal sessions (#124).
        isolatedBrowser?.setHostSuspended(true)
    }

    func applicationWillUnhide(_ notification: Notification) {
        isolatedBrowser?.setHostSuspended(false)
    }

    private var window: WorkspaceWindow!
    private var webView: WKWebView!
    private var isolatedBrowser: IsolatedBrowserManager?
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
        isolatedBrowser?.clearAll()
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
        case "restartDarkmatter":
            guard let version = updateVersion, !installing, window.attachedSheet == nil,
                  message.body as? String == version else { return }
            // Web content can request this sheet, never approve installation.
            let alert = NSAlert()
            alert.messageText = "Restart with Darkmatter \(version)?"
            alert.informativeText = "Finish any unsaved drafts first. A new workspace session will open."
            alert.addButton(withTitle: "Restart")
            alert.addButton(withTitle: "Cancel")
            alert.beginSheetModal(for: window) { [weak self] response in
                guard response == .alertFirstButtonReturn, self?.updateVersion == version else { return }
                self?.reloadWebView()
            }
        case "openDarkmatterAccount":
            // Never accept a destination, account or workspace from the page.
            if let destination = URL(string: "https://decapodlabs.ai/darkmatter/") {
                NSWorkspace.shared.open(destination)
            }
        case "isolatedBrowser":
            if let payload = message.body as? [String: Any] {
                isolatedBrowser?.handleCommand(payload)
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
        UserDefaults.standard.register(defaults: [automaticKey: true])
        if updater != nil {
            appMenu.addItem(withTitle: "Check for Updates…", action: #selector(manualCheck), keyEquivalent: "").target = self
            let automatic = appMenu.addItem(withTitle: "Fetch Updates Automatically", action: #selector(toggleAutomaticUpdates(_:)), keyEquivalent: "")
            automatic.target = self
            automatic.state = UserDefaults.standard.bool(forKey: automaticKey) ? .on : .off
            appMenu.addItem(.separator())
        }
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
        updateMenu = viewMenu.addItem(withTitle: "Reload", action: #selector(reloadWebView), keyEquivalent: "r")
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
        cfg.userContentController.add(self, name: "isolatedBrowser")
        if updater != nil { cfg.userContentController.add(self, name: "restartDarkmatter") }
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
        isolatedBrowser = IsolatedBrowserManager(window: window) { [weak self] in
            self?.loopbackOriginURL?.port
        }
        window.onHostEscapeFocus = { [weak self] in
            guard let self else { return }
            self.window.makeFirstResponder(self.webView)
            self.webView.evaluateJavaScript("""
                window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }));
                """, completionHandler: nil)
        }
        window.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    private let updater = HomebrewUpdate()
    private var updateVersion: String?
    private var updateSummary = ""

    private func notifyGuide() {
        guard let version = updateVersion, let url = webView.url, isSameExactOrigin(url) else { return }
        webView.callAsyncJavaScript("""
            window.darkmatterRelease = { version, summary };
            window.dispatchEvent(new Event('darkmatter:release'));
            """, arguments: ["version": version, "summary": updateSummary], in: nil, in: .page, completionHandler: nil)
    }

    private var checking = false
    private var installing = false
    private var pendingReload = false
    private var checkTimer: Timer?
    private var updateButton: NSButton?
    private var updateMenu: NSMenuItem?
    private var replacement: Process?
    private var sentReady = false
    private let automaticKey = "CheckForDarkmatterUpdates"

    private func showUpdate(_ title: String) {
        guard let content = window.contentView else { return }
        let button = updateButton ?? NSButton(title: "", target: self, action: #selector(reloadWebView))
        if updateButton == nil {
            button.bezelStyle = .rounded
            button.translatesAutoresizingMaskIntoConstraints = false
            content.addSubview(button)
            NSLayoutConstraint.activate([
                button.centerXAnchor.constraint(equalTo: content.centerXAnchor),
                button.topAnchor.constraint(equalTo: content.topAnchor, constant: 52),
                button.widthAnchor.constraint(lessThanOrEqualTo: content.widthAnchor, constant: -20)
            ])
            updateButton = button
        }
        button.title = title
        button.isEnabled = false
        button.isHidden = false
    }

    @objc private func toggleAutomaticUpdates(_ sender: NSMenuItem) {
        sender.state = sender.state == .on ? .off : .on
        UserDefaults.standard.set(sender.state == .on, forKey: automaticKey)
        scheduleUpdates()
    }

    private func scheduleUpdates() {
        checkTimer?.invalidate()
        guard updater != nil, UserDefaults.standard.bool(forKey: automaticKey) else { return }
        checkForUpdate()
        checkTimer = Timer.scheduledTimer(withTimeInterval: 3600, repeats: true) { [weak self] _ in
            self?.checkForUpdate()
        }
    }

    @objc private func manualCheck() { checkForUpdate(manual: true) }

    private func checkForUpdate(manual: Bool = false) {
        guard let updater, !checking, !installing else { return }
        checking = true
        if manual { showUpdate("Checking for updates…") }
        DispatchQueue.global(qos: .utility).async {
            let result = Result { try updater.fetch() }
            let summary = (try? result.get()).map { updater.summary(for: $0) }
            DispatchQueue.main.async {
                self.checking = false
                if let summary { self.updateSummary = summary }
                if self.pendingReload {
                    self.pendingReload = false
                    if case .success(let version?) = result { self.updateVersion = version }
                    self.updateButton?.isHidden = true
                    self.reloadWebView()
                    return
                }
                if case .success(let version?) = result { self.updateVersion = version }
                if self.updateVersion != nil {
                    self.updateMenu?.title = "Update and Restart…"
                    self.updateButton?.isHidden = true
                    self.notifyGuide()
                } else if manual {
                    switch result {
                    case .failure: self.showUpdate("Update check unavailable")
                    case .success: self.showUpdate("Darkmatter is up to date")
                    }
                    DispatchQueue.main.asyncAfter(deadline: .now() + 4) {
                        if self.updateVersion == nil && !self.checking { self.updateButton?.isHidden = true }
                    }
                }
            }
        }
    }

    @objc private func reloadWebView() {
        guard !installing, window.attachedSheet == nil else { return }
        if checking {
            pendingReload = true
            showUpdate("Finishing the update check…")
            return
        }
        guard let updater, let version = updater.installed() ?? updateVersion else {
            webView.reload()
            return
        }
        installing = true
        updateVersion = version
        showUpdate("Preparing Darkmatter \(version)…")
        DispatchQueue.global(qos: .userInitiated).async {
            let executable = try? updater.install(version)
            DispatchQueue.main.async {
                guard let executable else { self.updateFailed(); return }
                self.launchReplacement(executable, flags: updater.arguments, version: version)
            }
        }
    }

    private func updateFailed() {
        installing = false
        replacement = nil
        updateButton?.isHidden = true
        updateSummary = "Restart failed. Your current window is still open. Try again."
        notifyGuide()
    }

    private func launchReplacement(_ executable: URL, flags: [String], version: String) {
        let child = Process()
        child.executableURL = executable
        child.arguments = flags
        child.standardInput = FileHandle.nullDevice
        child.standardError = FileHandle.nullDevice
        let ready = Pipe()
        child.standardOutput = ready
        var environment = ProcessInfo.processInfo.environment
        environment["DARKMATTER_RESTART_VERSION"] = version
        child.environment = environment
        replacement = child
        ready.fileHandleForReading.readabilityHandler = { [weak self] handle in
            let data = handle.availableData
            handle.readabilityHandler = nil
            DispatchQueue.main.async {
                guard let self, self.replacement === child else { return }
                if child.isRunning && data == Data("ready \(version)\n".utf8) {
                    self.replacement = nil
                    NSApp.terminate(nil)
                } else {
                    if child.isRunning { child.terminate() }
                    self.updateFailed()
                }
            }
        }
        do { try child.run() } catch {
            ready.fileHandleForReading.readabilityHandler = nil
            updateFailed()
            return
        }
        DispatchQueue.main.asyncAfter(deadline: .now() + 45) {
            guard self.replacement === child else { return }
            ready.fileHandleForReading.readabilityHandler = nil
            if child.isRunning { child.terminate() }
            self.updateFailed()
        }
    }

    func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) {
        guard let url = webView.url, isSameExactOrigin(url) else { return }
        if sentReady { notifyGuide(); return }
        sentReady = true
        if let expected = ProcessInfo.processInfo.environment["DARKMATTER_RESTART_VERSION"],
           expected == Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String {
            webView.callAsyncJavaScript("""
                const response = await fetch('/api/v1/health', {cache:'no-store', redirect:'error'});
                const health = await response.json();
                return response.ok && health.status === 'ok' && health.version === expected;
                """, arguments: ["expected": expected], in: nil, in: .defaultClient) { result in
                if (try? result.get() as? Bool) == true {
                    FileHandle.standardOutput.write(Data("ready \(expected)\n".utf8))
                }
            }
        }
        scheduleUpdates()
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
        var environment = ProcessInfo.processInfo.environment
        environment.removeValue(forKey: "DARKMATTER_RESTART_VERSION")
        proc.environment = environment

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
            if case .deny = IsolatedBrowserPolicy.evaluate(url: url, darkmatterPort: loopbackOriginURL?.port) {
                decisionHandler(.cancel)
                return
            }
            if navigationAction.navigationType == .linkActivated {
                NSWorkspace.shared.open(url)
            }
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
        if let url = navigationAction.request.url {
            let userInitiated = navigationAction.navigationType == .linkActivated
            if case .openExternal = IsolatedBrowserPolicy.evaluatePopup(
                url: url,
                userInitiated: userInitiated,
                darkmatterPort: loopbackOriginURL?.port
            ) {
                NSWorkspace.shared.open(url)
            }
        }
        return nil
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.regular)
let delegate = DarkmatterAppDelegate()
app.delegate = delegate
app.run()
