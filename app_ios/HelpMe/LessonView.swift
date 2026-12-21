import SwiftUI

struct LessonView: View {
    @EnvironmentObject var course: CourseStore
    @EnvironmentObject var progress: ProgressStore
    @EnvironmentObject var router: Router
    let lesson: Lesson

    var body: some View {
        let module = course.moduleOf(lesson)
        let color = Color(hex: module?.color ?? "#326FBF")
        let video = course.videoCode(for: lesson)
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if let m = module {
                    Text(m.title.uppercased()).font(.caption.bold()).foregroundColor(color)
                }
                Text(lesson.title).font(.title2.bold()).foregroundColor(Theme.text)
                HStack(spacing: 12) {
                    if let n = lesson.minutes { Label("\(n) min", systemImage: "clock") }
                    if let c = lesson.codes?.first ?? lesson.code { Label("Code \(c)", systemImage: "barcode") }
                }
                .font(.footnote).foregroundColor(Theme.muted)

                if let v = video {
                    Button { router.video = VideoCode(id: v) } label: {
                        HStack(spacing: 12) {
                            Image(systemName: "play.fill").font(.system(size: 18, weight: .bold)).foregroundColor(.white)
                                .frame(width: 44, height: 44).background(color).clipShape(Circle())
                            VStack(alignment: .leading, spacing: 2) {
                                Text("Regarder la vidéo").font(.headline).foregroundColor(Theme.text)
                                Text("Démonstration animée et commentée").font(.subheadline).foregroundColor(Theme.muted)
                            }
                            Spacer()
                        }
                        .card()
                    }
                    .buttonStyle(.plain)
                }

                if !lesson.blocks.contains(where: { $0.s("t") == "fig" }), CourseImage.load("ill_" + lesson.id) != nil {
                    FigureView(name: "ill_" + lesson.id, caption: nil)
                }

                BlocksView(blocks: lesson.blocks, accent: color)

                if let a = lesson.action, a.s("target") == "MainActivity5" {
                    Button { router.simulator = true } label: {
                        Label(a.s("label").isEmpty ? "Ouvrir le simulateur" : a.s("label"), systemImage: "squareshape.split.2x2")
                            .frame(maxWidth: .infinity).padding(.vertical, 14)
                            .background(color).foregroundColor(.white).font(.headline)
                            .clipShape(RoundedRectangle(cornerRadius: 14, style: .continuous))
                    }
                }
            }
            .padding(16)
            .padding(.bottom, 20)
        }
        .background(Theme.bg.ignoresSafeArea())
        .navigationBarTitleDisplayMode(.inline)
        .safeAreaInset(edge: .bottom) { bottomBar(color: color, video: video) }
    }

    private func bottomBar(color: Color, video: String?) -> some View {
        let prev = course.neighbour(of: lesson, -1), next = course.neighbour(of: lesson, 1)
        let learned = progress.isLearned(lesson.id)
        return HStack(spacing: 10) {
            navButton("chevron.left", enabled: prev != nil, label: "Leçon précédente") { if let p = prev { replace(with: p) } }
            Button { progress.toggle(lesson.id) } label: {
                Label(learned ? "Compris" : "J’ai compris", systemImage: learned ? "checkmark.circle.fill" : "checkmark.circle")
                    .font(.subheadline.bold()).frame(maxWidth: .infinity).padding(.vertical, 11)
                    .background(learned ? Theme.success : color).foregroundColor(.white)
                    .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            }
            if let v = video {
                Button { router.video = VideoCode(id: v) } label: {
                    Label("Vidéo", systemImage: "play.rectangle.fill").font(.subheadline.bold())
                        .padding(.vertical, 11).padding(.horizontal, 12)
                        .background(Color.white).foregroundColor(color)
                        .overlay(RoundedRectangle(cornerRadius: 12).stroke(color, lineWidth: 1.5))
                }
            }
            navButton("chevron.right", enabled: next != nil, label: "Leçon suivante") { if let n = next { replace(with: n) } }
        }
        .padding(.horizontal, 12).padding(.vertical, 8)
        .background(.ultraThinMaterial)
    }

    private func navButton(_ icon: String, enabled: Bool, label: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Image(systemName: icon).font(.system(size: 16, weight: .bold))
                .frame(width: 42, height: 42).background(Color.white)
                .clipShape(RoundedRectangle(cornerRadius: 12)).overlay(RoundedRectangle(cornerRadius: 12).stroke(Theme.border))
        }
        .disabled(!enabled).opacity(enabled ? 1 : 0.35)
        .accessibilityLabel(label)
    }

    private func replace(with l: Lesson) {
        if !router.path.isEmpty { router.path.removeLast() }
        router.path.append(.lesson(l.id))
    }
}

