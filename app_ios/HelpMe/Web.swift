import SwiftUI
import WebKit
import AVFoundation

/// Page web locale (vidéos animées, simulateur, pages HTML) : les mêmes fichiers que sur Android.
/// Le pont « HM_ANDROID » attendu par les pages (voix, fermeture) est recréé pour iOS.
struct WebPage: UIViewRepresentable {
    /// Dossier de l'application (« anim », « sim ») ou nil pour un fichier à la racine.
    let folder: String?
    let file: String
    var query: String? = nil
    var onClose: () -> Void = {}
    var controller: WebController? = nil

    func makeCoordinator() -> Coordinator { Coordinator(onClose: onClose) }

    func makeUIView(context: Context) -> WKWebView {
        let cfg = WKWebViewConfiguration()
        cfg.allowsInlineMediaPlayback = true
        cfg.mediaTypesRequiringUserActionForPlayback = []
        let ucc = WKUserContentController()
        ucc.add(context.coordinator, name: "hm")
        let shim = """
        window.HM_ANDROID = {
          speak: function (t) { window.webkit.messageHandlers.hm.postMessage({ a: 'speak', t: String(t) }); },
          stop: function () { window.webkit.messageHandlers.hm.postMessage({ a: 'stop' }); },
          close: function () { window.webkit.messageHandlers.hm.postMessage({ a: 'close' }); }
        };
        """
        ucc.addUserScript(WKUserScript(source: shim, injectionTime: .atDocumentStart, forMainFrameOnly: true))
        cfg.userContentController = ucc
        let web = WKWebView(frame: .zero, configuration: cfg)
        web.navigationDelegate = context.coordinator
        web.scrollView.contentInsetAdjustmentBehavior = .never
        web.isOpaque = false
        web.backgroundColor = .clear
        controller?.web = web

        let base: URL? = folder.map { Bundle.main.url(forResource: $0, withExtension: nil) } ?? Bundle.main.resourceURL
        if let dir = base {
            let page = dir.appendingPathComponent(file)
            var comps = URLComponents(url: page, resolvingAgainstBaseURL: false)
            comps?.query = query
            web.loadFileURL(comps?.url ?? page, allowingReadAccessTo: dir)
        }
        return web
    }

    func updateUIView(_ uiView: WKWebView, context: Context) {}

    static func dismantleUIView(_ uiView: WKWebView, coordinator: Coordinator) {
        uiView.evaluateJavaScript("window.HM && HM.pause && HM.pause()", completionHandler: nil)
        uiView.configuration.userContentController.removeScriptMessageHandler(forName: "hm")
        coordinator.speech.stopSpeaking(at: .immediate)
    }

    final class Coordinator: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
        let onClose: () -> Void
        let speech = AVSpeechSynthesizer()

        init(onClose: @escaping () -> Void) { self.onClose = onClose }

        func userContentController(_ ucc: WKUserContentController, didReceive message: WKScriptMessage) {
            guard let body = message.body as? [String: Any], let a = body["a"] as? String else { return }
            switch a {
            case "speak":
                let u = AVSpeechUtterance(string: body["t"] as? String ?? "")
                u.voice = AVSpeechSynthesisVoice(language: "fr-FR")
                speech.speak(u)
            case "stop":
                speech.stopSpeaking(at: .immediate)
            case "close":
                speech.stopSpeaking(at: .immediate)
                DispatchQueue.main.async { self.onClose() }
            default:
                break
            }
        }

        // les liens externes (WhatsApp, e-mail, sites) s'ouvrent hors de l'application
        func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                     decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
            if let url = action.request.url, let scheme = url.scheme?.lowercased(), scheme != "file", scheme != "about" {
                UIApplication.shared.open(url)
                decisionHandler(.cancel)
                return
            }
            decisionHandler(.allow)
        }
    }
}

/// Permet d'appeler du JavaScript dans une page affichée (bouton retour du simulateur).
final class WebController: ObservableObject {
    weak var web: WKWebView?
    func run(_ js: String, _ done: @escaping (Any?) -> Void = { _ in }) {
        web?.evaluateJavaScript(js) { v, _ in done(v) }
    }
}

/// Page HTML de l'application (À propos, conditions d'utilisation).
struct HtmlPage: View {
    let file: String
    var body: some View {
        WebPage(folder: nil, file: file + ".html").background(Theme.bg)
    }
}

/// Vidéo animée d'un code-barres du manuel (anim/player.html?l=<code>).
struct VideoScreen: View {
    let code: String
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        ZStack(alignment: .topLeading) {
            Color.black.ignoresSafeArea()
            WebPage(folder: "anim", file: "player.html", query: "l=\(code)&autoplay=1", onClose: { dismiss() })
                .ignoresSafeArea()
            Button { dismiss() } label: {
                Image(systemName: "xmark").font(.system(size: 16, weight: .bold)).foregroundColor(.white)
                    .frame(width: 40, height: 40).background(Color.black.opacity(0.45)).clipShape(Circle())
            }
            .padding(12)
            .accessibilityLabel("Fermer la vidéo")
        }
        .statusBarHidden()
    }
}

/// Simulateur Windows 11 hors ligne (sim/index.html).
struct SimulatorScreen: View {
    @Environment(\.dismiss) private var dismiss
    @StateObject private var ctl = WebController()

    var body: some View {
        ZStack(alignment: .topLeading) {
            Color.black.ignoresSafeArea()
            WebPage(folder: "sim", file: "index.html", onClose: { dismiss() }, controller: ctl).ignoresSafeArea()
            HStack(spacing: 10) {
                round("chevron.left", "Retour") {
                    ctl.run("window.SIM ? SIM.back() : false") { v in if (v as? Bool) != true { dismiss() } }
                }
                round("xmark", "Fermer le simulateur") { dismiss() }
            }
            .padding(12)
        }
        .statusBarHidden()
    }

    private func round(_ icon: String, _ label: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Image(systemName: icon).font(.system(size: 15, weight: .bold)).foregroundColor(.white)
                .frame(width: 38, height: 38).background(Color.black.opacity(0.45)).clipShape(Circle())
        }
        .accessibilityLabel(label)
    }
}
