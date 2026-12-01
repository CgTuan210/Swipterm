import Perception
import SwiftUI
import UIKit

struct SettingsView: View {
    @Environment(ContainerStore.self) private var store
    #if CUSTOM_NONJIT
        @Environment(LinuxSystem.self) private var system
    #endif
    @Environment(AppSettings.self) private var settings
    @Environment(HostLocation.self) private var location
    @Environment(\.dismiss) private var dismiss
    @State private var path: [ContainerRoute] = []
    @State private var isImportingContainer = false

    var body: some View {
        WithPerceptionTracking {
            @Perception.Bindable var location = location
            NavigationStackCompat(path: $path) {
                Form {
                    Section("Engine") {
                        #if DEBUG || SIDELOAD
                            JITRow()
                        #endif
                        #if CUSTOM_NONJIT
                            HStack {
                                Text("Execution backend")
                                Spacer()
                                Text("Non-JIT").foregroundStyle(.secondary)
                            }
                        #endif
                        #if DEBUG || SIDELOAD || TESTFLIGHT || CUSTOM_NONJIT
                            caffeinateToggle
                        #else
                            if settings.isCaffeinateAvailable {
                                caffeinateToggle
                            }
                        #endif
                    }
                    #if CUSTOM_NONJIT
                        Section("Shared Projects") {
                            Text("Files → On My iPhone → Pocket Linux → Projects")
                            Text("Linux: /mnt/ios-projects")
                            Text(system.sharedProjectsStatus)
                                .foregroundStyle(.secondary)
                        }
                    #endif
                    ContainerListSection {
                        path.append(.newContainer)
                    } onImport: {
                        isImportingContainer = true
                    } row: { container in
                        NavigationLinkCompat(value: ContainerRoute.container(container.id), path: $path) {
                            ContainerLabel(container: container)
                        }
                    } creationRow: { creation in
                        NavigationLinkCompat(value: ContainerRoute.creation(creation.id), path: $path) {
                            ContainerCreationLabel(creation: creation)
                        }
                    }
                    Section("Statistics") {
                        NavigationLink("Power Usage") {
                            PowerUsageView()
                        }
                    }
                    Section("Terminal") {
                        NavigationLink("Ghostty Configuration") {
                            GhosttyConfigurationView(settings: settings)
                        }
                    }
                }
                .navigationTitle("Settings")
                .navigationBarTitleDisplayMode(.inline)
                .modifier(ContainerDestinationModifier(path: $path, dismissSettings: dismiss))
                .modifier(ContainerImporterModifier(isPresented: $isImportingContainer) { creation in
                    path.append(.creation(creation.id))
                })
                .alert("No Location Access", isPresented: $location.isPresentingDeniedAlert) {
                    Button("Open Settings") {
                        UIApplication.shared.open(URL(string: UIApplication.openSettingsURLString)!)
                    }
                    Button("OK", role: .cancel) {}
                }
            }
            .onAppear {
                location.isSettingsVisible = true
            }
            .onDisappear {
                location.isSettingsVisible = false
                location.isPresentingDeniedAlert = false
            }
            .interactiveDismissDisabled(!store.exportProgress.isEmpty)
        }
    }

    private var caffeinateToggle: some View {
        let isCaffeinateEnabled = settings.isCaffeinateEnabled
        return Toggle("Keep Running in Background", isOn: Binding {
            isCaffeinateEnabled
        } set: { isEnabled in
            location.setCaffeinateEnabled(isEnabled)
        })
    }
}
