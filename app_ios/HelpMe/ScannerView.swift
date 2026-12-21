import SwiftUI
import AVFoundation

/// Lecture des codes-barres du manuel (Code 39, Code 128, EAN, QR).
struct ScannerView: View {
    let onCode: (String) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var denied = false
    @State private var manual = ""

    var body: some View {
        ZStack {
            Color.black.ignoresSafeArea()
            if denied {
                VStack(spacing: 14) {
                    Image(systemName: "camera").font(.system(size: 40)).foregroundColor(.white)
                    Text("L’accès à la caméra est refusé.").foregroundColor(.white).font(.headline)
                    Text("Autorisez la caméra dans Réglages > HELP-ME, ou saisissez le code imprimé sous le code-barres.")
                        .foregroundColor(.white.opacity(0.8)).multilineTextAlignment(.center)
                    Button("Ouvrir les Réglages") {
                        if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) }
                    }
                    .buttonStyle(.borderedProminent)
                }
                .padding(30)
            } else {
                CameraScanner { code in onCode(code) }.ignoresSafeArea()
                RoundedRectangle(cornerRadius: 18).stroke(Color.white, lineWidth: 3)
                    .frame(width: 280, height: 170)
            }
            VStack {
                HStack {
                    Button { dismiss() } label: {
                        Image(systemName: "xmark").font(.system(size: 16, weight: .bold)).foregroundColor(.white)
                            .frame(width: 42, height: 42).background(Color.black.opacity(0.5)).clipShape(Circle())
                    }
                    .accessibilityLabel("Fermer")
                    Spacer()
                }
                .padding(14)
                Spacer()
                VStack(spacing: 10) {
                    Text("Placez le code-barres de la leçon dans le cadre")
                        .foregroundColor(.white).font(.subheadline.bold())
                    HStack {
                        TextField("ou tapez le code (ex. 1001)", text: $manual)
                            .keyboardType(.numberPad).padding(10).background(Color.white)
                            .clipShape(RoundedRectangle(cornerRadius: 10))
                        Button("Ouvrir") { if !manual.isEmpty { onCode(manual) } }
                            .buttonStyle(.borderedProminent).disabled(manual.isEmpty)
                    }
                }
                .padding(16).background(Color.black.opacity(0.55))
            }
        }
        .onAppear {
            switch AVCaptureDevice.authorizationStatus(for: .video) {
            case .denied, .restricted: denied = true
            case .notDetermined:
                AVCaptureDevice.requestAccess(for: .video) { ok in DispatchQueue.main.async { denied = !ok } }
            default: break
            }
        }
    }
}

struct CameraScanner: UIViewControllerRepresentable {
    let onCode: (String) -> Void
    func makeUIViewController(context: Context) -> ScannerController { ScannerController(onCode: onCode) }
    func updateUIViewController(_ vc: ScannerController, context: Context) {}
}

final class ScannerController: UIViewController, AVCaptureMetadataOutputObjectsDelegate {
    private let session = AVCaptureSession()
    private var preview: AVCaptureVideoPreviewLayer?
    private let onCode: (String) -> Void
    private var done = false

    init(onCode: @escaping (String) -> Void) { self.onCode = onCode; super.init(nibName: nil, bundle: nil) }
    required init?(coder: NSCoder) { fatalError() }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .black
        guard let device = AVCaptureDevice.default(for: .video), let input = try? AVCaptureDeviceInput(device: device),
              session.canAddInput(input) else { return }
        session.addInput(input)
        let out = AVCaptureMetadataOutput()
        guard session.canAddOutput(out) else { return }
        session.addOutput(out)
        out.setMetadataObjectsDelegate(self, queue: .main)
        let wanted: [AVMetadataObject.ObjectType] = [.code39, .code39Mod43, .code128, .ean13, .ean8, .qr]
        out.metadataObjectTypes = wanted.filter { out.availableMetadataObjectTypes.contains($0) }
        let layer = AVCaptureVideoPreviewLayer(session: session)
        layer.videoGravity = .resizeAspectFill
        view.layer.addSublayer(layer)
        preview = layer
        if device.isFocusModeSupported(.continuousAutoFocus) {
            try? device.lockForConfiguration(); device.focusMode = .continuousAutoFocus; device.unlockForConfiguration()
        }
    }

    override func viewDidLayoutSubviews() {
        super.viewDidLayoutSubviews()
        preview?.frame = view.bounds
    }

    override func viewWillAppear(_ animated: Bool) {
        super.viewWillAppear(animated)
        DispatchQueue.global(qos: .userInitiated).async { [session] in if !session.isRunning { session.startRunning() } }
    }

    override func viewWillDisappear(_ animated: Bool) {
        super.viewWillDisappear(animated)
        DispatchQueue.global(qos: .userInitiated).async { [session] in if session.isRunning { session.stopRunning() } }
    }

    func metadataOutput(_ output: AVCaptureMetadataOutput, didOutput objects: [AVMetadataObject], from connection: AVCaptureConnection) {
        guard !done, let o = objects.first as? AVMetadataMachineReadableCodeObject, let v = o.stringValue, !v.isEmpty else { return }
        done = true
        AudioServicesPlaySystemSound(1057)
        UINotificationFeedbackGenerator().notificationOccurred(.success)
        onCode(v.replacingOccurrences(of: "*", with: "").trimmingCharacters(in: .whitespaces))
    }
}
