import SwiftUI

struct Question: Decodable, Hashable {
    let category: String
    let question: String
    let options: [String]
    let answer: String
    let explanation: String?
}

/// Quiz hors ligne (questions.json, partagé avec Android).
struct QuizView: View {
    @State private var all: [Question] = []
    @State private var round: [Question] = []
    @State private var index = 0
    @State private var picked: String?
    @State private var score = 0
    @State private var category: String?

    var body: some View {
        Group {
            if round.isEmpty { chooser }
            else if index >= round.count { result }
            else { question(round[index]) }
        }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle("Quiz")
        .navigationBarTitleDisplayMode(.inline)
        .onAppear(perform: load)
    }

    private var categories: [String] {
        var seen = Set<String>()
        return all.map(\.category).filter { seen.insert($0).inserted }
    }

    private var chooser: some View {
        List {
            Section {
                Text("Choisissez un thème : 10 questions tirées au hasard.").foregroundColor(Theme.muted)
            }
            Section {
                Button { start(nil) } label: { row("Tous les thèmes", count: all.count) }
                ForEach(categories, id: \.self) { c in
                    Button { start(c) } label: { row(c, count: all.filter { $0.category == c }.count) }
                }
            }
        }
    }

    private func row(_ t: String, count: Int) -> some View {
        HStack {
            Text(t).foregroundColor(Theme.text)
            Spacer()
            Text("\(count)").foregroundColor(Theme.muted)
            Image(systemName: "chevron.right").font(.caption).foregroundColor(Theme.muted)
        }
    }

    private func question(_ q: Question) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                HStack {
                    Text(q.category).font(.caption.bold()).foregroundColor(Theme.brand)
                    Spacer()
                    Text("Question \(index + 1)/\(round.count)").font(.caption).foregroundColor(Theme.muted)
                }
                ProgressView(value: Double(index), total: Double(round.count)).tint(Theme.brand)
                Text(q.question).font(.title3.bold()).foregroundColor(Theme.text)
                ForEach(q.options, id: \.self) { o in
                    Button { if picked == nil { picked = o; if o == q.answer { score += 1 } } } label: {
                        HStack {
                            Text(o).foregroundColor(Theme.text).multilineTextAlignment(.leading)
                            Spacer()
                            if let p = picked {
                                if o == q.answer { Image(systemName: "checkmark.circle.fill").foregroundColor(Theme.success) }
                                else if o == p { Image(systemName: "xmark.circle.fill").foregroundColor(Theme.danger) }
                            }
                        }
                        .padding(14).frame(maxWidth: .infinity, alignment: .leading)
                        .background(background(o, q))
                        .clipShape(RoundedRectangle(cornerRadius: 12))
                        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Theme.border))
                    }
                    .buttonStyle(.plain)
                }
                if picked != nil {
                    if let e = q.explanation, !e.isEmpty {
                        Text(e).font(.subheadline).foregroundColor(Theme.text)
                            .padding(12).frame(maxWidth: .infinity, alignment: .leading)
                            .background(Theme.brand.opacity(0.08)).clipShape(RoundedRectangle(cornerRadius: 10))
                    }
                    Button { picked = nil; index += 1 } label: {
                        Text(index + 1 < round.count ? "Question suivante" : "Voir mon score")
                            .font(.headline).frame(maxWidth: .infinity).padding(.vertical, 13)
                            .background(Theme.brand).foregroundColor(.white).clipShape(RoundedRectangle(cornerRadius: 12))
                    }
                }
            }
            .padding(16)
        }
    }

    private func background(_ o: String, _ q: Question) -> Color {
        guard let p = picked else { return .white }
        if o == q.answer { return Theme.success.opacity(0.12) }
        if o == p { return Theme.danger.opacity(0.12) }
        return .white
    }

    private var result: some View {
        VStack(spacing: 16) {
            Spacer()
            Image(systemName: score >= round.count / 2 ? "rosette" : "arrow.clockwise.circle")
                .font(.system(size: 56)).foregroundColor(Theme.brand)
            Text("\(score) / \(round.count)").font(.system(size: 44, weight: .bold)).foregroundColor(Theme.text)
            Text(score >= round.count * 8 / 10 ? "Excellent travail !" : (score >= round.count / 2 ? "Bien, continuez !" : "Relisez les leçons et réessayez."))
                .foregroundColor(Theme.muted)
            Button("Rejouer ce thème") { start(category) }.buttonStyle(.borderedProminent)
            Button("Changer de thème") { round = [] }
            Spacer()
        }
        .padding(24)
    }

    private func load() {
        guard all.isEmpty, let url = Bundle.main.url(forResource: "questions", withExtension: "json"),
              let d = try? Data(contentsOf: url), let q = try? JSONDecoder().decode([Question].self, from: d) else { return }
        all = q
    }

    private func start(_ c: String?) {
        category = c
        let pool = c == nil ? all : all.filter { $0.category == c }
        round = Array(pool.shuffled().prefix(10)).map {
            Question(category: $0.category, question: $0.question, options: $0.options.shuffled(), answer: $0.answer, explanation: $0.explanation)
        }
        index = 0; score = 0; picked = nil
    }
}
