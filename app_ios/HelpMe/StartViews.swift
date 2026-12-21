import SwiftUI

/// Écrans de démarrage, même design que l'application Android :
/// ouverture (logo et onde animée), connexion épurée, accueil avec bouton Commencer.

private let ease = Animation.timingCurve(0.2, 0, 0, 1, duration: 0.55)

/// Apparition : la vue monte légèrement en devenant visible.
struct RiseIn: ViewModifier {
    let delay: Double
    @State private var shown = false
    func body(content: Content) -> some View {
        content
            .opacity(shown ? 1 : 0)
            .offset(y: shown ? 0 : 18)
            .onAppear { withAnimation(ease.delay(delay)) { shown = true } }
    }
}

extension View {
    func riseIn(_ delay: Double = 0) -> some View { modifier(RiseIn(delay: delay)) }
}

/// Logo HELP-ME, avec deux ondes qui s'élargissent pendant le chargement.
struct PulsingLogo: View {
    var pulsing: Bool
    var size: CGFloat = 104
    @State private var phase = false

    var body: some View {
        ZStack {
            if pulsing {
                ForEach(0..<2, id: \.self) { i in
                    Circle().stroke(Color(hex: "#7FA6DD"), lineWidth: 2)
                        .frame(width: size, height: size)
                        .scaleEffect(phase ? 1.45 : 1)
                        .opacity(phase ? 0 : 0.9)
                        .animation(.easeOut(duration: 1.8).repeatForever(autoreverses: false).delay(Double(i) * 0.9), value: phase)
                }
            }
            Image("Logo").resizable().scaledToFit().frame(width: size, height: size)
        }
        .frame(width: size * 1.45, height: size * 1.45)
        .onAppear { phase = true }
        .accessibilityLabel("Logo HELP-ME")
    }
}

struct BrandBlock: View {
    var pulsing: Bool
    var body: some View {
        VStack(spacing: 4) {
            PulsingLogo(pulsing: pulsing)
            Text("HELP-ME").font(.system(size: 26, weight: .bold)).kerning(1.4).foregroundColor(Theme.text).riseIn(0.09)
            Text("Apprendre l’informatique de bureau").font(.system(size: 15)).foregroundColor(Theme.muted).riseIn(0.18)
        }
    }
}

/// Ouverture de l'espace (session en cours de vérification).
struct OpeningView: View {
    var message = "Ouverture de votre espace…"
    var body: some View {
        VStack(spacing: 0) {
            Spacer()
            BrandBlock(pulsing: true)
            ProgressView().tint(Theme.brand).padding(.top, 32)
            Text(message).font(.subheadline).foregroundColor(Color(hex: "#8793A6")).padding(.top, 12)
            Spacer()
        }
        .frame(maxWidth: .infinity)
        .background(Color.white.ignoresSafeArea())
    }
}

/// Connexion : logo, deux champs, un bouton, et l'aide discrète en bas.
struct LoginView: View {
    @EnvironmentObject var session: Session
    @State private var email = ""
    @State private var password = ""
    @State private var showForm = false
    @AppStorage("first_launch_done") private var firstLaunchDone = false
    @AppStorage("support_form_seen") private var formSeen = false

    var body: some View {
        ScrollView {
            VStack(spacing: 0) {
                BrandBlock(pulsing: session.busy).padding(.top, 36)

                if session.busy {
                    ProgressView().tint(Theme.brand).padding(.top, 32)
                    Text("Vérification de votre accès…").font(.subheadline).foregroundColor(Color(hex: "#8793A6")).padding(.top, 12)
                } else {
                    VStack(alignment: .leading, spacing: 0) {
                        Text("Connexion").font(.system(size: 22, weight: .bold)).foregroundColor(Theme.text)
                        Text("Utilisez l’accès fourni avec votre manuel.").font(.system(size: 14.5)).foregroundColor(Theme.muted).padding(.top, 4)
                        VStack(spacing: 12) {
                            inputRow(icon: "person.fill") {
                                TextField("Nom et domaine", text: $email)
                                    .textContentType(.username).keyboardType(.emailAddress)
                                    .textInputAutocapitalization(.never).autocorrectionDisabled()
                            }
                            inputRow(icon: "phone.fill") {
                                SecureField("Numéro de téléphone", text: $password).textContentType(.password).keyboardType(.phonePad)
                            }
                        }
                        .padding(.top, 20)
                        if let m = session.message {
                            Text(m).font(.subheadline).foregroundColor(Theme.danger).padding(.top, 12)
                        }
                        Button {
                            Task { await session.signIn(email: email, password: password) }
                        } label: {
                            Text("Se connecter").font(.system(size: 16, weight: .semibold))
                                .frame(maxWidth: .infinity).frame(height: 54)
                                .background(Theme.brand).foregroundColor(.white).clipShape(Capsule())
                        }
                        .padding(.top, 20)
                        Button("Pas encore d’accès ? Demander un compte") { showForm = true }
                            .font(.system(size: 14.5, weight: .semibold)).frame(maxWidth: .infinity).padding(.top, 18)
                    }
                    .padding(.top, 36)
                    .riseIn(0.2)

                    Button { showForm = true } label: {
                        Text("Besoin d’aide ? WhatsApp +227 92 08 12 82").font(.footnote).foregroundColor(Color(hex: "#8793A6"))
                    }
                    .padding(.top, 30).riseIn(0.3)
                }
            }
            .padding(.horizontal, 28).padding(.bottom, 30)
        }
        .background(Color.white.ignoresSafeArea())
        .sheet(isPresented: $showForm) { NavigationStack { SupportFormView() } }
        .fullScreenCover(isPresented: Binding(get: { !firstLaunchDone }, set: { _ in })) {
            WelcomeView {
                firstLaunchDone = true
                // ensuite, une seule fois : le formulaire étudiant
                if !formSeen {
                    formSeen = true
                    DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) { showForm = true }
                }
            }
        }
    }

    private func inputRow<F: View>(icon: String, @ViewBuilder _ field: () -> F) -> some View {
        HStack(spacing: 12) {
            Image(systemName: icon).foregroundColor(Color(hex: "#8793A6")).frame(width: 20)
            field()
        }
        .padding(.horizontal, 16).frame(height: 56)
        .overlay(RoundedRectangle(cornerRadius: 14, style: .continuous).stroke(Color(hex: "#C9D2DE"), lineWidth: 1))
    }
}

