import SwiftUI

/// Formulaire étudiant envoyé par WhatsApp au support HELP-ME (+227 92 08 12 82).
struct SupportFormView: View {
    static let number = "22792081282"
    static let display = "+227 92 08 12 82"

    @Environment(\.dismiss) private var dismiss
    @AppStorage("sf_name") private var name = ""
    @AppStorage("sf_phone") private var phone = ""
    @AppStorage("sf_city") private var city = ""
    @AppStorage("sf_school") private var school = ""
    @AppStorage("sf_profile") private var profile = "Élève"
    @State private var hasManual = true
    @State private var manualNumber = ""
    @State private var quantity = 1
    @State private var delivery = "Retrait au bureau HELP-ME"
    @State private var address = ""
    @State private var message = ""
    @State private var error: String?

    private let profiles = ["Élève", "Étudiant", "Fonctionnaire", "Autre"]
    private let deliveries = ["Retrait au bureau HELP-ME", "Livraison"]

    var body: some View {
        Form {
            Section {
                VStack(alignment: .leading, spacing: 6) {
                    Text("Assistance HELP-ME").font(.headline)
                    Text("Remplissez ce formulaire : il est envoyé par WhatsApp au \(Self.display). L’équipe HELP-ME vous répond pour activer votre compte ou livrer votre manuel.")
                        .font(.subheadline).foregroundColor(Theme.muted)
                }
                .padding(.vertical, 4)
            }
            Section("Vos informations") {
                TextField("Nom et prénom", text: $name).textContentType(.name)
                TextField("Téléphone (WhatsApp)", text: $phone).keyboardType(.phonePad).textContentType(.telephoneNumber)
                TextField("Ville / quartier", text: $city)
                TextField("Établissement ou service (facultatif)", text: $school)
                Picker("Profil", selection: $profile) { ForEach(profiles, id: \.self) { Text($0) } }
            }
            Section("Le manuel HELP-ME") {
                Picker("Avez-vous le manuel ?", selection: $hasManual) {
                    Text("Oui, je l’ai").tag(true)
                    Text("Non, je le commande").tag(false)
                }
                .pickerStyle(.segmented)
                if hasManual {
                    TextField("N° du manuel (facultatif)", text: $manualNumber)
                } else {
                    Stepper("Nombre de manuels : \(quantity)", value: $quantity, in: 1...50)
                    Picker("Remise", selection: $delivery) { ForEach(deliveries, id: \.self) { Text($0) } }
                    if delivery == "Livraison" {
                        TextField("Adresse de livraison", text: $address, axis: .vertical)
                    }
                }
            }
            Section("Message (facultatif)") {
                TextField("Votre question ou précision", text: $message, axis: .vertical).lineLimit(3...6)
            }
            if let e = error {
                Section { Text(e).foregroundColor(Theme.danger) }
            }
            Section {
                Button(action: send) {
                    Label("Envoyer par WhatsApp", systemImage: "paperplane.fill")
                        .frame(maxWidth: .infinity).font(.headline)
                }
                .listRowBackground(Theme.whatsapp).foregroundColor(.white)
                Button {
                    if let u = URL(string: "tel://+\(Self.number)") { UIApplication.shared.open(u) }
                } label: {
                    Label("Appeler le \(Self.display)", systemImage: "phone").frame(maxWidth: .infinity)
                }
            }
        }
        .navigationTitle("Formulaire HELP-ME")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar { ToolbarItem(placement: .cancellationAction) { Button("Fermer") { dismiss() } } }
    }

    private var missing: String? {
        if name.trimmingCharacters(in: .whitespaces).count < 2 { return "Nom et prénom" }
        if phone.filter(\.isNumber).count < 8 { return "Téléphone" }
        if city.trimmingCharacters(in: .whitespaces).isEmpty { return "Ville / quartier" }
        if !hasManual && delivery == "Livraison" && address.trimmingCharacters(in: .whitespaces).isEmpty { return "Adresse de livraison" }
        return nil
    }

    var text: String {
        var b = hasManual ? "Bonjour HELP-ME, je souhaite activer mon accès à l’application.\n"
                          : "Bonjour HELP-ME, je souhaite commander le manuel HELP-ME.\n"
        b += "\n*Formulaire étudiant*\n"
        func line(_ k: String, _ v: String) {
            let t = v.trimmingCharacters(in: .whitespacesAndNewlines)
            if !t.isEmpty { b += "• \(k) : \(t)\n" }
        }
        line("Nom et prénom", name)
        line("Téléphone", phone)
        line("Ville / quartier", city)
        line("Établissement", school)
        line("Profil", profile)
        line("A déjà le manuel", hasManual ? "Oui" : "Non")
        if hasManual {
            line("N° du manuel", manualNumber)
        } else {
            line("Commande", "\(quantity) manuel\(quantity > 1 ? "s" : "") HELP-ME")
            line("Remise", delivery)
            if delivery == "Livraison" { line("Adresse", address) }
        }
        let m = message.trimmingCharacters(in: .whitespacesAndNewlines)
        if !m.isEmpty { b += "\nMessage : \(m)\n" }
        b += "\nEnvoyé depuis l’application HELP-ME"
        return b
    }

    private func send() {
        if let m = missing { error = "Champ à compléter : \(m)"; return }
        error = nil
        var allowed = CharacterSet.alphanumerics
        allowed.insert(charactersIn: "-._~")
        let enc = text.addingPercentEncoding(withAllowedCharacters: allowed) ?? ""
        guard let url = URL(string: "https://api.whatsapp.com/send?phone=\(Self.number)&text=\(enc)") else { return }
        UIApplication.shared.open(url)
    }
}
