import SwiftUI

enum Route: Hashable {
    case module(String)
    case lesson(String)
    case quiz
    case tips
    case about
}

struct VideoCode: Identifiable { let id: String }

/// Navigation partagée (le scanner ouvre une leçon puis sa vidéo).
final class Router: ObservableObject {
    @Published var path: [Route] = []
    @Published var video: VideoCode?
    @Published var simulator = false

    func openScanned(_ raw: String, course: CourseStore) -> Bool {
        let code = raw.replacingOccurrences(of: "*", with: "").trimmingCharacters(in: .whitespacesAndNewlines)
        let lesson = course.lesson(byCode: code)
        if let l = lesson { path.append(.lesson(l.id)) }
        if CourseStore.hasVideo(code) {
            // la vidéo démarre tout de suite ; en la fermant on retrouve le texte de la leçon
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.35) { self.video = VideoCode(id: code) }
            return true
        }
        return lesson != nil
    }
}

struct HomeView: View {
    @EnvironmentObject var session: Session
    @EnvironmentObject var course: CourseStore
    @EnvironmentObject var progress: ProgressStore
    @StateObject private var router = Router()
    @State private var scanning = false
    @State private var showForm = false
    @State private var unknownCode: String?
    @State private var confirmLogout = false

    private let columns = [GridItem(.flexible(), spacing: 12), GridItem(.flexible(), spacing: 12)]

    var body: some View {
        NavigationStack(path: $router.path) {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    header
                    Button { scanning = true } label: {
                        HStack(spacing: 14) {
                            Image(systemName: "barcode.viewfinder").font(.system(size: 30))
                            VStack(alignment: .leading, spacing: 2) {
                                Text("Scanner un code du manuel").font(.headline)
                                Text("La vidéo de la leçon démarre aussitôt").font(.subheadline).opacity(0.85)
                            }
                            Spacer()
                            Image(systemName: "chevron.right")
                        }
                        .foregroundColor(.white).padding(18)
                        .background(LinearGradient(colors: [Theme.brandDark, Theme.brand], startPoint: .leading, endPoint: .trailing))
                        .clipShape(RoundedRectangle(cornerRadius: 20, style: .continuous))
                    }

                    Text("Modules").font(.title3.bold()).foregroundColor(Theme.text)
                    LazyVGrid(columns: columns, spacing: 12) {
                        ForEach(course.modules) { m in
                            NavigationLink(value: Route.module(m.id)) { ModuleTile(module: m) }.buttonStyle(.plain)
                        }
                    }

                    Text("Pratiquer").font(.title3.bold()).foregroundColor(Theme.text)
                    VStack(spacing: 10) {
                        QuickRow(icon: "squareshape.split.2x2", color: Color(hex: "#0067C0"), title: "Simulateur Windows", sub: "S’entraîner aux gestes de Windows 11") { router.simulator = true }
                        QuickRow(icon: "checklist", color: Color(hex: "#7A5CD6"), title: "Quiz", sub: "Tester ses connaissances, hors ligne") { router.path.append(.quiz) }
                        QuickRow(icon: "keyboard", color: Color(hex: "#D9822B"), title: "Astuces et raccourcis", sub: "Gagner du temps au clavier") { router.path.append(.tips) }
                        QuickRow(icon: "message", color: Theme.whatsapp, title: "Assistance HELP-ME", sub: "Formulaire WhatsApp, commande du manuel") { showForm = true }
                    }

                    if let tip = course.tipOfTheDay {
                        VStack(alignment: .leading, spacing: 6) {
                            Label("Le saviez-vous ?", systemImage: "lightbulb").font(.subheadline.bold()).foregroundColor(Theme.warn)
                            Text(RichText.make(tip.title)).font(.headline)
                            Text(RichText.make(tip.x)).foregroundColor(Theme.text)
                            if let id = tip.lesson {
                                Button("Lire la leçon") { router.path.append(.lesson(id)) }.font(.subheadline.bold())
                            }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading).card()
                    }
                }
                .padding(16)
            }
            .background(Theme.bg.ignoresSafeArea())
            .navigationTitle("HELP-ME")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Menu {
                        Button { scanning = true } label: { Label("Scanner un code", systemImage: "barcode.viewfinder") }
                        Button { showForm = true } label: { Label("Formulaire HELP-ME / manuel", systemImage: "message") }
                        Button { if let u = URL(string: "tel://+22792081282") { UIApplication.shared.open(u) } } label: { Label("Appeler l’assistance", systemImage: "phone") }
                        Button { router.path.append(.about) } label: { Label("À propos", systemImage: "info.circle") }
                        Divider()
                        Button(role: .destructive) { confirmLogout = true } label: { Label("Se déconnecter", systemImage: "rectangle.portrait.and.arrow.right") }
                    } label: { Image(systemName: "line.3.horizontal") }
                    .accessibilityLabel("Menu")
                }
            }
            .navigationDestination(for: Route.self) { r in
                switch r {
                case .module(let id): if let m = course.module(id) { ModuleView(module: m) }
                case .lesson(let id): if let l = course.lesson(id) { LessonView(lesson: l) }
                case .quiz: QuizView()
                case .tips: TipsView()
                case .about: HtmlPage(file: "about_help_me").navigationTitle("À propos").navigationBarTitleDisplayMode(.inline)
                }
            }
        }
        .environmentObject(router)
        .fullScreenCover(isPresented: $scanning) {
            ScannerView { code in
                scanning = false
                DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) {
                    if !router.openScanned(code, course: course) { unknownCode = code }
                }
            }
        }
        .fullScreenCover(item: $router.video) { v in VideoScreen(code: v.id) }
        .fullScreenCover(isPresented: $router.simulator) { SimulatorScreen() }
        .sheet(isPresented: $showForm) { NavigationStack { SupportFormView() } }
        .alert("Code inconnu", isPresented: Binding(get: { unknownCode != nil }, set: { if !$0 { unknownCode = nil } })) {
            Button("OK", role: .cancel) {}
        } message: {
            Text("Le code \(unknownCode ?? "") ne correspond à aucune leçon du manuel HELP-ME.")
        }
        .confirmationDialog("Se déconnecter ?", isPresented: $confirmLogout, titleVisibility: .visible) {
            Button("Se déconnecter", role: .destructive) { Task { await session.logout() } }
        } message: {
            Text("Pour vous reconnecter, l’assistance HELP-ME devra réactiver votre compte.")
        }
    }

    private var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("Bonjour !").font(.largeTitle.bold()).foregroundColor(Theme.text)
            let total = course.modules.reduce(0) { $0 + $1.lessons.count }
            Text("\(progress.learned.count) leçon\(progress.learned.count > 1 ? "s" : "") comprise\(progress.learned.count > 1 ? "s" : "") sur \(total)")
                .foregroundColor(Theme.muted)
            if !session.email.isEmpty { Text(session.email).font(.footnote).foregroundColor(Theme.muted) }
        }
    }
}

