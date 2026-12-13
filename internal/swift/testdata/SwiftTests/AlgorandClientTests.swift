import Foundation
import XCTest

@testable import AlgorandAlgod
@testable import AlgorandHTTP
@testable import AlgorandIndexer
@testable import AlgorandProtocol

// These tests run against the module generated from the specs in sources/; see
// TestSwiftBuild in swift_test.go.

final class RuntimeTests: XCTestCase {
    func testSHA512_256() {
        let hex = SHA512_256.hash(Data("abc".utf8)).map { String(format: "%02x", $0) }.joined()
        XCTAssertEqual(hex, "53048e2681941ef99b2e29b76b4c7dabe4c2d0c634fc6d46e0e2f13107e7af23")
    }

    func testZeroAddress() throws {
        let zero = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ"
        XCTAssertEqual(Address.zero.description, zero)
        XCTAssertEqual(try Address(zero), .zero)
        XCTAssertThrowsError(try Address("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKA"))
    }

    func testJSONKeepsLargeIntegers() throws {
        let v = try WireValue(json: Data(#"{"a": 18446744073709551615, "b": -9223372036854775808, "c": 1.5, "d": "é😀"}"#.utf8))
        XCTAssertEqual(v["a"], .uint(UInt64.max))
        XCTAssertEqual(v["b"], .int(Int64.min))
        XCTAssertEqual(v["c"], .float(1.5))
        XCTAssertEqual(v["d"], .string("é😀"))
        XCTAssertEqual(try WireValue(json: v.json()), v)
    }

    func testMsgpackRoundTrip() throws {
        let v = WireValue.map([
            WireEntry(key: .string("b"), value: .array([.uint(0), .uint(200), .uint(70000), .uint(UInt64.max), .int(-1), .int(-200), .int(Int64.min)])),
            WireEntry(key: .string("a"), value: .bytes(Data([1, 2, 3]))),
            WireEntry(key: .uint(7), value: .binaryString(Data([0xff, 0xfe]))),
            WireEntry(key: .string("c"), value: .null),
            WireEntry(key: .string("d"), value: .float(2.5)),
            WireEntry(key: .string("e"), value: .bool(true)),
        ])
        let decoded = try WireValue(msgpack: v.msgpack())
        guard case .map(let entries) = decoded else { return XCTFail("not a map") }
        // Canonical order: integer keys, then strings by their bytes.
        XCTAssertEqual(entries.map(\.key), [.uint(7), .string("a"), .string("b"), .string("c"), .string("d"), .string("e")])
        XCTAssertEqual(Set(entries), Set({ if case .map(let e) = v { return e } else { return [] } }()))
    }
}

final class CanonicalModelTests: XCTestCase {
    let sender = try! Address(publicKey: Data(repeating: 1, count: 32))
    let receiver = try! Address(publicKey: Data(repeating: 2, count: 32))

    func testZeroFieldsAreOmitted() {
        let count = Algod.AlgoCount(money: 5, rewardUnits: 0)
        XCTAssertEqual([UInt8](count.encoded(.msgpack)), [0x81, 0xa3] + Array("mon".utf8) + [0x05])
        XCTAssertEqual(String(decoding: count.encoded(.json), as: UTF8.self), #"{"mon":5}"#)
    }

    func testPaymentEncoding() throws {
        let txn = Transaction(
            amount: 5, fee: 1000, firstValid: 1, lastValid: 2, receiver: receiver, sender: sender, type: .pay)
        var expected: [UInt8] = [0x87]
        func key(_ s: String) { expected += [0xa0 | UInt8(s.utf8.count)] + Array(s.utf8) }
        key("amt"); expected += [0x05]
        key("fee"); expected += [0xcd, 0x03, 0xe8]
        key("fv"); expected += [0x01]
        key("lv"); expected += [0x02]
        key("rcv"); expected += [0xc4, 32] + [UInt8](repeating: 2, count: 32)
        key("snd"); expected += [0xc4, 32] + [UInt8](repeating: 1, count: 32)
        key("type"); expected += [0xa3] + Array("pay".utf8)
        XCTAssertEqual([UInt8](txn.encoded(.msgpack)), expected)

        let stxn = SignedTransaction(signature: Data(repeating: 9, count: 64), transaction: txn)
        XCTAssertEqual(try SignedTransaction(data: stxn.encoded(.msgpack), format: .msgpack), stxn)
        // In JSON, addresses are strings and byte arrays are base64.
        let json = try WireValue(json: stxn.encoded(.json))
        XCTAssertEqual(json["txn"]?["snd"], .string(sender.description))
        XCTAssertEqual(json["sig"], .string(Data(repeating: 9, count: 64).base64EncodedString()))
        XCTAssertEqual(try SignedTransaction(data: stxn.encoded(.json), format: .json), stxn)
    }

    func testEmbeddedStructsEncodeFlattened() throws {
        let txn = Transaction(amount: 5, receiver: receiver, sender: sender, type: .pay)
        let inBlock = SignedTransactionInBlock(
            signedTransaction: SignedTransaction(signature: Data(repeating: 9, count: 64), transaction: txn),
            applyData: ApplyData(senderRewards: 3),
            hasGenesisID: true)
        // The embedded structs' fields share the outer map, in canonical key order.
        let wire = try WireValue(msgpack: inBlock.encoded(.msgpack))
        guard case .map(let entries) = wire else { return XCTFail("not a map") }
        XCTAssertEqual(entries.map(\.key), [.string("hgi"), .string("rs"), .string("sig"), .string("txn")])
        XCTAssertEqual(try SignedTransactionInBlock(data: inBlock.encoded(.msgpack), format: .msgpack), inBlock)
        XCTAssertEqual(try SignedTransactionInBlock(data: inBlock.encoded(.json), format: .json), inBlock)
        XCTAssertTrue(SignedTransactionInBlock().isWireZero)
        XCTAssertEqual(SignedTransactionInBlock().encoded(.msgpack), Data([0x80]))
    }

    func testBlockRestoresGenesis() {
        let genesisHash = Data(repeating: 7, count: 32)
        let stripped = SignedTransactionInBlock(
            signedTransaction: SignedTransaction(transaction: Transaction(sender: sender, type: .pay)),
            applyData: ApplyData(closingAmount: 4))
        var withID = stripped
        withID.hasGenesisID = true
        var block = Block(
            blockHeader: BlockHeader(genesisID: "testnet-v1.0", genesisHash: genesisHash, currentProtocol: "future"),
            transactions: [stripped, withID])

        // From v16 on, the genesis hash is always restored, and the genesis ID when flagged.
        let decoded = block.signedTransactions
        XCTAssertEqual(decoded.map(\.signedTransaction.transaction.genesisHash), [genesisHash, genesisHash])
        XCTAssertEqual(decoded.map(\.signedTransaction.transaction.genesisID), ["", "testnet-v1.0"])
        XCTAssertEqual(decoded[0].applyData.closingAmount, 4)

        // Before v16, only a flagged genesis hash is restored.
        block.blockHeader.currentProtocol = "https://github.com/algorand/spec/tree/a26ed78ed8f834e2b9ccb6eb7d3ee9f629a6e622"
        XCTAssertEqual(stripped.signedTransaction(in: block).transaction.genesisHash, Data())
        var withHash = stripped
        withHash.hasGenesisHash = true
        XCTAssertEqual(withHash.signedTransaction(in: block).transaction.genesisHash, genesisHash)
    }

    func testAbsentFieldsDecodeAsZero() throws {
        let txn = try Transaction(data: Data(#"{"type":"pay"}"#.utf8), format: .json)
        XCTAssertEqual(txn.amount, 0)
        XCTAssertEqual(txn.sender, .zero)
        XCTAssertEqual(txn.type, .pay)
        XCTAssertEqual(try Transaction(data: Data(#"{"type":"future"}"#.utf8), format: .json).type.rawValue, "future")
    }

    func testRawBytesAndMapKeys() throws {
        // {"ld": {3: {"\xff": {"at": 1, "bs": "\xfe"}}}, "lg": ["\xfd"]} with Go strings as msgpack str.
        let delta = WireValue.map([
            WireEntry(key: .string("ld"), value: .map([
                WireEntry(key: .uint(3), value: .map([
                    WireEntry(key: .binaryString(Data([0xff])), value: .map([
                        WireEntry(key: .string("at"), value: .uint(1)),
                        WireEntry(key: .string("bs"), value: .binaryString(Data([0xfe]))),
                    ])),
                ])),
            ])),
            WireEntry(key: .string("lg"), value: .array([.binaryString(Data([0xfd]))])),
        ])
        let data = delta.msgpack()
        let decoded = try TxnEvalDelta(data: data, format: .msgpack)
        let value = try XCTUnwrap(decoded.localDeltas[3]?[ByteString(Data([0xff]))])
        XCTAssertEqual(value.action, 1)
        XCTAssertEqual(value.bytes.bytes, Data([0xfe]))
        XCTAssertEqual(decoded.logs, [ByteString(Data([0xfd]))])
        XCTAssertEqual(decoded.encoded(.msgpack), data)

        // JSON has decimal-string integer keys, and plain strings.
        let fromJSON = try TxnEvalDelta(
            data: Data(#"{"ld":{"3":{"k":{"at":2,"ui":7}}},"lg":["hi"]}"#.utf8), format: .json)
        XCTAssertEqual(fromJSON.localDeltas[3]?["k"]?.uint, 7)
        XCTAssertEqual(fromJSON.logs, ["hi"])
    }
}

final class RESTModelTests: XCTestCase {
    func testRequiredAndOptionalFields() throws {
        let json = #"""
        {"address": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ", "amount": 18446744073709551615,
         "amount-without-pending-rewards": 1, "min-balance": 100000, "pending-rewards": 0, "rewards": 0,
         "round": 10, "status": "Offline", "total-apps-opted-in": 0, "total-assets-opted-in": 0,
         "total-created-apps": 0, "total-created-assets": 0, "unknown-field": [1, 2]}
        """#
        let account = try Algod.Account(data: Data(json.utf8), format: .json)
        XCTAssertEqual(account.amount, UInt64.max)
        XCTAssertNil(account.authAddr)
        XCTAssertEqual(try Algod.Account(data: account.encoded(.json), format: .json), account)

        XCTAssertThrowsError(try Algod.Account(data: Data(#"{"address": "x"}"#.utf8), format: .json)) { error in
            XCTAssertEqual((error as? WireError)?.path.first, "Account")
        }
    }
}

/// A transport that records requests and returns a fixed response.
final class StubTransport: HTTPTransport, @unchecked Sendable {
    var requests: [HTTPRequest] = []
    let response: HTTPResponse

    init(_ response: HTTPResponse) {
        self.response = response
    }

    func send(_ request: HTTPRequest) async throws -> HTTPResponse {
        requests.append(request)
        return response
    }
}

final class ClientTests: XCTestCase {
    func testMsgpackOperation() async throws {
        let block = Block(blockHeader: BlockHeader(genesisID: "testnet-v1.0", round: 42))
        let body = WireValue.map([
            WireEntry(key: .string("block"), value: block.wire(context: WireContext(format: .msgpack))),
        ]).msgpack()
        let transport = StubTransport(HTTPResponse(status: 200, body: body))
        let client = AlgodClient(transport: transport)

        let response = try await client.getBlock(round: 42)
        XCTAssertEqual(response.block.blockHeader.round, 42)
        XCTAssertEqual(response.block.blockHeader.genesisID, "testnet-v1.0")
        XCTAssertNil(response.cert)
        XCTAssertEqual(transport.requests.first?.path, "/v2/blocks/42")
        XCTAssertEqual(transport.requests.first?.query, [URLQueryItem(name: "format", value: "msgpack")])
    }

    func testJSONOperationAndError() async throws {
        let transport = StubTransport(HTTPResponse(status: 404, body: Data(#"{"message": "no such account"}"#.utf8)))
        let client = AlgodClient(transport: transport)
        do {
            _ = try await client.accountInformation(address: .zero, exclude: [.all])
            XCTFail("expected an error")
        } catch let error as APIError {
            XCTAssertEqual(error.status, 404)
            XCTAssertEqual(error.message, "no such account")
        }
        XCTAssertEqual(transport.requests.first?.path, "/v2/accounts/\(Address.zero)")
        // Account information is JSON only: its msgpack form is a different structure.
        XCTAssertEqual(transport.requests.first?.query, [URLQueryItem(name: "exclude", value: "all")])

        _ = try? await client.getLedgerStateDeltaForTransactionGroup(id: "A B/C")
        XCTAssertEqual(transport.requests.last?.path, "/v2/deltas/txn/group/A%20B%2FC")
    }

    func testIndexerQuery() async throws {
        let transport = StubTransport(HTTPResponse(status: 200, body: Data(#"{"current-round": 5, "transactions": []}"#.utf8)))
        let client = IndexerClient(transport: transport)
        let response = try await client.searchForTransactions(notePrefix: Data([1, 2]), txType: .pay)
        XCTAssertEqual(response.currentRound, 5)
        XCTAssertEqual(transport.requests.first?.path, "/v2/transactions")
        XCTAssertEqual(transport.requests.first?.query, [
            URLQueryItem(name: "note-prefix", value: "AQI="), URLQueryItem(name: "tx-type", value: "pay"),
        ])
    }
}
