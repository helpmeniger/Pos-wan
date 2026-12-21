import SwiftUI

/// Convertit le HTML simple des leçons (<b>, <i>, <br>, entités) en texte enrichi SwiftUI.
enum RichText {
    static func make(_ html: String) -> AttributedString {
        var out = AttributedString()
        var bold = 0, italic = 0
        var i = html.startIndex
        var buffer = ""

        func flush() {
            guard !buffer.isEmpty else { return }
            var a = AttributedString(decode(buffer))
            var intent: InlinePresentationIntent = []
            if bold > 0 { intent.insert(.stronglyEmphasized) }
            if italic > 0 { intent.insert(.emphasized) }
            if !intent.isEmpty { a.inlinePresentationIntent = intent }
            out += a
            buffer = ""
        }

        while i < html.endIndex {
            let ch = html[i]
            if ch == "<", let close = html[i...].firstIndex(of: ">") {
                flush()
                let raw = html[html.index(after: i)..<close].trimmingCharacters(in: .whitespaces).lowercased()
                let closing = raw.hasPrefix("/")
                let name = raw.drop(while: { $0 == "/" }).prefix(while: { $0.isLetter || $0.isNumber })
                switch name {
                case "b", "strong": bold += closing ? -1 : 1
                case "i", "em": italic += closing ? -1 : 1
                case "br": out += AttributedString("\n")
                default: break
                }
                bold = max(bold, 0)
                italic = max(italic, 0)
                i = html.index(after: close)
            } else {
                buffer.append(ch)
                i = html.index(after: i)
            }
        }
        flush()
        return out
    }

    /// Texte sans balises (titres, recherche).
    static func plain(_ html: String) -> String { String(make(html).characters) }

    private static func decode(_ s: String) -> String {
        guard s.contains("&") else { return s }
        return s.replacingOccurrences(of: "&nbsp;", with: "\u{00A0}")
            .replacingOccurrences(of: "&lt;", with: "<")
            .replacingOccurrences(of: "&gt;", with: ">")
            .replacingOccurrences(of: "&quot;", with: "\"")
            .replacingOccurrences(of: "&#39;", with: "'")
            .replacingOccurrences(of: "&amp;", with: "&")
    }
}
