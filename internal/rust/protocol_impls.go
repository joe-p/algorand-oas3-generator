package rust

// protocolImpls holds the protocol methods that the generator adds to a model in the protocol
// crate, keyed by the model's Rust type name.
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

// apiImpls holds protocol methods for models in an API crate, keyed by API name and then by the
// model's Rust type name. Only the algod crate's Genesis is a protocol structure rather than a
// REST API model.
var apiImpls = map[string]map[string]string{
	"algod": {"Genesis": genesisImpl},
}

const transactionImpl = `
impl Hashable for Transaction {
    const HASH_ID: HashId = HashId::Transaction;
}

impl Transaction {
    /// The transaction ID: the SHA-512/256 of the transaction's signing bytes.
    pub fn id(&self) -> TransactionId {
        <Self as Hashable>::hash_obj(self)
    }

    /// The transaction ID with the group field cleared, as group IDs commit to transactions.
    pub fn id_without_group(&self) -> TransactionId {
        let mut transaction = self.clone();
        transaction.header.group = None;
        transaction.id()
    }

    /// The ID of an inner transaction, given its parent transaction ID and index.
    pub fn inner_id(&self, parent: TransactionId, index: u64) -> TransactionId {
        inner_transaction_id(parent, index, &canonical_bytes(self))
    }

    /// The bytes a signature covers: "TX" followed by the canonical msgpack encoding.
    pub fn signing_bytes(&self) -> Vec<u8> {
        <Self as Hashable>::signing_bytes(self)
    }

    /// Computes the group ID of transactions that do not yet belong to a group.
    ///
    /// # Errors
    ///
    /// Fails if the group is larger than 16 transactions or a transaction already has a group.
    pub fn group_id(transactions: &[Transaction]) -> Result<TransactionId, ProtocolError> {
        if transactions.len() > MAX_TX_GROUP_SIZE {
            return Err(ProtocolError::new("transaction group is too large"));
        }
        let mut txids = Vec::with_capacity(transactions.len());
        for transaction in transactions {
            if transaction
                .header
                .group
                .is_some_and(|group| group != TransactionId::ZERO)
            {
                return Err(ProtocolError::new("transaction already has a group"));
            }
            txids.push(transaction.id_without_group());
        }
        Ok(tx_group_id(&txids))
    }

    /// Computes a group ID and sets it on every transaction.
    ///
    /// # Errors
    ///
    /// Fails as group_id does.
    pub fn assign_group(transactions: &mut [Transaction]) -> Result<TransactionId, ProtocolError> {
        let group = Self::group_id(transactions)?;
        for transaction in transactions {
            transaction.header.group = Some(group);
        }
        Ok(group)
    }

    /// Checks a transaction group's group ID and returns it.
    ///
    /// A single transaction with no group is valid and returns the zero ID.
    ///
    /// # Errors
    ///
    /// Fails if the group is empty in a multi-transaction group, the transactions carry
    /// inconsistent group IDs, a transaction is duplicated, or the group ID does not match.
    pub fn check_group(transactions: &[Transaction]) -> Result<TransactionId, ProtocolError> {
        let Some(first) = transactions.first() else {
            return Ok(TransactionId::ZERO);
        };
        let Some(group) = first
            .header
            .group
            .filter(|group| *group != TransactionId::ZERO)
        else {
            if transactions.len() == 1 {
                return Ok(TransactionId::ZERO);
            }
            return Err(ProtocolError::new(
                "transaction in a multi-transaction group has no group",
            ));
        };
        let mut txids = Vec::with_capacity(transactions.len());
        for transaction in transactions {
            let transaction_group = transaction
                .header
                .group
                .filter(|group| *group != TransactionId::ZERO);
            if transaction_group != Some(group) {
                return Err(ProtocolError::new("transaction group values do not match"));
            }
            let txid = transaction.id_without_group();
            if txids.contains(&txid) {
                return Err(ProtocolError::new("duplicate transaction in group"));
            }
            txids.push(txid);
        }
        let computed = tx_group_id(&txids);
        if computed != group {
            return Err(ProtocolError::new(
                "group ID does not match the transactions",
            ));
        }
        Ok(computed)
    }
}
`

