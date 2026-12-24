package swift

// protocolImpls holds the protocol methods that the generator adds to a model in the
// AlgorandProtocol module, keyed by the model's Swift type name.
var protocolImpls = map[string]string{
	"Transaction":              transactionImpl,
	"SignedTransaction":        signedTransactionImpl,
	"BlockHeader":              blockHeaderImpl,
	"Block":                    blockImpl,
	"SignedTransactionInBlock": signedTransactionInBlockImpl,
	"MultisigSignature":        multisigSignatureImpl,
	"SaltedKeySignature":       saltedKeySignatureImpl,
	"LogicSignature":           logicSignatureImpl,
}

// apiImpls holds protocol methods for models in an API module, keyed by API name and then by
// the model's Swift type name.
var apiImpls = map[string]map[string]string{
	"algod": {"Genesis": genesisImpl},
}

const transactionImpl = `
extension Transaction: AlgorandHashable {
    public static var hashId: HashId { .transaction }
}

extension Transaction {
    /// The transaction ID: the SHA-512/256 of the transaction's signing bytes.
    public func id() -> TransactionId {
        hashObj()
    }

    /// The transaction ID with the group field cleared, as group IDs commit to transactions.
    public func idWithoutGroup() -> TransactionId {
        var transaction = self
        transaction.header.group = nil
        return transaction.id()
    }

    /// The ID of an inner transaction, given its parent transaction ID and index.
    public func innerID(parent: TransactionId, index: UInt64) -> TransactionId {
        innerTransactionID(parent: parent, index: index, encoded: canonicalBytes(self))
    }

    /// Computes the group ID of transactions that do not yet belong to a group.
    public static func groupID(_ transactions: [Transaction]) throws -> TransactionId {
        guard transactions.count <= maxTxGroupSize else {
            throw ProtocolError("transaction group is too large")
        }
        var txids = [TransactionId]()
        txids.reserveCapacity(transactions.count)
        for transaction in transactions {
            if let group = transaction.header.group, group != .zero {
                throw ProtocolError("transaction already has a group")
            }
            txids.append(transaction.idWithoutGroup())
        }
        return txGroupID(txids)
    }

    /// Computes a group ID and sets it on every transaction.
    @discardableResult
    public static func assignGroup(_ transactions: inout [Transaction]) throws -> TransactionId {
        let group = try groupID(transactions)
        for i in transactions.indices {
            transactions[i].header.group = group
        }
        return group
    }

    /// Checks a transaction group's group ID and returns it.
    ///
    /// A single transaction with no group is valid and returns the zero ID.
    public static func checkGroup(_ transactions: [Transaction]) throws -> TransactionId {
        guard let first = transactions.first else {
            return .zero
        }
        guard let group = first.header.group, group != .zero else {
            if transactions.count == 1 {
                return .zero
            }
            throw ProtocolError("transaction in a multi-transaction group has no group")
        }
        var txids = [TransactionId]()
        txids.reserveCapacity(transactions.count)
        for transaction in transactions {
            let txnGroup = transaction.header.group.flatMap { $0 != .zero ? $0 : nil }
            guard txnGroup == group else {
                throw ProtocolError("transaction group values do not match")
            }
            let txid = transaction.idWithoutGroup()
            if txids.contains(txid) {
                throw ProtocolError("duplicate transaction in group")
            }
            txids.append(txid)
        }
        let computed = txGroupID(txids)
        guard computed == group else {
            throw ProtocolError("group ID does not match the transactions")
        }
        return computed
    }
}
`

const signedTransactionImpl = `
extension SignedTransaction {
    /// The address whose signature authorizes the transaction.
    public var authorizer: Address {
        authAddr ?? transaction.header.sender
    }

    /// The transaction ID.
    public func id() -> TransactionId {
        transaction.id()
    }

    /// The bytes a signature covers: "TX" followed by the canonical msgpack encoding.
    public func signingBytes() -> [UInt8] {
        transaction.signingBytes()
    }

    /// Merges the multisig signatures of two copies of the same transaction.
    public func mergeMultisig(_ other: SignedTransaction) throws -> SignedTransaction {
        guard transaction == other.transaction else {
            throw ProtocolError("multisig transactions differ")
        }
        guard authAddr == other.authAddr else {
            throw ProtocolError("multisig AuthAddr values differ")
        }
        guard case .msig(let a)? = signature, case .msig(let b)? = other.signature else {
            throw ProtocolError("both transactions must carry a multisig signature")
        }
        var out = self
        out.signature = .msig(try a.merge(b))
        return out
    }
}
`