/// Rendu des blocs du cours (mêmes types que l'application Android).
struct BlocksView: View {
    let blocks: [JSONValue]
    let accent: Color

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { _, b in
                BlockView(block: b, accent: accent)
            }
        }
    }
}

struct BlockView: View {
    let block: JSONValue
    let accent: Color

    var body: some View {
        let t = block.s("t")
        switch t {
        case "p":
            rich(block.s("x"))
        case "h":
            Text(RichText.make(block.s("x"))).font(.title3.bold()).foregroundColor(Theme.text).padding(.top, 6)
        case "h4":
            Text(RichText.make(block.s("x"))).font(.headline).foregroundColor(accent).padding(.top, 2)
        case "ul", "ol":
            VStack(alignment: .leading, spacing: 7) {
                ForEach(Array((block["items"]?.strings ?? []).enumerated()), id: \.offset) { i, s in
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text(t == "ol" ? "\(i + 1)." : "•").bold().foregroundColor(accent).frame(minWidth: 16, alignment: .leading)
                        rich(s)
                    }
                }
            }
        case "goals":
            VStack(alignment: .leading, spacing: 8) {
                Label("Objectifs", systemImage: "target").font(.subheadline.bold()).foregroundColor(accent)
                ForEach(Array((block["items"]?.strings ?? []).enumerated()), id: \.offset) { _, s in
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Image(systemName: "checkmark").font(.caption.bold()).foregroundColor(accent)
                        rich(s)
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading).padding(14)
            .background(accent.opacity(0.08)).clipShape(RoundedRectangle(cornerRadius: 14))
        case "box":
            let k = block.s("k")
            let c: Color = k == "warn" ? Theme.warn : (k == "tip" ? Theme.success : (k == "danger" ? Theme.danger : accent))
            let icon = k == "warn" ? "exclamationmark.triangle" : (k == "tip" ? "lightbulb" : "info.circle")
            VStack(alignment: .leading, spacing: 6) {
                if !block.s("title").isEmpty {
                    Label { Text(RichText.make(block.s("title"))) } icon: { Image(systemName: icon) }
                        .font(.subheadline.bold()).foregroundColor(c)
                }
                rich(block.s("x"))
            }
            .frame(maxWidth: .infinity, alignment: .leading).padding(14)
            .background(c.opacity(0.08))
            .overlay(Rectangle().fill(c).frame(width: 4), alignment: .leading)
            .clipShape(RoundedRectangle(cornerRadius: 10))
        case "table":
            TableBlock(head: block["head"]?.strings ?? [], rows: (block["rows"]?.array ?? []).map { $0.strings }, accent: accent)
        case "fig":
            FigureView(name: block.s("img"), caption: block.s("cap"))
        case "cards":
            VStack(spacing: 10) {
                ForEach(Array((block["items"]?.array ?? []).enumerated()), id: \.offset) { _, it in
                    VStack(alignment: .leading, spacing: 5) {
                        Text(RichText.make(it.s("title"))).font(.headline).foregroundColor(accent)
                        rich(it.s("x"))
                    }
                    .frame(maxWidth: .infinity, alignment: .leading).card()
                }
            }
        case "prompt":
            VStack(alignment: .leading, spacing: 6) {
                Label { Text(RichText.make(block.s("title"))) } icon: { Image(systemName: "text.bubble") }
                    .font(.subheadline.bold()).foregroundColor(Color(hex: "#7A5CD6"))
                rich(block.s("x")).italic()
            }
            .frame(maxWidth: .infinity, alignment: .leading).padding(14)
            .background(Color(hex: "#7A5CD6").opacity(0.08)).clipShape(RoundedRectangle(cornerRadius: 12))
        case "code":
            Text(RichText.make(block.s("x"))).font(.system(.callout, design: .monospaced))
                .frame(maxWidth: .infinity, alignment: .leading).padding(12)
                .background(Color(hex: "#EEF1F6")).clipShape(RoundedRectangle(cornerRadius: 8))
        case "note":
            Text(RichText.make(block.s("x"))).font(.footnote).foregroundColor(Theme.muted)
        case "gloss":
            VStack(alignment: .leading, spacing: 9) {
                ForEach(Array((block["items"]?.array ?? []).enumerated()), id: \.offset) { _, it in
                    (Text(it.s("term")).bold().foregroundColor(accent) + Text(" : ") + Text(RichText.make(it.s("def"))))
                        .foregroundColor(Theme.text)
                }
            }
        case "ex":
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    Label { Text(RichText.make(block.s("title"))) } icon: { Image(systemName: "pencil.circle") }
                        .font(.headline).foregroundColor(Theme.text)
                    Spacer()
                    if !block.s("lvl").isEmpty {
                        Text(block.s("lvl")).font(.caption.bold()).padding(.horizontal, 8).padding(.vertical, 3)
                            .background(accent.opacity(0.12)).foregroundColor(accent).clipShape(Capsule())
                    }
                }
                BlocksView(blocks: block["blocks"]?.array ?? [], accent: accent)
            }
            .card()
        default:
            if !block.s("x").isEmpty { rich(block.s("x")) }
        }
    }

    private func rich(_ html: String) -> Text {
        Text(RichText.make(html)).foregroundColor(Theme.text)
    }
}