const signedTransactionImpl = `
impl SignedTransaction {
    /// The address whose signature authorizes the transaction.
    pub fn authorizer(&self) -> Address {
        self.auth_addr.unwrap_or(self.transaction.header.sender)
    }

    /// The transaction ID.
    pub fn id(&self) -> TransactionId {
        self.transaction.id()
    }

    /// The bytes a signature covers: "TX" followed by the canonical msgpack encoding.
    pub fn signing_bytes(&self) -> Vec<u8> {
        self.transaction.signing_bytes()
    }

    /// Merges the multisig signatures of two copies of the same transaction.
    ///
    /// # Errors
    ///
    /// Fails if the transactions or AuthAddr values differ, either lacks a multisig signature,
    /// the multisig parameters differ, or two signatures conflict.
    pub fn merge_multisig(&self, other: &Self) -> Result<Self, ProtocolError> {
        if self.transaction != other.transaction {
            return Err(ProtocolError::new("multisig transactions differ"));
        }
        if self.auth_addr != other.auth_addr {
            return Err(ProtocolError::new("multisig AuthAddr values differ"));
        }
        let merged = match (&self.signature, &other.signature) {
            (Some(Signature::Msig(a)), Some(Signature::Msig(b))) => Signature::Msig(a.merge(b)?),
            _ => {
                return Err(ProtocolError::new(
                    "both transactions must carry a multisig signature",
                ))
            }
        };
        let mut out = self.clone();
        out.signature = Some(merged);
        Ok(out)
    }
}
`

const blockHeaderImpl = `
impl Hashable for BlockHeader {
    const HASH_ID: HashId = HashId::BlockHeader;
}

impl BlockHeader {
    /// The block hash: the SHA-512/256 of "BH" followed by the canonical header encoding.
    pub fn hash(&self) -> BlockHash {
        BlockHash(<Self as Hashable>::hash_obj(self).0)
    }

    /// The SHA-512 of "BH" followed by the canonical header encoding.
    pub fn hash_512(&self) -> Bytes {
        <Self as Hashable>::hash_obj_sha512(self)
    }

    /// Restores a signed transaction from its in-block representation.
    ///
    /// This uses the current block rules: the transaction must omit its genesis ID and hash, and
    /// the header supplies them.
    ///
    /// # Errors
    ///
    /// Fails if the in-block transaction carries a genesis ID or hash or sets has_genesis_hash.
    pub fn decode_signed_transaction(
        &self,
        in_block: &SignedTransactionInBlock,
    ) -> Result<(SignedTransaction, ApplyData), ProtocolError> {
        let with_apply_data = &in_block.signed_transaction_with_apply_data;
        let mut signed = with_apply_data.signed_transaction.clone();
        if !signed.transaction.header.genesis_id.is_empty() {
            return Err(ProtocolError::new("transaction genesis ID is already set"));
        }
        if in_block.has_genesis_id {
            signed.transaction.header.genesis_id = self.genesis_id.clone();
        }
        if signed.transaction.header.genesis_hash != TransactionId::ZERO {
            return Err(ProtocolError::new("transaction genesis hash is already set"));
        }
        if in_block.has_genesis_hash {
            return Err(ProtocolError::new(
                "has_genesis_hash is not used by the current block format",
            ));
        }
        signed.transaction.header.genesis_hash = self.genesis_hash;
        Ok((signed, with_apply_data.apply_data.clone()))
    }

    /// Converts a signed transaction and apply data to their in-block representation.
    ///
    /// This uses the current block rules: a matching genesis ID is moved into the header and a
    /// matching genesis hash is cleared, as the header carries it.
    ///
    /// # Errors
    ///
    /// Fails if the transaction's genesis ID or hash does not match the header.
    pub fn encode_signed_transaction(
        &self,
        signed: &SignedTransaction,
        apply_data: &ApplyData,
    ) -> Result<SignedTransactionInBlock, ProtocolError> {
        let mut signed = signed.clone();
        let mut has_genesis_id = false;
        if !signed.transaction.header.genesis_id.is_empty() {
            if signed.transaction.header.genesis_id != self.genesis_id {
                return Err(ProtocolError::new(
                    "transaction genesis ID does not match block header",
                ));
            }
            signed.transaction.header.genesis_id.clear();
            has_genesis_id = true;
        }
        if signed.transaction.header.genesis_hash != self.genesis_hash {
            return Err(ProtocolError::new(
                "transaction genesis hash does not match block header",
            ));
        }
        signed.transaction.header.genesis_hash = TransactionId::ZERO;
        Ok(SignedTransactionInBlock {
            signed_transaction_with_apply_data: SignedTransactionWithApplyData {
                signed_transaction: signed,
                apply_data: apply_data.clone(),
            },
            has_genesis_hash: false,
            has_genesis_id,
        })
    }
}
`

