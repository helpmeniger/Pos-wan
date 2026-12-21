import SwiftUI

struct LoginView: View {
    @EnvironmentObject var session: Session
    @State private var email = ""
    @State private var password = ""
    @State private var showForm = false
    @AppStorage("first_launch_done") private var firstLaunchDone = false
    @AppStorage("support_form_seen") private var formSeen = false

    var body: some View {
        ScrollView {
            VStack(spacing: 18) {
                ZStack {
                    Circle().fill(Color(hex: "#C8102E")).frame(width: 96, height: 96)
                    Text("HELP\nME").font(.system(size: 22, weight: .bold)).foregroundColor(.white).multilineTextAlignment(.center)
                }
                .padding(.top, 40)
                Text("HELP-ME").font(.largeTitle.bold()).foregroundColor(Theme.text)
                Text("Apprendre l’informatique de bureau").foregroundColor(Theme.muted)
                Text("Bienvenue ! Identifiez-vous pour retrouver vos cours.")
                    .font(.subheadline).foregroundColor(Theme.text).multilineTextAlignment(.center).padding(.top, 6)

                VStack(spacing: 12) {
                    TextField("Adresse e-mail", text: $email)
                        .textContentType(.username).keyboardType(.emailAddress)
                        .textInputAutocapitalization(.never).autocorrectionDisabled()
                        .field()
                    SecureField("Mot de passe", text: $password).textContentType(.password).field()
                    Button {
                        Task { await session.signIn(email: email, password: password) }
                    } label: {
                        HStack {
                            if session.busy { ProgressView().tint(.white) }
                            Text(session.busy ? "Vérification de votre accès…" : "Valider mon accès").bold()
                        }
                        .frame(maxWidth: .infinity).padding(.vertical, 15)
                        .background(Theme.brand).foregroundColor(.white)
                        .clipShape(RoundedRectangle(cornerRadius: 26, style: .continuous))
                    }
                    .disabled(session.busy)
                    if let m = session.message {
                        Text(m).font(.subheadline).foregroundColor(Theme.danger).multilineTextAlignment(.center)
                    }
                }
                .card()

                Button("Pas encore de compte ou de manuel ? Remplir le formulaire HELP-ME") { showForm = true }
                    .font(.subheadline.bold()).multilineTextAlignment(.center)
                Button {
                    showForm = true
                } label: {
                    Text("Assistance WhatsApp : +227 92 08 12 82 (toucher pour écrire)\nbureau@helpme.ne")
                        .font(.footnote).foregroundColor(Theme.muted).multilineTextAlignment(.center)
                }
                .padding(.bottom, 24)
            }
            .padding(.horizontal, 22)
        }
        .background(Theme.bg.ignoresSafeArea())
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
}

/// Premier démarrage : conditions d'utilisation (à accepter) puis présentation de HELP-ME,
/// comme l'écran ApproActivity de l'application Android (mêmes pages HTML).
struct WelcomeView: View {
    var done: () -> Void
    @State private var step = 0

    var body: some View {
        VStack(spacing: 0) {
            HtmlPage(file: step == 0 ? "privacy" : "about_help_me")
                .id(step)
            Button {
                if step == 0 { step = 1 } else { done() }
            } label: {
                Text(step == 0 ? "J’accepte les conditions" : "Continuer").bold()
                    .frame(maxWidth: .infinity).padding(.vertical, 15)
                    .background(Theme.brand).foregroundColor(.white)
                    .clipShape(RoundedRectangle(cornerRadius: 26, style: .continuous))
            }
            .padding(16)
            .background(Color.white)
        }
        .background(Theme.bg.ignoresSafeArea())
    }
}

extension View {
    /// Champ de saisie arrondi.
    func field() -> some View {
        self.padding(.horizontal, 14).padding(.vertical, 13)
            .background(Color.white)
            .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).stroke(Theme.border, lineWidth: 1))
    }
}