struct FigureView: View {
    let name: String
    let caption: String?

    var body: some View {
        if let img = CourseImage.load(name) {
            VStack(alignment: .leading, spacing: 6) {
                Image(uiImage: img).resizable().scaledToFit()
                    .frame(maxWidth: .infinity)
                    .clipShape(RoundedRectangle(cornerRadius: 12))
                if let c = caption, !c.isEmpty {
                    Text(RichText.make(c)).font(.footnote).foregroundColor(Theme.muted)
                }
            }
        }
    }
}

struct TableBlock: View {
    let head: [String]
    let rows: [[String]]
    let accent: Color

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            VStack(alignment: .leading, spacing: 0) {
                if !head.isEmpty { row(head, header: true) }
                ForEach(Array(rows.enumerated()), id: \.offset) { i, r in
                    row(r, header: false).background(i % 2 == 1 ? Theme.bg : Color.white)
                }
            }
            .overlay(RoundedRectangle(cornerRadius: 10).stroke(Theme.border))
            .clipShape(RoundedRectangle(cornerRadius: 10))
        }
    }

    private func row(_ cells: [String], header: Bool) -> some View {
        HStack(alignment: .top, spacing: 0) {
            ForEach(Array(cells.enumerated()), id: \.offset) { _, c in
                Text(RichText.make(c)).font(header ? .subheadline.bold() : .subheadline)
                    .foregroundColor(header ? .white : Theme.text)
                    .frame(width: cells.count > 2 ? 150 : 165, alignment: .leading)
                    .padding(10)
            }
        }
        .background(header ? accent : Color.clear)
    }
}