const blockImpl = `
impl Block {
    /// The block hash, which is the hash of its header.
    pub fn hash(&self) -> BlockHash {
        self.block_header.hash()
    }

    /// The flat payset commitment: the SHA-512/256 of "PF" followed by the canonical payset
    /// encoding.
    pub fn payset_commit_flat(&self) -> Sha512_256Digest {
        payset_commit_flat(&self.transactions)
    }

    /// The flat payset commitment of a genesis block, which encodes an empty payset differently.
    pub fn payset_commit_genesis(&self) -> Sha512_256Digest {
        payset_commit_genesis(&self.transactions)
    }
}
`

const signedTransactionInBlockImpl = `
impl Hashable for SignedTransactionInBlock {
    const HASH_ID: HashId = HashId::SignedTxnInBlock;
}

impl SignedTransactionInBlock {
    /// The in-block transaction hash: the SHA-512/256 of "STIB" followed by its canonical
    /// encoding.
    pub fn hash(&self) -> Sha512_256Digest {
        <Self as Hashable>::hash_obj(self)
    }
}
`

const multisigSignatureImpl = `
impl MultisigSignature {
    /// Derives the multisig account address.
    ///
    /// # Errors
    ///
    /// Fails if the parameters are invalid or a public key is not 32 bytes.
    pub fn address(&self) -> Result<Address, ProtocolError> {
        let version = u8::try_from(self.version)
            .map_err(|_| ProtocolError::new("multisig version is out of range"))?;
        let threshold = u8::try_from(self.threshold)
            .map_err(|_| ProtocolError::new("multisig threshold is out of range"))?;
        let public_keys: Vec<&[u8]> = self
            .subsignatures
            .iter()
            .map(|subsig| subsig.public_key.as_ref())
            .collect();
        multisig_address(version, threshold, &public_keys)
    }

    /// The number of non-empty subsignatures.
    pub fn signature_count(&self) -> usize {
        self.subsignatures
            .iter()
            .filter(|subsig| !subsig.signature.is_empty())
            .count()
    }

    /// The bytes signed when this multisig delegates a logic program.
    ///
    /// # Errors
    ///
    /// Fails if the multisig address cannot be derived.
    pub fn delegation_signing_bytes(&self, program: &[u8]) -> Result<Vec<u8>, ProtocolError> {
        Ok(multisig_program_signing_bytes(self.address()?, program))
    }

    /// Merges two partial signatures of the same multisig account.
    ///
    /// # Errors
    ///
    /// Fails if the parameters or public keys differ, or two subsignatures conflict.
    pub fn merge(&self, other: &Self) -> Result<Self, ProtocolError> {
        if self.version != other.version
            || self.threshold != other.threshold
            || self.subsignatures.len() != other.subsignatures.len()
        {
            return Err(ProtocolError::new("multisig parameters do not match"));
        }
        let mut out = self.clone();
        for (i, (a, b)) in self
            .subsignatures
            .iter()
            .zip(&other.subsignatures)
            .enumerate()
        {
            if a.public_key != b.public_key {
                return Err(ProtocolError::new("multisig public keys do not match"));
            }
            if b.signature.is_empty() {
                continue;
            }
            if a.signature.is_empty() {
                out.subsignatures[i].signature = b.signature.clone();
            } else if a.signature != b.signature {
                return Err(ProtocolError::new("conflicting multisig subsignatures"));
            }
        }
        Ok(out)
    }
}
`

