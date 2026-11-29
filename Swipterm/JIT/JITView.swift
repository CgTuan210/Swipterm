#if DEBUG || SIDELOAD
    import Perception
    import SwiftUI
    import UIKit

    struct JITRow: View {
        @Environment(SwiptJIT.self) private var jit

        @State private var isPresented = false

        var body: some View {
            WithPerceptionTracking {
                if !jit.hidesSettings {
                    Button {
                        isPresented = true
                    } label: {
                        LabeledContentCompat {
                            Text(jit.isActive ? "Enabled" : "Not Enabled")
                        } label: {
                            Text(verbatim: "JIT")
                        }
                    }
                    .foregroundStyle(.primary)
                    .sheet(isPresented: $isPresented) {
                        NavigationStackCompat {
                            JITView()
                        }
                    }
                }
            }
        }
    }

    private struct JITView: View {
        @Environment(SwiptJIT.self) private var jit

        @State private var tokenDraft = ""
        @State private var isEditingToken = false

        var body: some View {
            WithPerceptionTracking {
                let isEnabled = jit.isActive || jit.status == .enabling
                let errorMessage = jit.errorMessage
                Form {
                    Section {
                        Toggle("Enabled", isOn: Binding {
                            isEnabled
                        } set: { enabled in
                            jit.setEnabled(enabled)
                        })
                        .disabled(!jit.isConnected && !jit.isPrepared)

                        LabeledContentCompat("Swipt Status") {
                            Text(statusText)
                        }

                        if jit.requiresToken {
                            Button {
                                tokenDraft = jit.token
                                isEditingToken = true
                            } label: {
                                LabeledContentCompat("Swipt Token") {
                                    if jit.token.isEmpty {
                                        Text("Required")
                                    } else {
                                        Text(verbatim: String(repeating: "•", count: min(jit.token.count, 3)))
                                    }
                                }
                            }
                            .foregroundStyle(.primary)
                            .modifier(TokenAlert(isPresented: $isEditingToken, token: $tokenDraft) {
                                jit.updateToken(tokenDraft.trimmingCharacters(in: .whitespacesAndNewlines))
                            })
                        }
                    }
                    .alert("Couldn’t Enable JIT", isPresented: Binding {
                        errorMessage != nil
                    } set: { presented in
                        if !presented {
                            jit.dismissError()
                        }
                    }, presenting: errorMessage) { _ in } message: { message in
                        Text(message)
                    }
                }
                .navigationTitle(Text(verbatim: "JIT"))
                .navigationBarTitleDisplayMode(.inline)
            }
        }

        private var statusText: LocalizedStringKey {
            switch jit.status {
            case .searching: "Searching…"
            case .notFound: "Not Found"
            case .connecting: "Connecting…"
            case .unauthenticated: jit.token.isEmpty ? "Token Required" : "Incorrect Token"
            case .connected: "Connected"
            case .enabling: "Enabling…"
            case .unreachable: "Not Connected"
            }
        }
    }

    private struct TokenAlert: ViewModifier {
        @Binding var isPresented: Bool
        @Binding var token: String
        let onConfirm: () -> Void

        func body(content: Content) -> some View {
            if #available(iOS 16, *) {
                content
                    .alert("Swipt Token", isPresented: $isPresented) {
                        TextField("Swipt Token", text: $token)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                        Button("Cancel", role: .cancel) {}
                        Button("OK", action: onConfirm)
                    }
            } else {
                content
                    .background {
                        LegacyTokenAlert(isPresented: $isPresented, token: $token, onConfirm: onConfirm)
                    }
            }
        }
    }

    private struct LegacyTokenAlert: UIViewControllerRepresentable {
        @Binding var isPresented: Bool
        @Binding var token: String
        let onConfirm: () -> Void

        func makeUIViewController(context _: Context) -> UIViewController {
            UIViewController()
        }

        func updateUIViewController(_ presenter: UIViewController, context _: Context) {
            guard isPresented, presenter.presentedViewController == nil else { return }
            let alert = UIAlertController(title: String(localized: "Swipt Token"), message: nil, preferredStyle: .alert)
            alert.addTextField { field in
                field.text = token
                field.placeholder = String(localized: "Swipt Token")
                field.autocapitalizationType = .none
                field.autocorrectionType = .no
            }
            alert.addAction(UIAlertAction(title: String(localized: "Cancel"), style: .cancel) { _ in
                isPresented = false
            })
            alert.addAction(UIAlertAction(title: String(localized: "OK"), style: .default) { _ in
                token = alert.textFields![0].text ?? ""
                isPresented = false
                onConfirm()
            })
            presenter.present(alert, animated: true)
        }
    }
#endif
