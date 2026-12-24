// These tests run against the Swift package generated from the specs in sources/; see
// TestSwiftBuild in swift_test.go.

// AlgorandAlgod re-exports AlgorandProtocol and AlgorandHTTP, so one import is sufficient.
import AlgorandAlgod
import Testing

private func decodeJSON(_ data: [UInt8]) throws -> WireValue {
    try WireValue.decode(data, format: .json)
}

private func decodeMsgpack(_ data: [UInt8]) throws -> WireValue {
    try WireValue.decode(data, format: .msgpack)
}

private func base64Encode(_ data: [UInt8]) -> String {
    let ctx = WireContext(format: .json)
    guard case .string(let s) = Bytes(data).toWire(context: ctx) else {
        fatalError("Bytes did not encode as string")
    }
    return s
}

private func base64Decode(_ s: String) -> [UInt8]? {
    let ctx = WireContext(format: .json)
    return (try? Bytes.fromWire(.string(s), context: ctx))?.bytes
}

private func hex(_ bytes: [UInt8]) -> String {
    let digits = Array("0123456789abcdef")
    var out = ""
    out.reserveCapacity(bytes.count * 2)
    for b in bytes {
        out.append(digits[Int(b >> 4)])
        out.append(digits[Int(b & 0x0f)])
    }
    return out
}

private func hexDecode(_ s: String) -> [UInt8] {
    let chars = Array(s.utf8)
    var out = [UInt8]()
    out.reserveCapacity(chars.count / 2)
    var i = 0
    while i < chars.count {
        let hi = UInt8(String(decoding: chars[i..<(i + 2)], as: UTF8.self), radix: 16)!
        out.append(hi)
        i += 2
    }
    return out
}

private func address(_ byte: UInt8) -> Address {
    try! Address([UInt8](repeating: byte, count: 32))
}

private func digest(_ first: UInt8) -> Sha512_256Digest {
    try! Sha512_256Digest((0..<32).map { first &+ UInt8($0) })
}

// MARK: - Runtime Tests

@Suite("Runtime")
struct RuntimeTests {
    @Test func sha512_256Abc() {
        #expect(
            hex(Sha512_256Digest.hash(Array("abc".utf8)).bytes)
                == "53048e2681941ef99b2e29b76b4c7dabe4c2d0c634fc6d46e0e2f13107e7af23"
        )
    }

    @Test func zeroAddress() throws {
        let zero = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ"
        #expect(Address.zero.description == zero)
        #expect(try Address(zero) == .zero)
        #expect(throws: ParseError.self) {
            _ = try Address("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKA")
        }
    }

    @Test func base64() {
        for data: [UInt8] in [
            [], Array("f".utf8), Array("fo".utf8), Array("foo".utf8),
            Array("foob".utf8), Array("fooba".utf8), Array("foobar".utf8),
        ] {
            #expect(base64Decode(base64Encode(data)) == data)
        }
        #expect(base64Encode(Array("foobar".utf8)) == "Zm9vYmFy")
        #expect(base64Encode(Array("fo".utf8)) == "Zm8=")
        #expect(base64Decode("Zm9v!") == nil)
    }

    @Test func jsonKeepsLargeIntegers() throws {
        let raw = Array(#"{"a": 18446744073709551615, "b": -9223372036854775808, "c": 1.5, "d": "é😀😀"}"#.utf8)
        let v = try decodeJSON(raw)
        #expect(v.get("a") == .uint(UInt64.max))
        #expect(v.get("b") == .int(Int64.min))
        #expect(v.get("c") == .float(1.5))
        #expect(v.get("d") == .string("é😀😀"))
        #expect(try decodeJSON(v.encode(format: .json)) == v)

        let ctx = WireContext(format: .json)
        #expect(try UInt64.fromWire(.float(3.0), context: ctx) == 3)
        #expect(throws: WireError.self) {
            _ = try UInt64.fromWire(.float(18446744073709551616.0), context: ctx)
        }
        #expect(throws: WireError.self) {
            _ = try UInt8.fromWire(.uint(256), context: ctx)
        }
    }

    @Test func msgpackRoundTrip() throws {
        let v = WireValue.map([
            (
                .string("b"),
                .array([
                    .uint(0),
                    .uint(200),
                    .uint(70000),
                    .uint(UInt64.max),
                    .int(-1),
                    .int(-200),
                    .int(Int64.min),
                ])
            ),
            (.string("a"), .bytes([1, 2, 3])),
            (.uint(7), .binaryString([0xff, 0xfe])),
            (.string("c"), .null),
            (.string("d"), .float(2.5)),
            (.string("e"), .bool(true)),
        ])
        guard case .map(let entries) = try decodeMsgpack(v.encode(format: .msgpack)) else {
            Issue.record("not a map")
            return
        }
        let keys = entries.map(\.0)
        #expect(keys == [.uint(7), .string("a"), .string("b"), .string("c"), .string("d"), .string("e")])
        guard case .map(let original) = v else { return }
        let sortedOrig = original.sorted { $0.0 < $1.0 }
        let sortedDec = entries.sorted { $0.0 < $1.0 }
        #expect(sortedDec.count == sortedOrig.count)
        for (a, b) in zip(sortedDec, sortedOrig) {
            #expect(a.0 == b.0)
            #expect(a.1 == b.1)
        }
    }
}

// MARK: - Canonical Model Tests

@Suite("CanonicalModels")
struct CanonicalModelTests {
    @Test func zeroFieldsAreOmitted() {
        let count = AlgoCount(money: 5, rewardUnits: 0)
        let expected: [UInt8] = [0x81, 0xa3] + Array("mon".utf8) + [0x05]
        #expect(count.encode(format: .msgpack) == expected)
        #expect(count.encode(format: .json) == Array(#"{"mon":5}"#.utf8))
    }

