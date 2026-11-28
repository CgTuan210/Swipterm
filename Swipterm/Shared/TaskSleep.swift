import Foundation

extension Task where Success == Never, Failure == Never {
    nonisolated static func sleep(seconds: TimeInterval) async throws {
        try await sleep(nanoseconds: UInt64(seconds * 1_000_000_000))
    }
}