/// Accueil après connexion : photo, titre court, trois atouts et bouton Commencer.
struct StartView: View {
    @EnvironmentObject var session: Session
    var start: () -> Void
    @State private var showAccount = false
    @State private var float = false
    @State private var blob = false

    var body: some View {
        GeometryReader { geo in
            ScrollView(showsIndicators: false) {
                content.frame(minHeight: geo.size.height)
            }
        }
        .background(Color.white.ignoresSafeArea())
        .onAppear {
            withAnimation(ease.delay(0.08)) { blob = true }
            withAnimation(.easeInOut(duration: 3.2).repeatForever(autoreverses: true).delay(0.9)) { float = true }
        }
    }

    private var content: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 8) {
                Image("Logo").resizable().scaledToFit().frame(width: 34, height: 34)
                Text("HELP-ME").font(.system(size: 18, weight: .bold)).kerning(0.7).foregroundColor(Theme.text)
                Spacer()
                Button { withAnimation(.easeInOut(duration: 0.2)) { showAccount.toggle() } } label: {
                    HStack(spacing: 2) {
                        Text(initial).font(.system(size: 14, weight: .bold)).foregroundColor(.white)
                            .frame(width: 30, height: 30).background(Theme.brand).clipShape(Circle())
                        Image(systemName: "chevron.down").font(.system(size: 11, weight: .bold)).foregroundColor(Theme.muted)
                            .rotationEffect(.degrees(showAccount ? 180 : 0)).frame(width: 22)
                    }
                    .padding(4).background(Color(hex: "#F1F4F9")).clipShape(Capsule())
                }
                .accessibilityLabel("Mon compte")
            }
            .riseIn(0)

            if showAccount {
                VStack(alignment: .leading, spacing: 4) {
                    Label(session.email.isEmpty ? "—" : session.email, systemImage: "person.fill")
                        .font(.subheadline).foregroundColor(Theme.text)
                    Button("Se déconnecter") { Task { await session.logout() } }
                        .font(.footnote.bold()).foregroundColor(Theme.danger).padding(.top, 2)
                }
                .frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 16).padding(.vertical, 12)
                .background(Color(hex: "#F6F8FB"))
                .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).stroke(Color(hex: "#E6EBF2")))
                .padding(.top, 12)
                .transition(.opacity.combined(with: .move(edge: .top)))
            }

            ZStack {
                Circle()
                    .fill(RadialGradient(colors: [Color(hex: "#E3EDFA"), Color(hex: "#F3F7FD")], center: .center, startRadius: 0, endRadius: 140))
                    .frame(width: 280, height: 280)
                    .scaleEffect(blob ? 1 : 0.92).opacity(blob ? 1 : 0)
                Image("HeroLearner").resizable().scaledToFit().frame(maxHeight: 290)
                    .offset(y: float ? -6 : 6)
                    .riseIn(0.16)
                    .accessibilityLabel("Une apprenante avec le manuel HELP-ME")
            }
            .frame(maxWidth: .infinity, minHeight: 260, maxHeight: .infinity)
            .padding(.top, 8)

            Text("MANUEL CONNECTÉ").font(.system(size: 12, weight: .bold)).kerning(1.4).foregroundColor(Theme.brand)
                .padding(.top, 12).riseIn(0.1)
            Text("Apprenez l’informatique de bureau, à votre rythme")
                .font(.system(size: 26, weight: .bold)).foregroundColor(Theme.text).padding(.top, 6)
                .fixedSize(horizontal: false, vertical: true).riseIn(0.19)
            Text("Lisez le manuel, scannez un code, regardez la leçon en vidéo.")
                .font(.system(size: 15.5)).foregroundColor(Theme.muted).padding(.top, 8)
                .fixedSize(horizontal: false, vertical: true).riseIn(0.28)

            HStack {
                feature("book.closed.fill", "Leçons")
                feature("qrcode.viewfinder", "Scan vidéo")
                feature("text.bubble.fill", "Assistant")
            }
            .padding(.top, 20).riseIn(0.37)

            Button(action: start) {
                HStack(spacing: 8) {
                    Text("Commencer").font(.system(size: 16, weight: .semibold))
                    Image(systemName: "arrow.right").font(.system(size: 15, weight: .bold))
                }
                .frame(maxWidth: .infinity).frame(height: 56)
                .background(Theme.brand).foregroundColor(.white).clipShape(Capsule())
            }
            .padding(.top, 24).riseIn(0.46)
        }
        .padding(.horizontal, 24).padding(.top, 12).padding(.bottom, 20)
    }

    private var initial: String {
        String(session.email.first.map { String($0) } ?? "H").uppercased()
    }

    private func feature(_ icon: String, _ title: String) -> some View {
        VStack(spacing: 8) {
            Image(systemName: icon).font(.system(size: 20)).foregroundColor(Theme.brand)
                .frame(width: 52, height: 52).background(Color(hex: "#EEF3FB")).clipShape(Circle())
            Text(title).font(.system(size: 13.5, weight: .medium)).foregroundColor(Theme.text)
        }
        .frame(maxWidth: .infinity)
    }
}
