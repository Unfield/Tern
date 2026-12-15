import SwiftUI

// The UI tests need a host app; it shows nothing. The tests drive the app
// under test by its bundle id.
@main
struct BenchDriverApp: App {
    var body: some Scene { WindowGroup { Text("BenchDriver") } }
}
