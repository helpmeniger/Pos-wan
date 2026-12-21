import SwiftUI
import AVFoundation
import FirebaseCore

/// Application iOS HELP-ME : mêmes cours, vidéos, simulateur et comptes que l'application Android.
@main
struct HelpMeApp: App {
    @StateObject private var session: Session
    @StateObject private var course = CourseStore()
    @StateObject private var progress = ProgressStore()

    init() {
        FirebaseBoot.configure()
        // le son des vidéos se fait entendre même quand le bouton silencieux est activé
        try? AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)
        _session = StateObject(wrappedValue: Session())
    }

    var body: some Scene {
        WindowGroup {
            RootView()
                .environmentObject(session)
                .environmentObject(course)
                .environmentObject(progress)
                .tint(Theme.brand)
        }
    }
}

/// Firebase n'est démarré que si GoogleService-Info.plist est présent dans l'application.
enum FirebaseBoot {
    private(set) static var ready = false

    static func configure() {
        guard Bundle.main.path(forResource: "GoogleService-Info", ofType: "plist") != nil else { return }
        FirebaseApp.configure()
        ready = true
    }
}

struct RootView: View {
    @EnvironmentObject var session: Session
    /// l'écran d'accueil (bouton Commencer) s'affiche à chaque ouverture, comme sur Android
    @State private var started = false

    var body: some View {
        Group {
            if let preview = UserDefaults.standard.string(forKey: "hmPreview") {
                // captures d'écran automatiques (lancement avec « -hmPreview opening|login|start »)
                switch preview {
                case "opening": OpeningView()
                case "login": LoginView()
                default: StartView {}
                }
            } else {
                screen
            }
        }
        .onChange(of: session.state) { s in if s != .signedIn { started = false } }
    }

    @ViewBuilder private var screen: some View {
        switch session.state {
        case .loading:
            OpeningView()
        case .noConfig:
            ConfigMissingView()
        case .signedOut:
            LoginView()
        case .signedIn:
            if started {
                HomeView().transition(.opacity)
            } else {
                StartView { withAnimation(.easeInOut(duration: 0.3)) { started = true } }
            }
        }
    }
}

struct ConfigMissingView: View {
    var body: some View {
        VStack(spacing: 16) {
            Image(systemName: "exclamationmark.triangle").font(.system(size: 44)).foregroundColor(Theme.warn)
            Text("Configuration Firebase absente").font(.title3.bold())
            Text("Ajoutez le fichier GoogleService-Info.plist de votre projet Firebase dans le dossier app_ios/HelpMe, puis recompilez (voir LISEZMOI).")
                .multilineTextAlignment(.center).foregroundColor(Theme.muted)
        }
        .padding(30)
    }
}
