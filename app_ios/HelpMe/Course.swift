import Foundation

/// Valeur JSON libre : les blocs des leçons ont des champs différents selon leur type.
enum JSONValue: Decodable, Hashable {
    case string(String), number(Double), bool(Bool), object([String: JSONValue]), array([JSONValue]), null

    init(from decoder: Decoder) throws {
        let c = try decoder.singleValueContainer()
        if c.decodeNil() { self = .null }
        else if let b = try? c.decode(Bool.self) { self = .bool(b) }
        else if let n = try? c.decode(Double.self) { self = .number(n) }
        else if let s = try? c.decode(String.self) { self = .string(s) }
        else if let a = try? c.decode([JSONValue].self) { self = .array(a) }
        else { self = .object(try c.decode([String: JSONValue].self)) }
    }

    var string: String? { if case .string(let s) = self { return s }; return nil }
    var array: [JSONValue] { if case .array(let a) = self { return a }; return [] }
    var strings: [String] { array.compactMap { $0.string } }
    subscript(key: String) -> JSONValue? { if case .object(let o) = self { return o[key] }; return nil }
    /// Texte d'un champ (chaîne vide si absent).
    func s(_ key: String) -> String { self[key]?.string ?? "" }
}

struct Course: Decodable {
    let modules: [Module]
    let tips: [Tip]
    let shortcuts: [Shortcut]
}

struct Module: Decodable, Identifiable, Hashable {
    let id: String
    let title: String
    let subtitle: String?
    let color: String
    let icon: String
    let sections: [CourseSection]

    var lessons: [Lesson] { sections.flatMap { $0.lessons } }

    /// Symbole iOS proche de l'icône Android du module.
    var symbol: String {
        switch icon {
        case "ic_mod_computer": return "desktopcomputer"
        case "ic_mod_windows": return "squareshape.split.2x2"
        case "ic_mod_internet": return "globe"
        case "ic_mod_word": return "doc.text"
        case "ic_mod_excel": return "tablecells"
        case "ic_mod_powerpoint": return "play.rectangle"
        case "ic_mod_ai": return "brain"
        case "ic_mod_tips": return "lightbulb"
        default: return "books.vertical"
        }
    }
}

struct CourseSection: Decodable, Hashable {
    let title: String
    let lessons: [Lesson]
}

struct Lesson: Decodable, Identifiable, Hashable {
    let id: String
    let title: String
    let blocks: [JSONValue]
    let code: String?
    let codes: [String]?
    let summary: String?
    let minutes: Int?
    let exercises: Int?
    let kind: String?
    let action: JSONValue?

    static func == (a: Lesson, b: Lesson) -> Bool { a.id == b.id }
    func hash(into h: inout Hasher) { h.combine(id) }

    var isManual: Bool { !(codes ?? []).isEmpty }
}

struct Tip: Decodable, Hashable {
    let module: String?
    let lesson: String?
    let title: String
    let x: String
}

struct Shortcut: Decodable, Hashable {
    let keys: String
    let action: String
    let ctx: String?
    let lesson: String?
}

/// Cours chargé depuis course.json (le même fichier que l'application Android).
final class CourseStore: ObservableObject {
    let modules: [Module]
    let tips: [Tip]
    let shortcuts: [Shortcut]

    /// Leçons dont la vidéo n'a pas le numéro du code-barres (même table que sur Android).
    static let byLesson: [String: String] = [
        "powerpoint-x001": "P004", "powerpoint-x002": "P002", "powerpoint-x003": "P001", "powerpoint-x006": "P003",
        "word-07": "W007", "word-08": "W008",
    ]

    init() {
        var c: Course?
        if let url = Bundle.main.url(forResource: "course", withExtension: "json"), let data = try? Data(contentsOf: url) {
            c = try? JSONDecoder().decode(Course.self, from: data)
        }
        modules = c?.modules ?? []
        tips = c?.tips ?? []
        shortcuts = c?.shortcuts ?? []
    }

    func module(_ id: String) -> Module? { modules.first { $0.id == id } }

    func lesson(_ id: String) -> Lesson? {
        for m in modules { if let l = m.lessons.first(where: { $0.id == id }) { return l } }
        return nil
    }

    func moduleOf(_ lesson: Lesson) -> Module? { modules.first { $0.lessons.contains(lesson) } }

    func lesson(byCode code: String) -> Lesson? {
        for m in modules { if let l = m.lessons.first(where: { ($0.codes ?? []).contains(code) || $0.code == code }) { return l } }
        return nil
    }

    /// La vidéo animée du code existe-t-elle (anim/lessons/L<code>.js) ?
    static func hasVideo(_ code: String) -> Bool {
        Bundle.main.path(forResource: "L" + code, ofType: "js", inDirectory: "anim/lessons") != nil
    }

    func videoCode(for lesson: Lesson) -> String? {
        if let m = Self.byLesson[lesson.id], Self.hasVideo(m) { return m }
        for c in lesson.codes ?? [] where Self.hasVideo(c) { return c }
        return nil
    }

    func neighbour(of lesson: Lesson, _ delta: Int) -> Lesson? {
        guard let m = moduleOf(lesson), let i = m.lessons.firstIndex(of: lesson) else { return nil }
        let j = i + delta
        return m.lessons.indices.contains(j) ? m.lessons[j] : nil
    }

    var tipOfTheDay: Tip? {
        guard !tips.isEmpty else { return nil }
        let day = Calendar.current.ordinality(of: .day, in: .era, for: Date()) ?? 0
        return tips[day % tips.count]
    }
}

/// Leçons marquées « J'ai compris » (gardées sur le téléphone).
final class ProgressStore: ObservableObject {
    @Published private(set) var learned: Set<String>
    private let key = "learned_lessons"

    init() { learned = Set(UserDefaults.standard.stringArray(forKey: key) ?? []) }

    func isLearned(_ id: String) -> Bool { learned.contains(id) }

    func toggle(_ id: String) {
        if learned.contains(id) { learned.remove(id) } else { learned.insert(id) }
        UserDefaults.standard.set(Array(learned), forKey: key)
    }

    func count(in module: Module) -> Int { module.lessons.filter { learned.contains($0.id) }.count }
}
