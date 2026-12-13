import Foundation

// A block stores each transaction without the genesis ID and hash that it shares with the
// block. This restores them, as go-algorand's BlockHeader.DecodeSignedTxn does, so that the
// transaction is the one that was signed: its ID and signatures depend on both fields.

extension Block {
    /// The block's transactions as they were signed, with their apply data.
    public var decodedTransactions: [SignedTransactionWithApplyData] {
        transactions.map { $0.decoded(in: self) }
    }

    /// The consensus versions before v16, which did not require a transaction to name its
    /// genesis hash. From v16 on, a block omits the hash of every transaction without setting
    /// `hasGenesisHash`.
    static let versionsWithoutRequiredGenesisHash: Set<String> = [
        "v7", "v8", "v9", "v10", "v11", "v12",
        "https://github.com/algorand/spec/tree/0c8a9dc44d7368cc266d5407b79fb3311f4fc795",
        "https://github.com/algorand/spec/tree/2526b6ae062b4fe5e163e06e41e1d9b9219135a9",
        "https://github.com/algorand/spec/tree/a26ed78ed8f834e2b9ccb6eb7d3ee9f629a6e622",
    ]
}

extension SignedTransactionInBlock {
    /// The transaction as it was signed, with the genesis ID and hash that `block` holds for it
    /// restored, and its apply data.
    public func decoded(in block: Block) -> SignedTransactionWithApplyData {
        var signed = signedTransaction
        if hasGenesisID {
            signed.transaction.genesisID = block.genesisID
        }
        if hasGenesisHash || !Block.versionsWithoutRequiredGenesisHash.contains(block.currentProtocol) {
            signed.transaction.genesisHash = block.genesisHash
        }
        return SignedTransactionWithApplyData(signedTransaction: signed, applyData: applyData)
    }
}