const blockHeaderImpl = `
extension BlockHeader: AlgorandHashable {
    public static var hashId: HashId { .blockHeader }
}

extension BlockHeader {
    /// The block hash: the SHA-512/256 of "BH" followed by the canonical header encoding.
    public func hash() -> BlockHash {
        BlockHash(unchecked: hashObj().bytes)
    }

    /// The SHA-512 of "BH" followed by the canonical header encoding.
    public func hash512() -> Bytes {
        hashObjSha512()
    }

    /// Restores a signed transaction from its in-block representation.
    ///
    /// This uses the current block rules: the transaction must omit its genesis ID and hash, and
    /// the header supplies them.
    public func decodeSignedTransaction(_ inBlock: SignedTransactionInBlock) throws -> (SignedTransaction, ApplyData) {
        let withApplyData = inBlock.signedTransactionWithApplyData
        var signed = withApplyData.signedTransaction
        guard signed.transaction.header.genesisID.isEmpty else {
            throw ProtocolError("transaction genesis ID is already set")
        }
        if inBlock.hasGenesisID {
            signed.transaction.header.genesisID = genesisID
        }
        guard signed.transaction.header.genesisHash == .zero else {
            throw ProtocolError("transaction genesis hash is already set")
        }
        guard !inBlock.hasGenesisHash else {
            throw ProtocolError("has_genesis_hash is not used by the current block format")
        }
        signed.transaction.header.genesisHash = genesisHash
        return (signed, withApplyData.applyData)
    }

    /// Converts a signed transaction and apply data to their in-block representation.
    ///
    /// This uses the current block rules: a matching genesis ID is moved into the header and a
    /// matching genesis hash is cleared, as the header carries it.
    public func encodeSignedTransaction(
        _ signed: SignedTransaction,
        applyData: ApplyData
    ) throws -> SignedTransactionInBlock {
        var signed = signed
        var hasGenesisID = false
        if !signed.transaction.header.genesisID.isEmpty {
            guard signed.transaction.header.genesisID == genesisID else {
                throw ProtocolError("transaction genesis ID does not match block header")
            }
            signed.transaction.header.genesisID = ""
            hasGenesisID = true
        }
        guard signed.transaction.header.genesisHash == genesisHash else {
            throw ProtocolError("transaction genesis hash does not match block header")
        }
        signed.transaction.header.genesisHash = .zero
        return SignedTransactionInBlock(
            signedTransactionWithApplyData: SignedTransactionWithApplyData(
                signedTransaction: signed,
                applyData: applyData
            ),
            hasGenesisHash: false,
            hasGenesisID: hasGenesisID
        )
    }
}
`

const blockImpl = `
extension Block {
    /// The block hash, which is the hash of its header.
    public func hash() -> BlockHash {
        blockHeader.hash()
    }

    /// The flat payset commitment: the SHA-512/256 of "PF" followed by the canonical payset
    /// encoding.
    public func paysetCommitFlat() -> Sha512_256Digest {
        AlgorandProtocol.paysetCommitFlat(transactions)
    }

    /// The flat payset commitment of a genesis block, which encodes an empty payset differently.
    public func paysetCommitGenesis() -> Sha512_256Digest {
        AlgorandProtocol.paysetCommitGenesis(transactions)
    }
}
`

const signedTransactionInBlockImpl = `
extension SignedTransactionInBlock: AlgorandHashable {
    public static var hashId: HashId { .signedTxnInBlock }
}

extension SignedTransactionInBlock {
    /// The in-block transaction hash: the SHA-512/256 of "STIB" followed by its canonical
    /// encoding.
    public func hash() -> Sha512_256Digest {
        hashObj()
    }
}
`

const multisigSignatureImpl = `
extension MultisigSignature {
    /// Derives the multisig account address.
    public func address() throws -> Address {
        guard let v = UInt8(exactly: version) else {
            throw ProtocolError("multisig version is out of range")
        }
        guard let t = UInt8(exactly: threshold) else {
            throw ProtocolError("multisig threshold is out of range")
        }
        return try multisigAddress(version: v, threshold: t, publicKeys: subsignatures.map(\.publicKey.bytes))
    }

    /// The number of non-empty subsignatures.
    public var signatureCount: Int {
        subsignatures.filter { !$0.signature.isEmpty }.count
    }

    /// The bytes signed when this multisig delegates a logic program.
    public func delegationSigningBytes(program: [UInt8]) throws -> [UInt8] {
        multisigProgramSigningBytes(authorizer: try address(), program: program)
    }

    /// Merges two partial signatures of the same multisig account.
    public func merge(_ other: MultisigSignature) throws -> MultisigSignature {
        guard version == other.version,
              threshold == other.threshold,
              subsignatures.count == other.subsignatures.count
        else {
            throw ProtocolError("multisig parameters do not match")
        }
        var out = self
        for i in subsignatures.indices {
            let a = subsignatures[i]
            let b = other.subsignatures[i]
            guard a.publicKey == b.publicKey else {
                throw ProtocolError("multisig public keys do not match")
            }
            if b.signature.isEmpty {
                continue
            }
            if a.signature.isEmpty {
                out.subsignatures[i].signature = b.signature
            } else if a.signature != b.signature {
                throw ProtocolError("conflicting multisig subsignatures")
            }
        }
        return out
    }
}
`