const saltedKeySignatureImpl = `
impl SaltedKeySignature {
    /// Derives the account address from the scheme, salt, and public key.
    ///
    /// # Errors
    ///
    /// Fails if the scheme is not 2 bytes or the salt is out of range.
    pub fn address(&self) -> Result<Address, ProtocolError> {
        let scheme: [u8; 2] = self.scheme.as_ref().try_into().map_err(|_| {
            ProtocolError::new("signature scheme must be 2 bytes")
        })?;
        let salt = u8::try_from(self.salt)
            .map_err(|_| ProtocolError::new("address salt is out of range"))?;
        Ok(salted_address(SigScheme(scheme), salt, &self.public_key))
    }

    /// Whether this signature authorizes by evaluating a logic program (the ls scheme).
    pub fn is_logic_sig(&self) -> bool {
        self.scheme.as_ref() == &SigScheme::LOGIC_SIG.as_bytes()[..]
    }

    /// The bytes this salted-key scheme signs when delegating a logic program.
    ///
    /// # Errors
    ///
    /// Fails if the salted address cannot be derived.
    pub fn delegation_signing_bytes(&self, program: &[u8]) -> Result<Vec<u8>, ProtocolError> {
        Ok(salted_key_program_signing_bytes(self.address()?, program))
    }
}
`

const logicSignatureImpl = `
impl LogicSignature {
    /// The contract account address: the hash of "Program" followed by the program.
    pub fn program_address(&self) -> Address {
        logic_signature_address(&self.logic)
    }

    /// The bytes signed when this LogicSig is delegated: "Program" followed by the program.
    pub fn program_signing_bytes(&self) -> Vec<u8> {
        program_signing_bytes(&self.logic)
    }

    /// The bytes covered by this LogicSig's delegation signature.
    ///
    /// A single or legacy multisig delegation signs the program; an lmsig delegation signs
    /// "MsigProgram" with the delegating address; a salted-key delegation signs "PQProgram"
    /// with the delegating address.
    pub fn delegation_signing_bytes(&self, authorizer: Address) -> Vec<u8> {
        match &self.delegation {
            Some(Delegation::Lmsig(_)) => multisig_program_signing_bytes(authorizer, &self.logic),
            Some(Delegation::SaltedKeySig(_)) => {
                salted_key_program_signing_bytes(authorizer, &self.logic)
            }
            _ => program_signing_bytes(&self.logic),
        }
    }
}
`

