import Foundation
import FirebaseAuth
import FirebaseFirestore

/// Connexion de l'étudiant : mêmes règles que l'application Android (document Firestore users/{uid}).
/// - isActive == false : compte désactivé par HELP-ME, connexion refusée ;
/// - isOnline == true sur un autre appareil : connexion refusée (un seul appareil à la fois).
@MainActor
final class Session: ObservableObject {
    enum State { case loading, noConfig, signedOut, signedIn }

    @Published var state: State = .loading
    @Published var message: String?
    @Published var busy = false
    @Published var email = ""

    private var listener: ListenerRegistration?
    private let uidKey = "LOGGED_UID"

    init() {
        guard FirebaseBoot.ready else { state = .noConfig; return }
        if let u = Auth.auth().currentUser, UserDefaults.standard.string(forKey: uidKey) == u.uid {
            email = u.email ?? ""
            state = .signedIn
            Task { await check(uid: u.uid, silent: true) }
        } else {
            state = .signedOut
        }
    }

    private var users: CollectionReference { Firestore.firestore().collection("users") }

    func signIn(email: String, password: String) async {
        let e = email.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !e.isEmpty, !password.isEmpty else { message = "Veuillez remplir tous les champs"; return }
        busy = true
        message = nil
        defer { busy = false }
        do {
            let r = try await Auth.auth().signIn(withEmail: e, password: password)
            self.email = r.user.email ?? e
            await check(uid: r.user.uid, silent: false)
        } catch {
            message = "Erreur : " + error.localizedDescription
        }
    }

    /// Vérifie l'état du compte sur le serveur, comme Login.java.
    private func check(uid: String, silent: Bool) async {
        let saved = UserDefaults.standard.string(forKey: uidKey)
        do {
            let snap = try await users.document(uid).getDocument(source: .server)
            guard snap.exists, let d = snap.data() else { return refuse("Compte introuvable") }
            if (d["isActive"] as? Bool) == false { return refuse(silent ? "Ce compte est désactivé." : "Compte désactivé") }
            let online = d["isOnline"] as? Bool ?? false
            if online && saved != uid { return refuse("Ce compte est déjà utilisé sur un autre appareil") }
            if !online { try? await users.document(uid).updateData(["isOnline": true, "isActive": true]) }
            UserDefaults.standard.set(uid, forKey: uidKey)
            state = .signedIn
            listen(uid: uid)
        } catch {
            // pas d'internet : accès hors ligne seulement sur l'appareil déjà connu
            if saved == uid {
                state = .signedIn
                listen(uid: uid)
            } else {
                refuse("Connexion impossible : internet requis pour la première connexion.")
            }
        }
    }

    private func refuse(_ text: String) {
        try? Auth.auth().signOut()
        message = text
        state = .signedOut
    }

    /// Désactivation à distance (application HELP-ME Admin) : la session se ferme.
    private func listen(uid: String) {
        listener?.remove()
        listener = users.document(uid).addSnapshotListener { [weak self] snap, _ in
            guard let active = snap?.data()?["isActive"] as? Bool, active == false else { return }
            Task { @MainActor in
                self?.message = "Votre session a été fermée"
                await self?.logout()
            }
        }
    }

    func logout() async {
        listener?.remove()
        listener = nil
        if let u = Auth.auth().currentUser {
            try? await users.document(u.uid).updateData(["isOnline": false, "isActive": false])
        }
        try? Auth.auth().signOut()
        UserDefaults.standard.removeObject(forKey: uidKey)
        state = .signedOut
    }
}