    @Test func paymentEncoding() throws {
        let txn = AlgorandProtocol.Transaction(
            header: TransactionHeader(
                fee: 1000,
                firstValid: 1,
                lastValid: 2,
                sender: address(1)
            ),
            fields: .payment(PaymentTxnFields(amount: 5, receiver: address(2)))
        )
        var expected: [UInt8] = [0x87]
        func addKey(_ s: String, _ value: [UInt8]) {
            expected.append(0xa0 | UInt8(s.utf8.count))
            expected.append(contentsOf: s.utf8)
            expected.append(contentsOf: value)
        }
        addKey("amt", [0x05])
        addKey("fee", [0xcd, 0x03, 0xe8])
        addKey("fv", [0x01])
        addKey("lv", [0x02])
        addKey("rcv", [0xc4, 32] + [UInt8](repeating: 2, count: 32))
        addKey("snd", [0xc4, 32] + [UInt8](repeating: 1, count: 32))
        addKey("type", [0xa3] + Array("pay".utf8))
        #expect(txn.encode(format: .msgpack) == expected)

        let stxn = SignedTransaction(
            signature: .sig(Bytes([UInt8](repeating: 9, count: 64))),
            transaction: txn
        )
        #expect(try SignedTransaction.decode(stxn.encode(format: .msgpack), format: .msgpack) == stxn)
        let json = try decodeJSON(stxn.encode(format: .json))
        #expect(json.get("txn")?.get("snd") == .string(address(1).description))
        #expect(json.get("sig") == .string(base64Encode([UInt8](repeating: 9, count: 64))))
        #expect(try SignedTransaction.decode(stxn.encode(format: .json), format: .json) == stxn)
    }

    @Test func embeddedStructsEncodeFlattened() throws {
        let txn = AlgorandProtocol.Transaction(
            header: TransactionHeader(sender: address(1)),
            fields: .payment(PaymentTxnFields(amount: 5, receiver: address(2)))
        )
        let inBlock = SignedTransactionInBlock(
            signedTransactionWithApplyData: SignedTransactionWithApplyData(
                signedTransaction: SignedTransaction(
                    signature: .sig(Bytes([UInt8](repeating: 9, count: 64))),
                    transaction: txn
                ),
                applyData: ApplyData(senderRewards: 3)
            ),
            hasGenesisID: true
        )
        guard case .map(let entries) = try decodeMsgpack(inBlock.encode(format: .msgpack)) else {
            Issue.record("not a map")
            return
        }
        #expect(entries.map(\.0) == [.string("hgi"), .string("rs"), .string("sig"), .string("txn")])
        for format in [WireFormat.msgpack, .json] {
            #expect(try SignedTransactionInBlock.decode(inBlock.encode(format: format), format: format) == inBlock)
        }
        #expect(SignedTransactionInBlock().isWireZero)
        #expect(SignedTransactionInBlock().encode(format: .msgpack) == [0x80])
    }

    @Test func signedTransactionHasAtMostOneSignature() throws {
        let txn = AlgorandProtocol.Transaction(
            header: TransactionHeader(sender: address(1)),
            fields: .payment(PaymentTxnFields())
        )
        let msig = MultisigSignature(threshold: 1, version: 1)
        let stxn = SignedTransaction(signature: .msig(msig), transaction: txn)
        #expect(stxn.signature?.sigType == .msig)

        guard case .map(var entries) = try decodeMsgpack(stxn.encode(format: .msgpack)) else {
            Issue.record("not a map")
            return
        }
        #expect(entries.map(\.0) == [.string("msig"), .string("txn")])
        for format in [WireFormat.msgpack, .json] {
            #expect(try SignedTransaction.decode(stxn.encode(format: format), format: format) == stxn)
        }

        entries.append((.string("sig"), .bytes([UInt8](repeating: 9, count: 64))))
        do {
            _ = try SignedTransaction.decode(WireValue.map(entries).encode(format: .msgpack), format: .msgpack)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path == ["SignedTransaction", "msig"])
        }