const genesisImpl = `
impl Hashable for Genesis {
    const HASH_ID: HashId = HashId::Genesis;

    fn hash_rep(&self) -> Vec<u8> {
        let mut entries = Vec::new();
        if !self.id.is_empty() {
            entries.push((
                WireValue::String("id".to_string()),
                WireValue::String(self.id.clone()),
            ));
        }
        if !self.network.is_empty() {
            entries.push((
                WireValue::String("network".to_string()),
                WireValue::String(self.network.clone()),
            ));
        }
        if !self.protocol.is_empty() {
            entries.push((
                WireValue::String("proto".to_string()),
                WireValue::String(self.protocol.clone()),
            ));
        }
        if !self.allocations.is_empty() {
            let allocations = self
                .allocations
                .iter()
                .map(|allocation| {
                    let mut state = Vec::new();
                    if allocation.state.micro_algos != 0 {
                        state.push((
                            WireValue::String("algo".to_string()),
                            WireValue::Uint(allocation.state.micro_algos),
                        ));
                    }
                    if allocation.state.status != 0 {
                        state.push((
                            WireValue::String("onl".to_string()),
                            WireValue::Uint(allocation.state.status),
                        ));
                    }
                    if let Some(bytes) = &allocation.state.selection_pk {
                        if !bytes.is_empty() {
                            state.push((
                                WireValue::String("sel".to_string()),
                                WireValue::Bytes(bytes.0.clone()),
                            ));
                        }
                    }
                    if let Some(bytes) = &allocation.state.state_proof_pk {
                        if !bytes.is_empty() {
                            state.push((
                                WireValue::String("stprf".to_string()),
                                WireValue::Bytes(bytes.0.clone()),
                            ));
                        }
                    }
                    if let Some(bytes) = &allocation.state.vote_pk {
                        if !bytes.is_empty() {
                            state.push((
                                WireValue::String("vote".to_string()),
                                WireValue::Bytes(bytes.0.clone()),
                            ));
                        }
                    }
                    if let Some(value) = allocation.state.vote_first_valid {
                        if value != 0 {
                            state.push((
                                WireValue::String("voteFst".to_string()),
                                WireValue::Uint(value),
                            ));
                        }
                    }
                    if let Some(value) = allocation.state.vote_last_valid {
                        if value != 0 {
                            state.push((
                                WireValue::String("voteLst".to_string()),
                                WireValue::Uint(value),
                            ));
                        }
                    }
                    if let Some(value) = allocation.state.vote_key_dilution {
                        if value != 0 {
                            state.push((
                                WireValue::String("voteKD".to_string()),
                                WireValue::Uint(value),
                            ));
                        }
                    }
                    let mut fields = Vec::new();
                    fields.push((
                        WireValue::String("addr".to_string()),
                        WireValue::String(allocation.address.to_string()),
                    ));
                    fields.push((
                        WireValue::String("comment".to_string()),
                        WireValue::String(allocation.comment.clone()),
                    ));
                    fields.push((WireValue::String("state".to_string()), WireValue::Map(state)));
                    WireValue::Map(fields)
                })
                .collect();
            entries.push((
                WireValue::String("alloc".to_string()),
                WireValue::Array(allocations),
            ));
        }
        if !self.rewards_pool.is_empty() {
            entries.push((
                WireValue::String("rwd".to_string()),
                WireValue::String(self.rewards_pool.clone()),
            ));
        }
        if !self.fee_sink.is_empty() {
            entries.push((
                WireValue::String("fees".to_string()),
                WireValue::String(self.fee_sink.clone()),
            ));
        }
        if self.timestamp != 0 {
            entries.push((
                WireValue::String("timestamp".to_string()),
                WireValue::integer(self.timestamp),
            ));
        }
        if let Some(comment) = &self.comment {
            if !comment.is_empty() {
                entries.push((
                    WireValue::String("comment".to_string()),
                    WireValue::String(comment.clone()),
                ));
            }
        }
        if self.devmode == Some(true) {
            entries.push((
                WireValue::String("devmode".to_string()),
                WireValue::Bool(true),
            ));
        }
        prefixed_bytes(
            HashId::Genesis,
            &WireValue::Map(entries).encode(WireFormat::Msgpack),
        )
    }
}

impl Genesis {
    /// The genesis hash: the SHA-512/256 of "GE" followed by the canonical genesis encoding.
    pub fn hash(&self) -> Sha512_256Digest {
        <Self as Hashable>::hash_obj(self)
    }
}
`
