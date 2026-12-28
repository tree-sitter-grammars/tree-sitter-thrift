import XCTest
import SwiftTreeSitter
import TreeSitterThrift

final class TreeSitterThriftTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_thrift())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Thrift grammar")
    }
}