        let unsigned = try SignedTransaction.decode(Array(#"{"sig":"","txn":{"type":"stpf"}}"#.utf8), format: .json)
        #expect(unsigned.signature == nil)
        #expect(unsigned.encode(format: .json) == Array(#"{"txn":{"type":"stpf"}}"#.utf8))
    }

    @Test func accessEntriesReferenceAtMostOneResource() throws {
        let holding = Resource.holding(HoldingRef(address: 1, asset: 2))
        #expect(holding.resourceRefType == .holding)
        let access = [
            ResourceRef(resource: .address(address(3))),
            ResourceRef(resource: .asset(7)),
            ResourceRef(resource: holding),
            ResourceRef(),
        ]
        let txn = AlgorandProtocol.Transaction(
            fields: .applicationCall(ApplicationCallTxnFields(access: access))
        )
        for format in [WireFormat.msgpack, .json] {
            #expect(try AlgorandProtocol.Transaction.decode(txn.encode(format: format), format: format) == txn)
        }
        let json = try decodeJSON(txn.encode(format: .json))
        guard case .array(let entries)? = json.get("al") else {
            Issue.record("no access list")
            return
        }
        #expect(entries[1] == .map([(.string("s"), .integer(7))]))

        do {
            _ = try ResourceRef.decode(Array(#"{"p":1,"s":2}"#.utf8), format: .json)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path == ["ResourceRef", "p"])
        }
    }

    @Test func logicSignaturesHaveAtMostOneDelegation() throws {
        let contract = LogicSignature(logic: Bytes([1, 32, 1, 1, 34]))
        let msig = MultisigSignature(threshold: 1, version: 1)
        var delegated = contract
        delegated.delegation = .lmsig(msig)
        #expect(delegated.delegation?.logicSigDelegationType == .lmsig)

        for lsig in [contract, delegated] {
            for format in [WireFormat.msgpack, .json] {
                #expect(try LogicSignature.decode(lsig.encode(format: format), format: format) == lsig)
            }
        }
        guard case .map(let entries) = try decodeMsgpack(delegated.encode(format: .msgpack)) else {
            Issue.record("not a map")
            return
        }
        #expect(entries.map(\.0) == [.string("l"), .string("lmsig")])

        do {
            _ = try LogicSignature.decode(Array(#"{"l":"AQ==","sig":"CQ==","pqsig":{"slt":1}}"#.utf8), format: .json)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path == ["LogicSignature", "pqsig"])
        }
    }

    @Test func valueDeltasAreTaggedByAction() throws {
        for (delta, json) in [
            (ValueDelta.setBytes("v"), #"{"at":1,"bs":"v"}"#),
            (ValueDelta.setUint(7), #"{"at":2,"ui":7}"#),
            (ValueDelta.setUint(0), #"{"at":2}"#),
            (ValueDelta.delete, #"{"at":3}"#),
        ] {
            #expect(delta.encode(format: .json) == Array(json.utf8))
            #expect(try ValueDelta.decode(Array(json.utf8), format: .json) == delta)
            #expect(try ValueDelta.decode(delta.encode(format: .msgpack), format: .msgpack) == delta)
            #expect(!delta.isWireZero)
        }
        #expect(ValueDelta.delete.deltaAction == .delete)

        // Open enum invariants
        #expect(TransactionType(rawValue: "pay") == .payment)
        let futureType = TransactionType(rawValue: "future")
        if case .unknown(let v) = futureType {
            #expect(v.rawValue == "future")
        } else {
            Issue.record("expected unknown")
        }
        #expect(futureType.rawValue == "future")
        #expect(UnknownValue<TransactionType>("pay") == nil)
        let unknownVal = try #require(UnknownValue<TransactionType>("future"))
        #expect(TransactionType.unknown(unknownVal) == futureType)
        #expect(UnknownValue<OnCompletion>(5) == nil)
        #expect(TransactionType.wireZero.rawValue == "")
        #expect(TransactionType.payment.rawValue == "pay")
        #expect(OnCompletion(rawValue: 5) == .deleteApplication)
        #expect(OnCompletion.deleteApplication.rawValue == 5)
        #expect(OnCompletion.optIn.rawValue == 1)
        #expect(OnCompletion.wireZero == .noOp)
        #expect(DeltaAction.wireZero == DeltaAction(rawValue: 0))

        let future = try ValueDelta.decode(Array(#"{"at":9,"bs":"x","new":[1]}"#.utf8), format: .json)
        guard case .unknown(let action, let raw) = future else {
            Issue.record("not unknown")
            return
        }
        #expect(action == DeltaAction(rawValue: 9))
        #expect(raw.get("bs") == .string("x"))
        #expect(future.encode(format: .json) == Array(#"{"at":9,"bs":"x","new":[1]}"#.utf8))
        #expect(ValueDelta.wireZero.isWireZero)
        #expect(try ValueDelta.decode(Array("{}".utf8), format: .json) == .wireZero)

        do {
            _ = try ValueDelta.decode(Array(#"{"at":3,"ui":1}"#.utf8), format: .json)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path == ["ValueDelta", "ui"])
        }
    }

    @Test func transactionFieldsAreTaggedByType() throws {
        let txn = AlgorandProtocol.Transaction(
            header: TransactionHeader(fee: 1000, sender: address(1)),
            fields: .assetTransfer(AssetTransferTxnFields(assetAmount: 3, xferAsset: 9))
        )
        guard case .map(let entries) = try decodeMsgpack(txn.encode(format: .msgpack)) else {
            Issue.record("not a map")
            return
        }
        #expect(entries.map(\.0) == [.string("aamt"), .string("fee"), .string("snd"), .string("type"), .string("xaid")])
        for format in [WireFormat.msgpack, .json] {
            #expect(try AlgorandProtocol.Transaction.decode(txn.encode(format: format), format: format) == txn)
        }
        #expect(txn.fields.transactionType == .assetTransfer)

        let hb = AlgorandProtocol.Transaction(
            fields: .heartbeat(HeartbeatTxnFields(address: address(4)))
        )
        let json = try decodeJSON(hb.encode(format: .json))
        #expect(json.get("hb")?.get("a") == .string(address(4).description))
        #expect(try AlgorandProtocol.Transaction.decode(hb.encode(format: .json), format: .json) == hb)

        do {
            _ = try AlgorandProtocol.Transaction.decode(Array(#"{"type":"pay","amt":1,"votefst":5}"#.utf8), format: .json)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path == ["Transaction"])
            #expect(e.message.contains("KeyregTxnFields"))
        }

        do {
            _ = try AlgorandProtocol.Transaction.decode(Array(#"{"type":"pay","hb":{"sd":"AQ=="}}"#.utf8), format: .json)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path == ["Transaction", "hb"])
        }

        let future = WireValue.map([
            (.string("amt"), .uint(1)),
            (.string("fee"), .uint(1000)),
            (.string("newfld"), .bytes([7, 7, 7])),
            (.string("snd"), .bytes([UInt8](repeating: 1, count: 32))),
            (.string("type"), .string("future")),
        ]).encode(format: .msgpack)
        let decoded = try AlgorandProtocol.Transaction.decode(future, format: .msgpack)
        #expect(decoded.header.fee == 1000)
        #expect(decoded.header.sender == address(1))
        guard case .unknown(let txnType, let raw) = decoded.fields else {
            Issue.record("not unknown")
            return
        }
        #expect(txnType.rawValue == "future")
        #expect(raw == .map([(.string("amt"), .uint(1)), (.string("newfld"), .bytes([7, 7, 7]))]))
        #expect(decoded.encode(format: .msgpack) == future)
        #expect(AlgorandProtocol.Transaction().isWireZero)
    }

    @Test func absentFieldsDecodeAsZero() throws {
        let txn = try AlgorandProtocol.Transaction.decode(Array(#"{"type":"pay"}"#.utf8), format: .json)
        #expect(txn.fields == .payment(PaymentTxnFields()))
        #expect(txn.header.sender == .zero)
        #expect(txn.fields.transactionType == .payment)
        let future = try AlgorandProtocol.Transaction.decode(Array(#"{"type":"future"}"#.utf8), format: .json)
        #expect(future.fields.transactionType.rawValue == "future")
    }

    @Test func rawBytesAndMapKeys() throws {
        let delta = WireValue.map([
            (
                .string("ld"),
                .map([
                    (
                        .uint(3),
                        .map([
                            (
                                .binaryString([0xff]),
                                .map([
                                    (.string("at"), .uint(1)),
                                    (.string("bs"), .binaryString([0xfe])),
                                ])
                            )
                        ])
                    )
                ])
            ),
            (.string("lg"), .array([.binaryString([0xfd])])),
        ])
        let data = delta.encode(format: .msgpack)
        let decoded = try TxnEvalDelta.decode(data, format: .msgpack)
        #expect(decoded.localDeltas[3]?[ByteString([0xff])] == .setBytes(ByteString([0xfe])))
        #expect(decoded.logs == [ByteString([0xfd])])
        #expect(decoded.encode(format: .msgpack) == data)

        let fromJSON = try TxnEvalDelta.decode(
            Array(#"{"ld":{"3":{"k":{"at":2,"ui":7}}},"lg":["hi"]}"#.utf8),
            format: .json
        )
        #expect(fromJSON.localDeltas[3]?["k"] == .setUint(7))
        #expect(fromJSON.logs == ["hi"])
    }
}

// MARK: - Canonical Vectors (from go-algorand)

@Suite("CanonicalVectors")
struct CanonicalVectorTests {
    private func hash(_ prefix: String, _ data: [UInt8]) -> Sha512_256Digest {
        Sha512_256Digest.hash(Array(prefix.utf8) + data)
    }

    private func transactionID(_ txn: AlgorandProtocol.Transaction) -> String {
        hash("TX", txn.encode(format: .msgpack)).description
    }

    private func payment() -> AlgorandProtocol.Transaction {
        AlgorandProtocol.Transaction(
            header: TransactionHeader(
                fee: 1000,
                firstValid: 100,
                genesisID: "testnet-v1.0",
                genesisHash: digest(7),
                lastValid: 1100,
                note: Bytes(Array("hello".utf8)),
                sender: address(1)
            ),
            fields: .payment(PaymentTxnFields(amount: 5000, receiver: address(2)))
        )
    }

    private func appCall() -> AlgorandProtocol.Transaction {
        AlgorandProtocol.Transaction(
            header: TransactionHeader(
                fee: 2000,
                firstValid: 100,
                genesisHash: digest(7),
                lastValid: 1100,
                sender: address(3)
            ),
            fields: .applicationCall(ApplicationCallTxnFields(
                applicationArgs: [Bytes(Array("arg".utf8))],
                applicationID: 1234
            ))
        )
    }

    @Test func digestForms() throws {
        let id = try Sha512_256Digest("XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA")
        #expect(id.description == "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA")
        #expect(try Sha512_256Digest.decode(id.encode(format: .msgpack), format: .msgpack) == id)
        #expect(try decodeJSON(id.encode(format: .json)) == .string(base64Encode(id.bytes)))
        #expect(throws: ParseError.self) {
            _ = try Sha512_256Digest("XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZL")
        }
        #expect(throws: ParseError.self) {
            _ = try Sha512_256Digest([UInt8](repeating: 0, count: 31))
        }
        let decoded = try AlgorandProtocol.Transaction.decode(payment().encode(format: .msgpack), format: .msgpack)
        #expect(decoded.header.group == nil)
    }

    @Test func zeroIsNone() throws {
        var txn = payment()
        let plain = txn.encode(format: .msgpack)
        txn.header.group = .zero
        txn.header.rekeyTo = .zero
        txn.header.lease = .zero
        #expect(txn.encode(format: .msgpack) == plain)
        #expect(try AlgorandProtocol.Transaction.decode(plain, format: .msgpack) == payment())

        guard case .map(var entries) = try decodeMsgpack(plain) else {
            Issue.record("not a map")
            return
        }
        entries.append((.string("rekey"), .bytes([UInt8](repeating: 0, count: 32))))
        let decoded = try AlgorandProtocol.Transaction.decode(WireValue.map(entries).encode(format: .msgpack), format: .msgpack)
        #expect(decoded.header.rekeyTo == nil)

        var leased = payment()
        leased.header.lease = try Bytes32([UInt8](repeating: 7, count: 32))
        leased.header.rekeyTo = address(9)
        for format in [WireFormat.json, .msgpack] {
            #expect(try AlgorandProtocol.Transaction.decode(leased.encode(format: format), format: format) == leased)
        }
        let short = WireValue.map([(.string("lx"), .bytes([UInt8](repeating: 7, count: 31)))])
        #expect(throws: WireError.self) {
            _ = try TransactionHeader.decode(short.encode(format: .msgpack), format: .msgpack)
        }
    }

    @Test func transactionEncoding() {
        let signed = Array("TX".utf8) + payment().encode(format: .msgpack)
        #expect(
            base64Encode(signed)
                == "VFiKo2FtdM0TiKNmZWXNA+iiZnZko2dlbqx0ZXN0bmV0LXYxLjCiZ2jEIAcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmomx2zQRMpG5vdGXEBWhlbGxvo3JjdsQgAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgKjc25kxCABAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAaR0eXBlo3BheQ=="
        )
        #expect(transactionID(payment()) == "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA")
        #expect(transactionID(appCall()) == "VIG7ILRDBZNQ7UN2LOVY5TDFFV3DAZZJ52U5THGSWSU34VLQ2A7Q")
    }

    @Test func groupedTransactionEncoding() throws {
        let group = try Sha512_256Digest(try #require(base64Decode("AGq2N6pWeHvs+e+xD34eNIl2j84//1c8LYbSSb/4TvM=")))
        var grouped = [payment(), appCall()]
        #expect(try AlgorandProtocol.Transaction.groupID(grouped) == group)
        #expect(try AlgorandProtocol.Transaction.assignGroup(&grouped) == group)
        #expect(try AlgorandProtocol.Transaction.checkGroup(grouped) == group)
        #expect(grouped[0].header.group == group)
        let ids = grouped.map(transactionID)
        #expect(ids == [
            "Y7P2RMRZFYSVLVTNFOUMIE4DNQCMDTSUL3BSUDJM3VD5LCJZMREA",
            "32MORVWLMYAMJCU2VSHKFY3JUCABHCFQJVBHLQXVMA4XUGQGCJBA",
        ])
        #expect(grouped[0].signingBytes() == Array("TX".utf8) + grouped[0].encode(format: .msgpack))
        #expect(grouped[0].id().description == ids[0])
    }

    private static let blockBase64 =
        "3gAYomJpCqRlYXJuAaJmY80LuKRmZWVzxCAGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBqRmcmFjA6NnZW6sdGVz"
        + "dG5ldC12MS4womdoxCAHCAkKCwwNDg8QERITFBUWFxgZGhscHR4fICEiIyQlJqpwYXJ0dXBkYWJzkcQgCAgICAgICAgICAgI"
        + "CAgICAgICAgICAgICAgICAgICAiicHDNBdykcHJldsQgAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISKncHJldjUx"
        + "MsRAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAKVwcm90"
        + "b9lZaHR0cHM6Ly9naXRodWIuY29tL2FsZ29yYW5kZm91bmRhdGlvbi9zcGVjcy90cmVlLzIzNmRjYzE4YzljNTA3ZDc5NDgx"
        + "M2FiNzY4ZTQ2N2VhNDJkMWI0ZDmjcHJwxCAFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBaRyYXRlAqNybmQqpnJ3"
        + "Y2Fscs4AB6Ego3J3ZMQgBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwekc2VlZMQgCQoLDA0ODxAREhMUFRYXGBka"
        + "GxwdHh8gISIjJCUmJyijc3B0gQCDoW7NAQChdAehdsQDAQIDonRjzQPoonRzzmVT8QCjdHhuxCAEBQYHCAkKCwwNDg8QERIT"
        + "FBUWFxgZGhscHR4fICEiI6Z0eG4yNTbEIAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyAhIiMkpHR4bnOSg6NoZ2nDo3Np"
        + "Z8RAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAKN0eG6J"
        + "o2FtdM0TiKNmZWXNA+iiZnZko2dycMQgAGq2N6pWeHvs+e+xD34eNIl2j84//1c8LYbSSb/4TvOibHbNBEykbm90ZcQFaGVs"
        + "bG+jcmN2xCACAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAqNzbmTEIAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEB"
        + "AQEBAQEBpHR5cGWjcGF5g6JkdIGjaXR4koGjdHhuhqNhbXQBomZ2ZKJsds0ETKNyY3bEIAMDAwMDAwMDAwMDAwMDAwMDAwMD"
        + "AwMDAwMDAwMDAwMDo3NuZMQgRQ4jQybqi6n0LLXyUR/cn7ICU608yWidhte5yyu9fn+kdHlwZaNwYXmComR0gaNpdHiRgaN0"
        + "eG6FomZ2ZKJsds0ETKNyY3bEIAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEo3NuZMQg3usuJVv8nreOGHrvY/2M"
        + "kFGqFFN83ZgC+OknQyk/xI+kdHlwZaNwYXmjdHhuhaRhcGlkY6JmdmSibHbNBEyjc25kxCBFDiNDJuqLqfQstfJRH9yfsgJT"
        + "rTzJaJ2G17nLK71+f6R0eXBlpGFwcGyjc2lnxEACAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
        + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAo3R4boikYXBhYZHEA2FyZ6RhcGlkzQTSo2ZlZc0H0KJmdmSjZ3JwxCAAarY3qlZ4e+z5"
        + "77EPfh40iXaPzj//VzwthtJJv/hO86Jsds0ETKNzbmTEIAMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDpHR5cGWk"
        + "YXBwbA=="

    @Test func block() throws {
        let data = try #require(base64Decode(Self.blockBase64))
        let block = try Block.decode(data, format: .msgpack)
        #expect(block.encode(format: .msgpack) == data)
        let headerHash = hash("BH", block.blockHeader.encode(format: .msgpack))
        let expectedBlockHash = try BlockHash(headerHash.bytes)
        #expect(expectedBlockHash.description == "blk-FM5OYOMOPIKNBL4K7H2RQDARIQ3WRWEIA3O6UUZZROQF2MWG3H4Q")
        #expect(block.blockHeader.genesisHash == digest(7))
        #expect(block.hash() == expectedBlockHash)
        #expect(block.blockHeader.hash() == expectedBlockHash)
        #expect(
            hex(block.blockHeader.hash512().bytes)
                == "30711b74e39658741495e71fb0a5f7445fc4f7bfd98e900b59e0c522e3ba9c94c15fa699bd95d38ce80e96390ec7263d458b2d0dddf27f7463875d44cae146b1"
        )
        #expect(block.transactions[0].hash().description == "XBF6ZZXL2SYK4ELN5ZNZRORMBEUSXRFSCBY6UG2IYLJKJIYSGQXQ")
        #expect(block.paysetCommitFlat().description == "J34DQM3YAKSP74AOTX6UR7NBTSDM7XG5OQLHRSWSCGCV42U3OHXQ")
        let (signed, applyData) = try block.blockHeader.decodeSignedTransaction(block.transactions[0])
        let encoded = try block.blockHeader.encodeSignedTransaction(signed, applyData: applyData)
        #expect(encoded == block.transactions[0])
    }
}

// MARK: - REST Models & Enums

@Suite("Models")
struct ModelTests {
    @Test func onCompletion() throws {
        var call = ApplicationCallTxnFields(onCompletion: .optIn, applicationID: 7)
        func wire(_ c: ApplicationCallTxnFields) throws -> WireValue {
            let txn = AlgorandProtocol.Transaction(fields: .applicationCall(c))
            return try decodeMsgpack(txn.encode(format: .msgpack))
        }
        #expect(try wire(call).get("apan") == .uint(1))
        #expect(try ApplicationCallTxnFields.decode(call.encode(format: .msgpack), format: .msgpack) == call)
        call.onCompletion = .noOp
        #expect(try wire(call).get("apan") == nil)

        let future = try AlgorandProtocol.Transaction.decode(Array(#"{"apan":9,"type":"appl"}"#.utf8), format: .json)
        guard case .applicationCall(let fields) = future.fields else {
            Issue.record("not an application call")
            return
        }
        #expect(fields.onCompletion == OnCompletion(rawValue: 9))
        #expect(fields.onCompletion.rawValue == 9)
        #expect(fields.onCompletion.description == "9")
        #expect(OnCompletion.deleteApplication.description == "DeleteApplication")
    }

    @Test func restModelBase64FieldsDecodeToBytes() throws {
        let response = CompileResponse(hash: "", result: Bytes([1, 2, 3]), sourcemap: nil)
        let json = Array(#"{"hash":"","result":"AQID"}"#.utf8)
        #expect(try CompileResponse.decode(json, format: .json) == response)
        #expect(try CompileResponse.decode(response.encode(format: .json), format: .json) == response)

        let state = try TealValue.decode(Array(#"{"bytes":"AQID","type":1,"uint":0}"#.utf8), format: .json)
        #expect(state.bytes == Bytes([1, 2, 3]))
        let delta = try EvalDelta.decode(Array(#"{"action":1,"bytes":"BAUG"}"#.utf8), format: .json)
        #expect(delta.bytes == Bytes([4, 5, 6]))
    }

    @Test func restModelRequiredAndOptionalFields() throws {
        let json = Array(#"""
        {"address": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ", "amount": 18446744073709551615,
         "amount-without-pending-rewards": 1, "min-balance": 100000, "pending-rewards": 0, "rewards": 0,
         "round": 10, "status": "Offline", "total-apps-opted-in": 0, "total-assets-opted-in": 0,
         "total-created-apps": 0, "total-created-assets": 0, "unknown-field": [1, 2]}
        """#.utf8)
        let account = try Account.decode(json, format: .json)
        #expect(account.amount == UInt64.max)
        #expect(account.authAddr == nil)
        #expect(try Account.decode(account.encode(format: .json), format: .json) == account)

        do {
            _ = try Account.decode(Array(#"{"address": "x"}"#.utf8), format: .json)
            Issue.record("expected error")
        } catch let e as WireError {
            #expect(e.path.first == "Account")
        }
    }
}

// MARK: - Client Tests

private actor StubTransport: HTTPTransport {
    private var requests: [HTTPRequest] = []
    private let response: HTTPResponse

    init(status: Int, body: [UInt8]) {
        self.response = HTTPResponse(status: status, headers: [], body: body)
    }

    func send(_ request: HTTPRequest) async throws -> HTTPResponse {
        requests.append(request)
        return response
    }

    func last() -> HTTPRequest {
        requests.last!
    }
}

@Suite("Clients")
struct ClientTests {
    @Test func msgpackOperation() async throws {
        let block = Block(
            blockHeader: BlockHeader(genesisID: "testnet-v1.0", round: 42)
        )
        let body = WireValue.map([
            (.string("block"), block.toWire(context: WireContext(format: .msgpack)))
        ]).encode(format: .msgpack)
        let transport = StubTransport(status: 200, body: body)
        let client = AlgodClient(transport: transport)

        let response = try await client.block(round: 42)
        #expect(response.block.blockHeader.round == 42)
        #expect(response.block.blockHeader.genesisID == "testnet-v1.0")
        #expect(response.cert == nil)
        let last = await transport.last()
        #expect(last.path == "/v2/blocks/42")
        #expect(last.query.count == 1 && last.query[0] == ("format", "msgpack"))
    }

    @Test func jsonOperationAndError() async throws {
        let transport = StubTransport(status: 404, body: Array(#"{"message": "no such account"}"#.utf8))
        let client = AlgodClient(transport: transport)
        let params = AccountInformationParams(exclude: [.all])
        do {
            _ = try await client.accountInformation(address: .zero, params: params)
            Issue.record("expected API error")
        } catch ClientError.api(let e) {
            #expect(e.status == 404)
            #expect(e.message == "no such account")
        }
        var last = await transport.last()
        #expect(last.path == "/v2/accounts/\(Address.zero)")
        #expect(last.query.count == 1 && last.query[0] == ("exclude", "all"))

        let id = try Sha512_256Digest("XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA")
        _ = try? await client.ledgerStateDeltaForTransactionGroup(id: id)
        last = await transport.last()
        #expect(last.path == "/v2/deltas/txn/group/XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA")

        _ = try? await client.pendingTransactionInformation(txid: id)
        last = await transport.last()
        #expect(last.path == "/v2/transactions/pending/\(id)")
    }

    @Test func compileResponseIsDecoded() async throws {
        let transport = StubTransport(status: 200, body: Array(#"{"hash":"abc","result":"AQID"}"#.utf8))
        let client = AlgodClient(transport: transport)
        let response = try await client.tealCompile(source: Array("#pragma version 8".utf8))
        #expect(response.result == Bytes([1, 2, 3]))
        let last = await transport.last()
        #expect(last.path == "/v2/teal/compile")
    }

    @Test func rawBody() async throws {
        let transport = StubTransport(status: 200, body: Array(#"{"txId": "abc"}"#.utf8))
        let client = AlgodClient(transport: transport)
        let response = try await client.rawTransaction(rawtxn: [1, 2, 3])
        #expect(response.txId == "abc")
        let last = await transport.last()
        #expect(last.method == .post)
        #expect(last.body == [1, 2, 3])
        #expect(last.headers.count == 1 && last.headers[0] == ("Content-Type", "application/x-binary"))
    }

    @Test func urlAndPathEncoding() {
        let request = HTTPRequest(
            path: "/v2/applications/1/box/\(pathComponent("a/b c"))",
            query: [("name", "b64:A+/="), ("x y", "1")]
        )
        #expect(
            request.url(baseURL: "http://localhost:4001/")
                == "http://localhost:4001/v2/applications/1/box/a%2Fb%20c?name=b64%3AA%2B%2F%3D&x%20y=1"
        )
    }
}

// MARK: - Protocol Runtime & Model Helper Tests

@Suite("Protocol")
struct ProtocolTests {
    @Test func hashIDsAndSigningPreimages() {
        #expect(HashId.transaction.rawValue == "TX")
        #expect(HashId.signedTxnInBlock.rawValue == "STIB")
        #expect(HashId.postQuantumDelegatedProgram.rawValue == "PQProgram")
        #expect(HashId.programData.rawValue == "ProgData")
        #expect(HashId.allCases.count == 48)
        #expect(messageSigningBytes(Array("hello".utf8)) == Array("MXhello".utf8))
        #expect(programSigningBytes([1, 2]) == Array("Program".utf8) + [1, 2])
        #expect(
            multisigProgramSigningBytes(authorizer: address(1), program: [3])
                == Array("MsigProgram".utf8) + [UInt8](repeating: 1, count: 32) + [3]
        )
        #expect(
            saltedKeyProgramSigningBytes(authorizer: address(2), program: [4])
                == Array("PQProgram".utf8) + [UInt8](repeating: 2, count: 32) + [4]
        )
        #expect(
            tealSignData([5], contractAddress: address(3))
                == Array("ProgData".utf8) + [UInt8](repeating: 3, count: 32) + [5]
        )
        #expect(
            logicSignatureAddress([0x02, 0x81, 0x01]).description
                == "SD6A2TRYEWVFHIQH6LV4QIVUBQGCUWGBD4ZT3NZ6QFQAHTJ4YONDPBJSZA"
        )
    }

    @Test func derivedAddresses() throws {
        #expect(appAddress(1).description == "WCS6TVPJRBSARHLN2326LRU5BYVJZUKI2VJ53CAWKYYHDE455ZGKANWMGM")
        #expect(appAddress(1234).description == "IUHCGQZG5KF2T5BMWXZFCH64T6ZAEU5NHTEWRHMG2644WK55PZ7Z34FAKM")
        #expect(stateProofSender().description == "XM6FEYVJ2XDU2IBH4OT6VZGW75YM63CM4TC6AV6BD3JZXFJUIICYTVB5EU")
        #expect(
            try multisigAddress(version: 1, threshold: 1, publicKeys: [
                [UInt8](repeating: 1, count: 32),
                [UInt8](repeating: 2, count: 32),
            ]).description == "CLZXBRSY2KVHSQ4TRXRQBEZWPTTWLJ2LQIQZHDY27YIHBXQOON6CC4O7F4"
        )
        #expect(
            try multisigAddress(version: 1, threshold: 2, publicKeys: [
                [UInt8](repeating: 10, count: 32),
                [UInt8](repeating: 11, count: 32),
                [UInt8](repeating: 12, count: 32),
            ]).description == "GYQBV3HQDFT7AMHJZR6Y7ZNU2KXPPZY3XS7V4HSRF3L5MC6JWZPX4PE26Y"
        )
        #expect(throws: ProtocolError.self) {
            _ = try multisigAddress(version: 2, threshold: 1, publicKeys: [[UInt8](repeating: 1, count: 32)])
        }
        #expect(throws: ProtocolError.self) {
            _ = try multisigAddress(version: 1, threshold: 2, publicKeys: [[UInt8](repeating: 1, count: 32)])
        }
        #expect(throws: ProtocolError.self) {
            _ = try multisigAddress(version: 1, threshold: 40, publicKeys: [[UInt8](repeating: 1, count: 32)])
        }
    }

    @Test func edwards25519PointPredicate() {
        for (encoded, valid) in [
            ("5866666666666666666666666666666666666666666666666666666666666666", true),
            ("0100000000000000000000000000000000000000000000000000000000000000", true),
            ("0100000000000000000000000000000000000000000000000000000000000080", true),
            ("edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f", true),
            ("efffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f", false),
        ] {
            #expect(isEdwards25519Point(hexDecode(encoded)) == valid)
        }
        #expect(!isEdwards25519Point([]))
        #expect(!isEdwards25519Point([UInt8](repeating: 0, count: 31)))
    }

    @Test func saltedAddressesAndCanonicalSalt() throws {
        let program: [UInt8] = [0x02, 0x81, 0x01]
        #expect(
            saltedAddress(scheme: .logicSig, salt: 1, publicKey: program).description
                == "7YFBCWMMRGDBDM6VRV7YSK4TNOJK46BJHT26DKBOQALMSW6LC4PT2JVDRQ"
        )
        #expect(
            saltedAddress(scheme: .logicSig, salt: 0, publicKey: [0x02, 0x81, 0x00]).description
                == "ZTVEN2GVT6W3DYVZT5KO4PSY7AXRSFGUIKLH4YD4KGZTFYKBP2RWDRXDIQ"
        )
        let (salt, addr) = try canonicalAddressSalt(scheme: .logicSig, publicKey: program)
        #expect(salt == 1)
        #expect(addr.description == "7YFBCWMMRGDBDM6VRV7YSK4TNOJK46BJHT26DKBOQALMSW6LC4PT2JVDRQ")
        #expect(addr.isOffEd25519Curve)
        #expect(!saltedAddress(scheme: .logicSig, salt: 0, publicKey: program).isOffEd25519Curve)
        #expect(SigScheme.falcon1024.publicKeySize == 1793)
        #expect(SigScheme.falcon1024.maxSignatureSize == 1423)
        #expect(SigScheme.falcon512.publicKeySize == 897)
        #expect(SigScheme.falcon512.maxSignatureSize == 713)
    }

    @Test func transactionInnerID() throws {
        let parent = try Sha512_256Digest((0..<32).map { UInt8($0) })
        #expect(
            AlgorandProtocol.Transaction().innerID(parent: parent, index: 3).description
                == "CANC6TKQ43O2HY57BUCUMHKAN75Y5CEM65ELB5ZXU225KTX6DMPA"
        )
        #expect(
            AlgorandProtocol.Transaction().id().description
                == "JIR76ZOIIUNN3VXM5QFNR7X2LOGYBBM3JQHGCNP5NC72KLEJSMPA"
        )
        #expect(
            AlgorandProtocol.Transaction().idWithoutGroup().description
                == AlgorandProtocol.Transaction().id().description
        )
    }

    @Test func emptyPaysetCommitments() {
        #expect(
            paysetCommitFlat([SignedTransactionInBlock]()).description
                == "WRS2VL2OQ5LPWBYLNBCZV3MEQ4DACSRDES6IUKHGOWYQERJRWC5A"
        )
        #expect(
            paysetCommitGenesis([SignedTransactionInBlock]()).description
                == "E54GFMNS2LISPG5VUGOQ3B2RR7TRKAHRE24LUM3HOW6TJGQ6PNZQ"
        )
    }

    @Test func genesisHash() throws {
        var a1 = [UInt8](repeating: 0, count: 32)
        var a2 = [UInt8](repeating: 0, count: 32)
        a1[0] = 1
        a2[0] = 2
        let addr1 = try Address(a1)
        let addr2 = try Address(a2)
        let genesis = Genesis(
            allocations: [
                GenesisAllocation(
                    address: addr1,
                    comment: "c",
                    state: GenesisAccountData(microAlgos: 5, status: 2)
                )
            ],
            feeSink: addr1.description,
            id: "v1.0",
            network: "testnet",
            protocol: "vX",
            rewardsPool: addr2.description,
            timestamp: 123
        )
        #expect(genesis.hash().description == "4NOADS5JIXWQYAMMB3RF2QBPOMKFWZXFXDLJZEYBVVOE2JX2JO4Q")
        #expect(Genesis().hash().description == "6MPPY6S5D3SO6ZZTPHNHLFNWTLB64FXYZST5D6CLZ35FECKYGYWA")
        let emptyFields = Genesis(comment: "", devmode: false)
        #expect(emptyFields.hash() == Genesis().hash())
    }

    @Test func multisigAndSaltedKeyMethods() throws {
        let msig = MultisigSignature(
            subsignatures: [
                MultisigSubsig(
                    publicKey: Bytes([UInt8](repeating: 1, count: 32)),
                    signature: Bytes([UInt8](repeating: 9, count: 64))
                ),
                MultisigSubsig(
                    publicKey: Bytes([UInt8](repeating: 2, count: 32)),
                    signature: Bytes()
                ),
            ],
            threshold: 1,
            version: 1
        )
        #expect(try msig.address().description == "CLZXBRSY2KVHSQ4TRXRQBEZWPTTWLJ2LQIQZHDY27YIHBXQOON6CC4O7F4")
        #expect(msig.signatureCount == 1)
        var other = msig
        other.subsignatures[0].signature = Bytes()
        other.subsignatures[1].signature = Bytes([UInt8](repeating: 8, count: 64))
        let merged = try msig.merge(other)
        #expect(merged.signatureCount == 2)
        #expect(merged.subsignatures[0].signature == Bytes([UInt8](repeating: 9, count: 64)))
        #expect(merged.subsignatures[1].signature == Bytes([UInt8](repeating: 8, count: 64)))

        let program = Bytes([0x02, 0x81, 0x01])
        let lsig = LogicSignature(logic: program)
        #expect(lsig.programAddress().description == "SD6A2TRYEWVFHIQH6LV4QIVUBQGCUWGBD4ZT3NZ6QFQAHTJ4YONDPBJSZA")
        #expect(lsig.programSigningBytes() == programSigningBytes(program.bytes))

        let salted = SaltedKeySignature(
            publicKey: program,
            scheme: Bytes(SigScheme.logicSig.bytes),
            signature: Bytes(),
            salt: 1
        )
        #expect(try salted.address().description == "7YFBCWMMRGDBDM6VRV7YSK4TNOJK46BJHT26DKBOQALMSW6LC4PT2JVDRQ")
        #expect(salted.isLogicSig)
    }

    @Test func signedTransactionAuthorizerAndMultisigMerge() throws {
        let txn = AlgorandProtocol.Transaction(header: TransactionHeader(sender: address(1)))
        let unsigned = SignedTransaction(transaction: txn)
        #expect(unsigned.authorizer == address(1))
        var rekeyed = unsigned
        rekeyed.authAddr = address(9)
        #expect(rekeyed.authorizer == address(9))
        #expect(unsigned.id() == txn.id())
        #expect(unsigned.signingBytes() == txn.signingBytes())

        let msigA = MultisigSignature(
            subsignatures: [
                MultisigSubsig(
                    publicKey: Bytes([UInt8](repeating: 1, count: 32)),
                    signature: Bytes([UInt8](repeating: 9, count: 64))
                ),
                MultisigSubsig(
                    publicKey: Bytes([UInt8](repeating: 2, count: 32)),
                    signature: Bytes()
                ),
            ],
            threshold: 1,
            version: 1
        )
        var msigB = msigA
        msigB.subsignatures[0].signature = Bytes()
        msigB.subsignatures[1].signature = Bytes([UInt8](repeating: 8, count: 64))
        let a = SignedTransaction(signature: .msig(msigA), authAddr: nil, transaction: txn)
        let b = SignedTransaction(signature: .msig(msigB), authAddr: nil, transaction: txn)
        let merged = try a.mergeMultisig(b)
        guard case .msig(let msig)? = merged.signature else {
            Issue.record("not multisig")
            return
        }
        #expect(msig.signatureCount == 2)
    }
}