const saltedKeySignatureImpl = `
extension SaltedKeySignature {
    /// Derives the account address from the scheme, salt, and public key.
    public func address() throws -> Address {
        let sigScheme = try SigScheme(scheme.bytes)
        guard let s = UInt8(exactly: salt) else {
            throw ProtocolError("address salt is out of range")
        }
        return saltedAddress(scheme: sigScheme, salt: s, publicKey: publicKey.bytes)
    }

    /// Whether this signature authorizes by evaluating a logic program (the ls scheme).
    public var isLogicSig: Bool {
        scheme.bytes == SigScheme.logicSig.bytes
    }

    /// The bytes this salted-key scheme signs when delegating a logic program.
    public func delegationSigningBytes(program: [UInt8]) throws -> [UInt8] {
        saltedKeyProgramSigningBytes(authorizer: try address(), program: program)
    }
}
`

const logicSignatureImpl = `
extension LogicSignature {
    /// The contract account address: the hash of "Program" followed by the program.
    public func programAddress() -> Address {
        logicSignatureAddress(logic.bytes)
    }

    /// The bytes signed when this LogicSig is delegated: "Program" followed by the program.
    public func programSigningBytes() -> [UInt8] {
        AlgorandProtocol.programSigningBytes(logic.bytes)
    }

    /// The bytes covered by this LogicSig's delegation signature.
    ///
    /// A single or legacy multisig delegation signs the program; an lmsig delegation signs
    /// "MsigProgram" with the delegating address; a salted-key delegation signs "PQProgram"
    /// with the delegating address.
    public func delegationSigningBytes(authorizer: Address) -> [UInt8] {
        switch delegation {
        case .lmsig:
            return multisigProgramSigningBytes(authorizer: authorizer, program: logic.bytes)
        case .saltedKeySig:
            return saltedKeyProgramSigningBytes(authorizer: authorizer, program: logic.bytes)
        default:
            return AlgorandProtocol.programSigningBytes(logic.bytes)
        }
    }
}
`

const genesisImpl = `
extension Genesis: AlgorandHashable {
    public static var hashId: HashId { .genesis }

    public func hashRep() -> [UInt8] {
        var entries = [(WireValue, WireValue)]()
        if !id.isEmpty {
            entries.append((.string("id"), .string(id)))
        }
        if !network.isEmpty {
            entries.append((.string("network"), .string(network)))
        }
        if !` + "`protocol`" + `.isEmpty {
            entries.append((.string("proto"), .string(` + "`protocol`" + `)))
        }
        if !allocations.isEmpty {
            let allocValues: [WireValue] = allocations.map { allocation in
                var state = [(WireValue, WireValue)]()
                if allocation.state.microAlgos != 0 {
                    state.append((.string("algo"), .uint(allocation.state.microAlgos)))
                }
                if allocation.state.status != 0 {
                    state.append((.string("onl"), .uint(allocation.state.status)))
                }
                if let bytes = allocation.state.selectionPK, !bytes.isEmpty {
                    state.append((.string("sel"), .bytes(bytes.bytes)))
                }
                if let bytes = allocation.state.stateProofPK, !bytes.isEmpty {
                    state.append((.string("stprf"), .bytes(bytes.bytes)))
                }
                if let bytes = allocation.state.votePK, !bytes.isEmpty {
                    state.append((.string("vote"), .bytes(bytes.bytes)))
                }
                if let value = allocation.state.voteFirstValid, value != 0 {
                    state.append((.string("voteFst"), .uint(value)))
                }
                if let value = allocation.state.voteLastValid, value != 0 {
                    state.append((.string("voteLst"), .uint(value)))
                }
                if let value = allocation.state.voteKeyDilution, value != 0 {
                    state.append((.string("voteKD"), .uint(value)))
                }
                return .map([
                    (.string("addr"), .string(allocation.address.description)),
                    (.string("comment"), .string(allocation.comment)),
                    (.string("state"), .map(state)),
                ])
            }
            entries.append((.string("alloc"), .array(allocValues)))
        }
        if !rewardsPool.isEmpty {
            entries.append((.string("rwd"), .string(rewardsPool)))
        }
        if !feeSink.isEmpty {
            entries.append((.string("fees"), .string(feeSink)))
        }
        if timestamp != 0 {
            entries.append((.string("timestamp"), .integer(timestamp)))
        }
        if let comment, !comment.isEmpty {
            entries.append((.string("comment"), .string(comment)))
        }
        if devmode == true {
            entries.append((.string("devmode"), .bool(true)))
        }
        return prefixedBytes(.genesis, WireValue.map(entries).encode(format: .msgpack))
    }
}

extension Genesis {
    /// The genesis hash: the SHA-512/256 of "GE" followed by the canonical genesis encoding.
    public func hash() -> Sha512_256Digest {
        hashObj()
    }
}
`