struct ModuleTile: View {
    @EnvironmentObject var progress: ProgressStore
    let module: Module

    var body: some View {
        let color = Color(hex: module.color)
        let done = progress.count(in: module), total = module.lessons.count
        VStack(alignment: .leading, spacing: 10) {
            Image(systemName: module.symbol).font(.system(size: 22, weight: .semibold)).foregroundColor(.white)
                .frame(width: 46, height: 46).background(color).clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
            Text(module.title).font(.headline).foregroundColor(Theme.text).lineLimit(2).multilineTextAlignment(.leading)
            ProgressView(value: Double(done), total: Double(max(total, 1))).tint(color)
            Text("\(done)/\(total) leçons").font(.caption).foregroundColor(Theme.muted)
        }
        .frame(maxWidth: .infinity, minHeight: 150, alignment: .topLeading)
        .card()
    }
}

struct QuickRow: View {
    let icon: String, color: Color, title: String, sub: String
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 14) {
                Image(systemName: icon).font(.system(size: 19, weight: .semibold)).foregroundColor(.white)
                    .frame(width: 42, height: 42).background(color).clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
                VStack(alignment: .leading, spacing: 2) {
                    Text(title).font(.headline).foregroundColor(Theme.text)
                    Text(sub).font(.subheadline).foregroundColor(Theme.muted)
                }
                Spacer()
                Image(systemName: "chevron.right").foregroundColor(Theme.muted)
            }
            .card()
        }
        .buttonStyle(.plain)
    }
}

struct ModuleView: View {
    @EnvironmentObject var course: CourseStore
    @EnvironmentObject var progress: ProgressStore
    let module: Module

    var body: some View {
        let color = Color(hex: module.color)
        List {
            if let s = module.subtitle {
                Text(s).foregroundColor(Theme.muted).listRowBackground(Color.clear)
            }
            ForEach(module.sections, id: \.title) { sec in
                Section(sec.title) {
                    ForEach(sec.lessons) { l in
                        NavigationLink(value: Route.lesson(l.id)) {
                            HStack(spacing: 12) {
                                Image(systemName: progress.isLearned(l.id) ? "checkmark.circle.fill" : "circle")
                                    .foregroundColor(progress.isLearned(l.id) ? Theme.success : Theme.border)
                                VStack(alignment: .leading, spacing: 3) {
                                    Text(l.title).foregroundColor(Theme.text)
                                    HStack(spacing: 8) {
                                        if let m = l.minutes { Text("\(m) min").font(.caption).foregroundColor(Theme.muted) }
                                        if course.videoCode(for: l) != nil {
                                            Label("Vidéo", systemImage: "play.rectangle.fill").font(.caption.bold()).foregroundColor(color)
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
        .navigationTitle(module.title)
    }
}

/// Astuces et raccourcis clavier (course.json).
struct TipsView: View {
    @EnvironmentObject var course: CourseStore

    var body: some View {
        List {
            Section("Raccourcis clavier") {
                ForEach(course.shortcuts, id: \.self) { s in
                    HStack {
                        Text(s.keys).font(.system(.subheadline, design: .monospaced).bold())
                            .padding(.horizontal, 8).padding(.vertical, 4)
                            .background(Theme.bg).clipShape(RoundedRectangle(cornerRadius: 6))
                        Text(s.action)
                        Spacer()
                        if let c = s.ctx { Text(c).font(.caption).foregroundColor(Theme.muted) }
                    }
                }
            }
            Section("Astuces") {
                ForEach(course.tips, id: \.self) { t in
                    VStack(alignment: .leading, spacing: 4) {
                        Text(RichText.make(t.title)).font(.headline)
                        Text(RichText.make(t.x)).font(.subheadline)
                    }
                    .padding(.vertical, 4)
                }
            }
        }
        .navigationTitle("Astuces et raccourcis")
    }
}
