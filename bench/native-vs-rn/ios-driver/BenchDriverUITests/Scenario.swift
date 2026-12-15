import XCTest

/// Scenario drives the app named by the BENCH_BUNDLE environment variable
/// (land.tern.spike.nativetodo or land.tern.bench.rntodo) through the same
/// steps with real touches, launched with BENCH_ARGS (space separated).
/// The app's BenchProbe measures; this test only acts.
///
///   1. Todos (500): tick the first todo 10 times, delete the first todo 10 times.
///   2. Open the 1000-row tab.
///   3. Tick rows 2 to 11.
///   4. Flick the list up 5 times and down 5 times.
///   5. Tap the note field; the probe then types "Hallo Welt, 1000 Zeilen"
///      into it (-probe-type), one character every 300 ms.
final class Scenario: XCTestCase {
    func testScenario() throws {
        let env = ProcessInfo.processInfo.environment
        let bundle = try XCTUnwrap(env["BENCH_BUNDLE"], "set TEST_RUNNER_BENCH_BUNDLE")
        let app = XCUIApplication(bundleIdentifier: bundle)
        app.launchArguments = (env["BENCH_ARGS"] ?? "-probe").split(separator: " ").map(String.init)
        app.launch()
        sleep(3)

        // 1. Todos: tick and delete the first todo.
        for _ in 0..<10 {
            let del = app.descendants(matching: .any).matching(identifier: "×").firstMatch
            XCTAssert(del.waitForExistence(timeout: 5))
            // The tick circle is 12 + 13 points right of the card's left
            // edge, which is 20 points in: x = 45, on the delete button's row.
            tap(app, x: 45, y: del.frame.midY)
            usleep(700_000)
        }
        for _ in 0..<10 {
            let del = app.descendants(matching: .any).matching(identifier: "×").firstMatch
            tap(app, x: del.frame.midX, y: del.frame.midY)
            usleep(700_000)
        }

        // 2. The 1000-row tab.
        let tab = app.descendants(matching: .any).matching(identifier: "1000 Zeilen").firstMatch
        XCTAssert(tab.waitForExistence(timeout: 5))
        tap(app, x: tab.frame.midX, y: tab.frame.midY)
        sleep(3)

        // 3. Tick rows 2 to 11: the box is 20 points in, 20 wide.
        for i in 2...11 {
            let row = app.staticTexts.matching(identifier: "Zeile \(i)").firstMatch
            XCTAssert(row.waitForExistence(timeout: 5))
            tap(app, x: 30, y: row.frame.midY)
            usleep(700_000)
        }

        // 4. Fling.
        // A flick of 300 points at 3000 points a second, from the
        // middle of the list, then 2.5 s for the list to coast and stop.
        let list = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.6))
        for dir in [-1.0, 1.0] {
            for _ in 0..<5 {
                let from = list.withOffset(CGVector(dx: 0, dy: -dir * 150))
                let to = list.withOffset(CGVector(dx: 0, dy: dir * 150))
                from.press(forDuration: 0.01, thenDragTo: to, withVelocity: XCUIGestureVelocity(3000), thenHoldForDuration: 0)
                usleep(2_500_000)
            }
        }
        sleep(2)

        // 5. Typing (the probe types once the field has the keyboard).
        let field = app.textFields.firstMatch
        XCTAssert(field.waitForExistence(timeout: 5))
        tap(app, x: field.frame.midX, y: field.frame.midY)
        sleep(15)
    }

    private func tap(_ app: XCUIApplication, x: CGFloat, y: CGFloat) {
        app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: x, dy: y)).tap()
    }
}
