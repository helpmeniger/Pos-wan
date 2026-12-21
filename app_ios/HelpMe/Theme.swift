import SwiftUI

enum Theme {
    static let brand = Color(hex: "#326FBF")
    static let brandDark = Color(hex: "#1F4F96")
    static let text = Color(hex: "#1B2330")
    static let muted = Color(hex: "#667386")
    static let border = Color(hex: "#E2E7EF")
    static let bg = Color(hex: "#F4F6FA")
    static let success = Color(hex: "#1E9E62")
    static let warn = Color(hex: "#C98A00")
    static let danger = Color(hex: "#D64545")
    static let whatsapp = Color(hex: "#1E9E62")
}

extension Color {
    init(hex: String) {
        var s = hex.trimmingCharacters(in: .whitespaces)
        if s.hasPrefix("#") { s.removeFirst() }
        var v: UInt64 = 0
        Scanner(string: s).scanHexInt64(&v)
        if s.count == 8 {
            self.init(.sRGB, red: Double((v >> 16) & 0xFF) / 255, green: Double((v >> 8) & 0xFF) / 255,
                      blue: Double(v & 0xFF) / 255, opacity: Double((v >> 24) & 0xFF) / 255)
        } else {
            self.init(.sRGB, red: Double((v >> 16) & 0xFF) / 255, green: Double((v >> 8) & 0xFF) / 255,
                      blue: Double(v & 0xFF) / 255, opacity: 1)
        }
    }
}

/// Carte blanche arrondie, comme dans l'application Android.
struct CardStyle: ViewModifier {
    func body(content: Content) -> some View {
        content
            .padding(16)
            .background(Color.white)
            .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).stroke(Theme.border, lineWidth: 1))
    }
}

extension View {
    func card() -> some View { modifier(CardStyle()) }
}

/// Image d'un cours (fig_001, ill_word_15…), partagée avec Android (dossier drawable-nodpi).
enum CourseImage {
    static func load(_ name: String) -> UIImage? {
        guard let p = Bundle.main.path(forResource: name, ofType: "webp", inDirectory: "drawable-nodpi") else { return nil }
        return UIImage(contentsOfFile: p)
    }
}
