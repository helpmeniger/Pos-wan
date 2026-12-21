import SwiftUI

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
