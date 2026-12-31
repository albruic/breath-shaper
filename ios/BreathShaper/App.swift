import UIKit
import WebKit

@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
    func application(_ app: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        Hub.shared.autoStart()
        return true
    }
}

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        window = UIWindow(windowScene: scene)
        window?.rootViewController = PageController()
        window?.makeKeyAndVisible()
    }

    func sceneDidBecomeActive(_ scene: UIScene) {
        Hub.shared.onChange?() // the page may have missed something
    }
}

/// Shows the same page as the other versions (app/ui/index.html). The page calls
/// webkit.messageHandlers.breathShaper instead of the local web server.
final class PageController: UIViewController, WKScriptMessageHandlerWithReply, WKNavigationDelegate {
    private var web: WKWebView!

    override var preferredStatusBarStyle: UIStatusBarStyle { .lightContent }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = UIColor(red: 0x24 / 255, green: 0x27 / 255, blue: 0x2C / 255, alpha: 1)
        let config = WKWebViewConfiguration()
        config.userContentController.addScriptMessageHandler(self, contentWorld: .page, name: "breathShaper")
        web = WKWebView(frame: .zero, configuration: config)
        web.navigationDelegate = self
        web.allowsLinkPreview = false
        web.scrollView.contentInsetAdjustmentBehavior = .never
        web.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(web)
        let safe = view.safeAreaLayoutGuide
        NSLayoutConstraint.activate([
            web.topAnchor.constraint(equalTo: safe.topAnchor), web.bottomAnchor.constraint(equalTo: view.bottomAnchor),
            web.leadingAnchor.constraint(equalTo: safe.leadingAnchor), web.trailingAnchor.constraint(equalTo: safe.trailingAnchor)
        ])
        load()
        Hub.shared.onChange = { [weak self] in
            self?.web.evaluateJavaScript("window.nativeStateChanged && nativeStateChanged(); 0")
        }
    }

    private func load() {
        guard let page = Bundle.main.url(forResource: "index", withExtension: "html") else { return }
        web.loadFileURL(page, allowingReadAccessTo: page)
    }

    /// iOS may end the page's process to free memory while the app plays in the background.
    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { load() }

    /// This window shows our own page only.
    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction) async -> WKNavigationActionPolicy {
        action.request.url?.isFileURL == true ? .allow : .cancel
    }

    /// The page sends [path, JSON] and receives JSON.
    func userContentController(_ controller: WKUserContentController, didReceive message: WKScriptMessage) async -> (Any?, String?) {
        guard let call = message.body as? [String], call.count == 2 else { return (nil, "bad call") }
        let json = (try? JSONSerialization.jsonObject(with: Data(call[1].utf8))) as? [String: Any] ?? [:]
        guard let data = try? JSONSerialization.data(withJSONObject: answer(call[0], json)) else { return (nil, "bad answer") }
        return (String(decoding: data, as: UTF8.self), nil)
    }

    private func answer(_ path: String, _ json: [String: Any]) -> [String: Any] {
        let hub = Hub.shared
        switch path {
        case "/api/monitor": return hub.monitor()
        case "/api/settings": return hub.change(json)
        case "/api/start": hub.start(json["in"] as? String ?? "", json["out"] as? String ?? "")
        case "/api/stop": hub.stop()
        case "/api/bluetooth": hub.searchBluetooth()
        default: break
        }
        return hub.state()
    }
}
