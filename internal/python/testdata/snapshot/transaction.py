# coding: utf-8


import pprint


class Transaction(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "application_transaction": "TransactionApplication",
        "asset_config_transaction": "TransactionAssetConfig",
        "asset_freeze_transaction": "TransactionAssetFreeze",
        "asset_transfer_transaction": "TransactionAssetTransfer",
        "auth_addr": "str",
        "close_rewards": "int",
        "closing_amount": "int",
        "confirmed_round": "int",
        "created_application_index": "int",
        "created_asset_index": "int",
        "fee": "int",
        "first_valid": "int",
        "genesis_hash": "str",
        "genesis_id": "str",
        "global_state_delta": "list[EvalDeltaKeyValue]",
        "group": "str",
        "heartbeat_transaction": "TransactionHeartbeat",
        "id": "str",
        "inner_txns": "list[Transaction]",
        "intra_round_offset": "int",
        "keyreg_transaction": "TransactionKeyreg",
        "last_valid": "int",
        "lease": "str",
        "local_state_delta": "list[AccountStateDelta]",
        "logs": "list[str]",
        "note": "str",
        "payment_transaction": "TransactionPayment",
        "receiver_rewards": "int",
        "rekey_to": "str",
        "round_time": "int",
        "sender": "str",
        "sender_rewards": "int",
        "signature": "TransactionSignature",
        "state_proof_transaction": "TransactionStateProof",
        "tx_type": "str",
    }

    attribute_map = {
        "application_transaction": "application-transaction",
        "asset_config_transaction": "asset-config-transaction",
        "asset_freeze_transaction": "asset-freeze-transaction",
        "asset_transfer_transaction": "asset-transfer-transaction",
        "auth_addr": "auth-addr",
        "close_rewards": "close-rewards",
        "closing_amount": "closing-amount",
        "confirmed_round": "confirmed-round",
        "created_application_index": "created-application-index",
        "created_asset_index": "created-asset-index",
        "fee": "fee",
        "first_valid": "first-valid",
        "genesis_hash": "genesis-hash",
        "genesis_id": "genesis-id",
        "global_state_delta": "global-state-delta",
        "group": "group",
        "heartbeat_transaction": "heartbeat-transaction",
        "id": "id",
        "inner_txns": "inner-txns",
        "intra_round_offset": "intra-round-offset",
        "keyreg_transaction": "keyreg-transaction",
        "last_valid": "last-valid",
        "lease": "lease",
        "local_state_delta": "local-state-delta",
        "logs": "logs",
        "note": "note",
        "payment_transaction": "payment-transaction",
        "receiver_rewards": "receiver-rewards",
        "rekey_to": "rekey-to",
        "round_time": "round-time",
        "sender": "sender",
        "sender_rewards": "sender-rewards",
        "signature": "signature",
        "state_proof_transaction": "state-proof-transaction",
        "tx_type": "tx-type",
    }

    def __init__(
        self,
        *,
        application_transaction=None,
        asset_config_transaction=None,
        asset_freeze_transaction=None,
        asset_transfer_transaction=None,
        auth_addr=None,
        close_rewards=None,
        closing_amount=None,
        confirmed_round=None,
        created_application_index=None,
        created_asset_index=None,
        fee=None,
        first_valid=None,
        genesis_hash=None,
        genesis_id=None,
        global_state_delta=None,
        group=None,
        heartbeat_transaction=None,
        id=None,
        inner_txns=None,
        intra_round_offset=None,
        keyreg_transaction=None,
        last_valid=None,
        lease=None,
        local_state_delta=None,
        logs=None,
        note=None,
        payment_transaction=None,
        receiver_rewards=None,
        rekey_to=None,
        round_time=None,
        sender=None,
        sender_rewards=None,
        signature=None,
        state_proof_transaction=None,
        tx_type=None,
    ):  # noqa: E501
        """Transaction - a model defined in OpenAPI"""  # noqa: E501

        self._application_transaction = None
        self._asset_config_transaction = None
        self._asset_freeze_transaction = None
        self._asset_transfer_transaction = None
        self._auth_addr = None
        self._close_rewards = None
        self._closing_amount = None
        self._confirmed_round = None
        self._created_application_index = None
        self._created_asset_index = None
        self._fee = None
        self._first_valid = None
        self._genesis_hash = None
        self._genesis_id = None
        self._global_state_delta = None
        self._group = None
        self._heartbeat_transaction = None
        self._id = None
        self._inner_txns = None
        self._intra_round_offset = None
        self._keyreg_transaction = None
        self._last_valid = None
        self._lease = None
        self._local_state_delta = None
        self._logs = None
        self._note = None
        self._payment_transaction = None
        self._receiver_rewards = None
        self._rekey_to = None
        self._round_time = None
        self._sender = None
        self._sender_rewards = None
        self._signature = None
        self._state_proof_transaction = None
        self._tx_type = None

        if application_transaction is not None:
            self.application_transaction = application_transaction
        if asset_config_transaction is not None:
            self.asset_config_transaction = asset_config_transaction
        if asset_freeze_transaction is not None:
            self.asset_freeze_transaction = asset_freeze_transaction
        if asset_transfer_transaction is not None:
            self.asset_transfer_transaction = asset_transfer_transaction
        if auth_addr is not None:
            self.auth_addr = auth_addr
        if close_rewards is not None:
            self.close_rewards = close_rewards
        if closing_amount is not None:
            self.closing_amount = closing_amount
        if confirmed_round is not None:
            self.confirmed_round = confirmed_round
        if created_application_index is not None:
            self.created_application_index = created_application_index
        if created_asset_index is not None:
            self.created_asset_index = created_asset_index
        self.fee = fee
        self.first_valid = first_valid
        if genesis_hash is not None:
            self.genesis_hash = genesis_hash
        if genesis_id is not None:
            self.genesis_id = genesis_id
        if global_state_delta is not None:
            self.global_state_delta = global_state_delta
        if group is not None:
            self.group = group
        if heartbeat_transaction is not None:
            self.heartbeat_transaction = heartbeat_transaction
        if id is not None:
            self.id = id
        if inner_txns is not None:
            self.inner_txns = inner_txns
        if intra_round_offset is not None:
            self.intra_round_offset = intra_round_offset
        if keyreg_transaction is not None:
            self.keyreg_transaction = keyreg_transaction
        self.last_valid = last_valid
        if lease is not None:
            self.lease = lease
        if local_state_delta is not None:
            self.local_state_delta = local_state_delta
        if logs is not None:
            self.logs = logs
        if note is not None:
            self.note = note
        if payment_transaction is not None:
            self.payment_transaction = payment_transaction
        if receiver_rewards is not None:
            self.receiver_rewards = receiver_rewards
        if rekey_to is not None:
            self.rekey_to = rekey_to
        if round_time is not None:
            self.round_time = round_time
        self.sender = sender
        if sender_rewards is not None:
            self.sender_rewards = sender_rewards
        if signature is not None:
            self.signature = signature
        if state_proof_transaction is not None:
            self.state_proof_transaction = state_proof_transaction
        if tx_type is not None:
            self.tx_type = tx_type

    @property
    def application_transaction(self):
        """Gets the application_transaction of this Transaction.  # noqa: E501

        Fields for application transactions.  Definition: data/transactions/application.go : ApplicationCallTxnFields  # noqa: E501

        :return: The application_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionApplication
        """
        return self._application_transaction

    @application_transaction.setter
    def application_transaction(self, application_transaction):
        """Sets the application_transaction of this Transaction.

        Fields for application transactions.  Definition: data/transactions/application.go : ApplicationCallTxnFields  # noqa: E501

        :param application_transaction: The application_transaction of this Transaction.  # noqa: E501
        :type application_transaction: TransactionApplication
        """

        self._application_transaction = application_transaction

    @property
    def asset_config_transaction(self):
        """Gets the asset_config_transaction of this Transaction.  # noqa: E501

        Fields for asset allocation, re-configuration, and destruction.   A zero value for asset-id indicates asset creation. A zero value for the params indicates asset destruction.  Definition: data/transactions/asset.go : AssetConfigTxnFields  # noqa: E501

        :return: The asset_config_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionAssetConfig
        """
        return self._asset_config_transaction

    @asset_config_transaction.setter
    def asset_config_transaction(self, asset_config_transaction):
        """Sets the asset_config_transaction of this Transaction.

        Fields for asset allocation, re-configuration, and destruction.   A zero value for asset-id indicates asset creation. A zero value for the params indicates asset destruction.  Definition: data/transactions/asset.go : AssetConfigTxnFields  # noqa: E501

        :param asset_config_transaction: The asset_config_transaction of this Transaction.  # noqa: E501
        :type asset_config_transaction: TransactionAssetConfig
        """

        self._asset_config_transaction = asset_config_transaction

    @property
    def asset_freeze_transaction(self):
        """Gets the asset_freeze_transaction of this Transaction.  # noqa: E501

        Fields for an asset freeze transaction.  Definition: data/transactions/asset.go : AssetFreezeTxnFields  # noqa: E501

        :return: The asset_freeze_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionAssetFreeze
        """
        return self._asset_freeze_transaction

    @asset_freeze_transaction.setter
    def asset_freeze_transaction(self, asset_freeze_transaction):
        """Sets the asset_freeze_transaction of this Transaction.

        Fields for an asset freeze transaction.  Definition: data/transactions/asset.go : AssetFreezeTxnFields  # noqa: E501

        :param asset_freeze_transaction: The asset_freeze_transaction of this Transaction.  # noqa: E501
        :type asset_freeze_transaction: TransactionAssetFreeze
        """

        self._asset_freeze_transaction = asset_freeze_transaction

    @property
    def asset_transfer_transaction(self):
        """Gets the asset_transfer_transaction of this Transaction.  # noqa: E501

        Fields for an asset transfer transaction.  Definition: data/transactions/asset.go : AssetTransferTxnFields  # noqa: E501

        :return: The asset_transfer_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionAssetTransfer
        """
        return self._asset_transfer_transaction

    @asset_transfer_transaction.setter
    def asset_transfer_transaction(self, asset_transfer_transaction):
        """Sets the asset_transfer_transaction of this Transaction.

        Fields for an asset transfer transaction.  Definition: data/transactions/asset.go : AssetTransferTxnFields  # noqa: E501

        :param asset_transfer_transaction: The asset_transfer_transaction of this Transaction.  # noqa: E501
        :type asset_transfer_transaction: TransactionAssetTransfer
        """

        self._asset_transfer_transaction = asset_transfer_transaction

    @property
    def auth_addr(self):
        """Gets the auth_addr of this Transaction.  # noqa: E501

        \\[sgnr\\] this is included with signed transactions when the signing address does not equal the sender. The backend can use this to ensure that auth addr is equal to the accounts auth addr.  # noqa: E501

        :return: The auth_addr of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._auth_addr

    @auth_addr.setter
    def auth_addr(self, auth_addr):
        """Sets the auth_addr of this Transaction.

        \\[sgnr\\] this is included with signed transactions when the signing address does not equal the sender. The backend can use this to ensure that auth addr is equal to the accounts auth addr.  # noqa: E501

        :param auth_addr: The auth_addr of this Transaction.  # noqa: E501
        :type auth_addr: str
        """

        self._auth_addr = auth_addr

    @property
    def close_rewards(self):
        """Gets the close_rewards of this Transaction.  # noqa: E501

        \\[rc\\] rewards applied to close-remainder-to account.  # noqa: E501

        :return: The close_rewards of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._close_rewards

    @close_rewards.setter
    def close_rewards(self, close_rewards):
        """Sets the close_rewards of this Transaction.

        \\[rc\\] rewards applied to close-remainder-to account.  # noqa: E501

        :param close_rewards: The close_rewards of this Transaction.  # noqa: E501
        :type close_rewards: int
        """

        self._close_rewards = close_rewards

    @property
    def closing_amount(self):
        """Gets the closing_amount of this Transaction.  # noqa: E501

        \\[ca\\] closing amount for transaction.  # noqa: E501

        :return: The closing_amount of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._closing_amount

    @closing_amount.setter
    def closing_amount(self, closing_amount):
        """Sets the closing_amount of this Transaction.

        \\[ca\\] closing amount for transaction.  # noqa: E501

        :param closing_amount: The closing_amount of this Transaction.  # noqa: E501
        :type closing_amount: int
        """

        self._closing_amount = closing_amount

    @property
    def confirmed_round(self):
        """Gets the confirmed_round of this Transaction.  # noqa: E501

        Round when the transaction was confirmed.  # noqa: E501

        :return: The confirmed_round of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._confirmed_round

    @confirmed_round.setter
    def confirmed_round(self, confirmed_round):
        """Sets the confirmed_round of this Transaction.

        Round when the transaction was confirmed.  # noqa: E501

        :param confirmed_round: The confirmed_round of this Transaction.  # noqa: E501
        :type confirmed_round: int
        """

        self._confirmed_round = confirmed_round

    @property
    def created_application_index(self):
        """Gets the created_application_index of this Transaction.  # noqa: E501

        Specifies an application index (ID) if an application was created with this transaction.  # noqa: E501

        :return: The created_application_index of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._created_application_index

    @created_application_index.setter
    def created_application_index(self, created_application_index):
        """Sets the created_application_index of this Transaction.

        Specifies an application index (ID) if an application was created with this transaction.  # noqa: E501

        :param created_application_index: The created_application_index of this Transaction.  # noqa: E501
        :type created_application_index: int
        """

        self._created_application_index = created_application_index

    @property
    def created_asset_index(self):
        """Gets the created_asset_index of this Transaction.  # noqa: E501

        Specifies an asset index (ID) if an asset was created with this transaction.  # noqa: E501

        :return: The created_asset_index of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._created_asset_index

    @created_asset_index.setter
    def created_asset_index(self, created_asset_index):
        """Sets the created_asset_index of this Transaction.

        Specifies an asset index (ID) if an asset was created with this transaction.  # noqa: E501

        :param created_asset_index: The created_asset_index of this Transaction.  # noqa: E501
        :type created_asset_index: int
        """

        self._created_asset_index = created_asset_index

    @property
    def fee(self):
        """Gets the fee of this Transaction.  # noqa: E501

        \\[fee\\] Transaction fee.  # noqa: E501

        :return: The fee of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._fee

    @fee.setter
    def fee(self, fee):
        """Sets the fee of this Transaction.

        \\[fee\\] Transaction fee.  # noqa: E501

        :param fee: The fee of this Transaction.  # noqa: E501
        :type fee: int
        """

        self._fee = fee

    @property
    def first_valid(self):
        """Gets the first_valid of this Transaction.  # noqa: E501

        \\[fv\\] First valid round for this transaction.  # noqa: E501

        :return: The first_valid of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._first_valid

    @first_valid.setter
    def first_valid(self, first_valid):
        """Sets the first_valid of this Transaction.

        \\[fv\\] First valid round for this transaction.  # noqa: E501

        :param first_valid: The first_valid of this Transaction.  # noqa: E501
        :type first_valid: int
        """

        self._first_valid = first_valid

    @property
    def genesis_hash(self):
        """Gets the genesis_hash of this Transaction.  # noqa: E501

        \\[gh\\] Hash of genesis block.  # noqa: E501

        :return: The genesis_hash of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._genesis_hash

    @genesis_hash.setter
    def genesis_hash(self, genesis_hash):
        """Sets the genesis_hash of this Transaction.

        \\[gh\\] Hash of genesis block.  # noqa: E501

        :param genesis_hash: The genesis_hash of this Transaction.  # noqa: E501
        :type genesis_hash: str
        """

        self._genesis_hash = genesis_hash

    @property
    def genesis_id(self):
        """Gets the genesis_id of this Transaction.  # noqa: E501

        \\[gen\\] genesis block ID.  # noqa: E501

        :return: The genesis_id of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._genesis_id

    @genesis_id.setter
    def genesis_id(self, genesis_id):
        """Sets the genesis_id of this Transaction.

        \\[gen\\] genesis block ID.  # noqa: E501

        :param genesis_id: The genesis_id of this Transaction.  # noqa: E501
        :type genesis_id: str
        """

        self._genesis_id = genesis_id

    @property
    def global_state_delta(self):
        """Gets the global_state_delta of this Transaction.  # noqa: E501

        \\[gd\\] Global state key/value changes for the application being executed by this transaction.  # noqa: E501

        :return: The global_state_delta of this Transaction.  # noqa: E501
        :rtype: list[EvalDeltaKeyValue]
        """
        return self._global_state_delta

    @global_state_delta.setter
    def global_state_delta(self, global_state_delta):
        """Sets the global_state_delta of this Transaction.

        \\[gd\\] Global state key/value changes for the application being executed by this transaction.  # noqa: E501

        :param global_state_delta: The global_state_delta of this Transaction.  # noqa: E501
        :type global_state_delta: list[EvalDeltaKeyValue]
        """

        self._global_state_delta = global_state_delta

    @property
    def group(self):
        """Gets the group of this Transaction.  # noqa: E501

        \\[grp\\] Base64 encoded byte array of a sha512/256 digest. When present indicates that this transaction is part of a transaction group and the value is the sha512/256 hash of the transactions in that group.  # noqa: E501

        :return: The group of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._group

    @group.setter
    def group(self, group):
        """Sets the group of this Transaction.

        \\[grp\\] Base64 encoded byte array of a sha512/256 digest. When present indicates that this transaction is part of a transaction group and the value is the sha512/256 hash of the transactions in that group.  # noqa: E501

        :param group: The group of this Transaction.  # noqa: E501
        :type group: str
        """

        self._group = group

    @property
    def heartbeat_transaction(self):
        """Gets the heartbeat_transaction of this Transaction.  # noqa: E501

        Fields for a heartbeat transaction.  Definition: data/transactions/heartbeat.go : HeartbeatTxnFields  # noqa: E501

        :return: The heartbeat_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionHeartbeat
        """
        return self._heartbeat_transaction

    @heartbeat_transaction.setter
    def heartbeat_transaction(self, heartbeat_transaction):
        """Sets the heartbeat_transaction of this Transaction.

        Fields for a heartbeat transaction.  Definition: data/transactions/heartbeat.go : HeartbeatTxnFields  # noqa: E501

        :param heartbeat_transaction: The heartbeat_transaction of this Transaction.  # noqa: E501
        :type heartbeat_transaction: TransactionHeartbeat
        """

        self._heartbeat_transaction = heartbeat_transaction

    @property
    def id(self):
        """Gets the id of this Transaction.  # noqa: E501

        Transaction ID  # noqa: E501

        :return: The id of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._id

    @id.setter
    def id(self, id):
        """Sets the id of this Transaction.

        Transaction ID  # noqa: E501

        :param id: The id of this Transaction.  # noqa: E501
        :type id: str
        """

        self._id = id

    @property
    def inner_txns(self):
        """Gets the inner_txns of this Transaction.  # noqa: E501

        Inner transactions produced by application execution.  # noqa: E501

        :return: The inner_txns of this Transaction.  # noqa: E501
        :rtype: list[Transaction]
        """
        return self._inner_txns

    @inner_txns.setter
    def inner_txns(self, inner_txns):
        """Sets the inner_txns of this Transaction.

        Inner transactions produced by application execution.  # noqa: E501

        :param inner_txns: The inner_txns of this Transaction.  # noqa: E501
        :type inner_txns: list[Transaction]
        """

        self._inner_txns = inner_txns

    @property
    def intra_round_offset(self):
        """Gets the intra_round_offset of this Transaction.  # noqa: E501

        Offset into the round where this transaction was confirmed.  # noqa: E501

        :return: The intra_round_offset of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._intra_round_offset

    @intra_round_offset.setter
    def intra_round_offset(self, intra_round_offset):
        """Sets the intra_round_offset of this Transaction.

        Offset into the round where this transaction was confirmed.  # noqa: E501

        :param intra_round_offset: The intra_round_offset of this Transaction.  # noqa: E501
        :type intra_round_offset: int
        """

        self._intra_round_offset = intra_round_offset

    @property
    def keyreg_transaction(self):
        """Gets the keyreg_transaction of this Transaction.  # noqa: E501

        Fields for a keyreg transaction.  Definition: data/transactions/keyreg.go : KeyregTxnFields  # noqa: E501

        :return: The keyreg_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionKeyreg
        """
        return self._keyreg_transaction

    @keyreg_transaction.setter
    def keyreg_transaction(self, keyreg_transaction):
        """Sets the keyreg_transaction of this Transaction.

        Fields for a keyreg transaction.  Definition: data/transactions/keyreg.go : KeyregTxnFields  # noqa: E501

        :param keyreg_transaction: The keyreg_transaction of this Transaction.  # noqa: E501
        :type keyreg_transaction: TransactionKeyreg
        """

        self._keyreg_transaction = keyreg_transaction

    @property
    def last_valid(self):
        """Gets the last_valid of this Transaction.  # noqa: E501

        \\[lv\\] Last valid round for this transaction.  # noqa: E501

        :return: The last_valid of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._last_valid

    @last_valid.setter
    def last_valid(self, last_valid):
        """Sets the last_valid of this Transaction.

        \\[lv\\] Last valid round for this transaction.  # noqa: E501

        :param last_valid: The last_valid of this Transaction.  # noqa: E501
        :type last_valid: int
        """

        self._last_valid = last_valid

    @property
    def lease(self):
        """Gets the lease of this Transaction.  # noqa: E501

        \\[lx\\] Base64 encoded 32-byte array. Lease enforces mutual exclusion of transactions.  If this field is nonzero, then once the transaction is confirmed, it acquires the lease identified by the (Sender, Lease) pair of the transaction until the LastValid round passes.  While this transaction possesses the lease, no other transaction specifying this lease can be confirmed.  # noqa: E501

        :return: The lease of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._lease

    @lease.setter
    def lease(self, lease):
        """Sets the lease of this Transaction.

        \\[lx\\] Base64 encoded 32-byte array. Lease enforces mutual exclusion of transactions.  If this field is nonzero, then once the transaction is confirmed, it acquires the lease identified by the (Sender, Lease) pair of the transaction until the LastValid round passes.  While this transaction possesses the lease, no other transaction specifying this lease can be confirmed.  # noqa: E501

        :param lease: The lease of this Transaction.  # noqa: E501
        :type lease: str
        """

        self._lease = lease

    @property
    def local_state_delta(self):
        """Gets the local_state_delta of this Transaction.  # noqa: E501

        \\[ld\\] Local state key/value changes for the application being executed by this transaction.  # noqa: E501

        :return: The local_state_delta of this Transaction.  # noqa: E501
        :rtype: list[AccountStateDelta]
        """
        return self._local_state_delta

    @local_state_delta.setter
    def local_state_delta(self, local_state_delta):
        """Sets the local_state_delta of this Transaction.

        \\[ld\\] Local state key/value changes for the application being executed by this transaction.  # noqa: E501

        :param local_state_delta: The local_state_delta of this Transaction.  # noqa: E501
        :type local_state_delta: list[AccountStateDelta]
        """

        self._local_state_delta = local_state_delta

    @property
    def logs(self):
        """Gets the logs of this Transaction.  # noqa: E501

        \\[lg\\] Logs for the application being executed by this transaction.  # noqa: E501

        :return: The logs of this Transaction.  # noqa: E501
        :rtype: list[str]
        """
        return self._logs

    @logs.setter
    def logs(self, logs):
        """Sets the logs of this Transaction.

        \\[lg\\] Logs for the application being executed by this transaction.  # noqa: E501

        :param logs: The logs of this Transaction.  # noqa: E501
        :type logs: list[str]
        """

        self._logs = logs

    @property
    def note(self):
        """Gets the note of this Transaction.  # noqa: E501

        \\[note\\] Free form data.  # noqa: E501

        :return: The note of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._note

    @note.setter
    def note(self, note):
        """Sets the note of this Transaction.

        \\[note\\] Free form data.  # noqa: E501

        :param note: The note of this Transaction.  # noqa: E501
        :type note: str
        """

        self._note = note

    @property
    def payment_transaction(self):
        """Gets the payment_transaction of this Transaction.  # noqa: E501

        Fields for a payment transaction.  Definition: data/transactions/payment.go : PaymentTxnFields  # noqa: E501

        :return: The payment_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionPayment
        """
        return self._payment_transaction

    @payment_transaction.setter
    def payment_transaction(self, payment_transaction):
        """Sets the payment_transaction of this Transaction.

        Fields for a payment transaction.  Definition: data/transactions/payment.go : PaymentTxnFields  # noqa: E501

        :param payment_transaction: The payment_transaction of this Transaction.  # noqa: E501
        :type payment_transaction: TransactionPayment
        """

        self._payment_transaction = payment_transaction

    @property
    def receiver_rewards(self):
        """Gets the receiver_rewards of this Transaction.  # noqa: E501

        \\[rr\\] rewards applied to receiver account.  # noqa: E501

        :return: The receiver_rewards of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._receiver_rewards

    @receiver_rewards.setter
    def receiver_rewards(self, receiver_rewards):
        """Sets the receiver_rewards of this Transaction.

        \\[rr\\] rewards applied to receiver account.  # noqa: E501

        :param receiver_rewards: The receiver_rewards of this Transaction.  # noqa: E501
        :type receiver_rewards: int
        """

        self._receiver_rewards = receiver_rewards

    @property
    def rekey_to(self):
        """Gets the rekey_to of this Transaction.  # noqa: E501

        \\[rekey\\] when included in a valid transaction, the accounts auth addr will be updated with this value and future signatures must be signed with the key represented by this address.  # noqa: E501

        :return: The rekey_to of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._rekey_to

    @rekey_to.setter
    def rekey_to(self, rekey_to):
        """Sets the rekey_to of this Transaction.

        \\[rekey\\] when included in a valid transaction, the accounts auth addr will be updated with this value and future signatures must be signed with the key represented by this address.  # noqa: E501

        :param rekey_to: The rekey_to of this Transaction.  # noqa: E501
        :type rekey_to: str
        """

        self._rekey_to = rekey_to

    @property
    def round_time(self):
        """Gets the round_time of this Transaction.  # noqa: E501

        Time when the block this transaction is in was confirmed.  # noqa: E501

        :return: The round_time of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._round_time

    @round_time.setter
    def round_time(self, round_time):
        """Sets the round_time of this Transaction.

        Time when the block this transaction is in was confirmed.  # noqa: E501

        :param round_time: The round_time of this Transaction.  # noqa: E501
        :type round_time: int
        """

        self._round_time = round_time

    @property
    def sender(self):
        """Gets the sender of this Transaction.  # noqa: E501

        \\[snd\\] Sender's address.  # noqa: E501

        :return: The sender of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._sender

    @sender.setter
    def sender(self, sender):
        """Sets the sender of this Transaction.

        \\[snd\\] Sender's address.  # noqa: E501

        :param sender: The sender of this Transaction.  # noqa: E501
        :type sender: str
        """

        self._sender = sender

    @property
    def sender_rewards(self):
        """Gets the sender_rewards of this Transaction.  # noqa: E501

        \\[rs\\] rewards applied to sender account.  # noqa: E501

        :return: The sender_rewards of this Transaction.  # noqa: E501
        :rtype: int
        """
        return self._sender_rewards

    @sender_rewards.setter
    def sender_rewards(self, sender_rewards):
        """Sets the sender_rewards of this Transaction.

        \\[rs\\] rewards applied to sender account.  # noqa: E501

        :param sender_rewards: The sender_rewards of this Transaction.  # noqa: E501
        :type sender_rewards: int
        """

        self._sender_rewards = sender_rewards

    @property
    def signature(self):
        """Gets the signature of this Transaction.  # noqa: E501

        Validation signature associated with some data. Only one of the signatures should be provided.  # noqa: E501

        :return: The signature of this Transaction.  # noqa: E501
        :rtype: TransactionSignature
        """
        return self._signature

    @signature.setter
    def signature(self, signature):
        """Sets the signature of this Transaction.

        Validation signature associated with some data. Only one of the signatures should be provided.  # noqa: E501

        :param signature: The signature of this Transaction.  # noqa: E501
        :type signature: TransactionSignature
        """

        self._signature = signature

    @property
    def state_proof_transaction(self):
        """Gets the state_proof_transaction of this Transaction.  # noqa: E501

        Fields for a state proof transaction.   Definition: data/transactions/stateproof.go : StateProofTxnFields  # noqa: E501

        :return: The state_proof_transaction of this Transaction.  # noqa: E501
        :rtype: TransactionStateProof
        """
        return self._state_proof_transaction

    @state_proof_transaction.setter
    def state_proof_transaction(self, state_proof_transaction):
        """Sets the state_proof_transaction of this Transaction.

        Fields for a state proof transaction.   Definition: data/transactions/stateproof.go : StateProofTxnFields  # noqa: E501

        :param state_proof_transaction: The state_proof_transaction of this Transaction.  # noqa: E501
        :type state_proof_transaction: TransactionStateProof
        """

        self._state_proof_transaction = state_proof_transaction

    @property
    def tx_type(self):
        """Gets the tx_type of this Transaction.  # noqa: E501

        \\[type\\] Indicates what type of transaction this is. Different types have different fields.  Valid types, and where their fields are stored: * \\[pay\\] payment-transaction * \\[keyreg\\] keyreg-transaction * \\[acfg\\] asset-config-transaction * \\[axfer\\] asset-transfer-transaction * \\[afrz\\] asset-freeze-transaction * \\[appl\\] application-transaction * \\[stpf\\] state-proof-transaction * \\[hb\\] heartbeat-transaction  # noqa: E501

        :return: The tx_type of this Transaction.  # noqa: E501
        :rtype: str
        """
        return self._tx_type

    @tx_type.setter
    def tx_type(self, tx_type):
        """Sets the tx_type of this Transaction.

        \\[type\\] Indicates what type of transaction this is. Different types have different fields.  Valid types, and where their fields are stored: * \\[pay\\] payment-transaction * \\[keyreg\\] keyreg-transaction * \\[acfg\\] asset-config-transaction * \\[axfer\\] asset-transfer-transaction * \\[afrz\\] asset-freeze-transaction * \\[appl\\] application-transaction * \\[stpf\\] state-proof-transaction * \\[hb\\] heartbeat-transaction  # noqa: E501

        :param tx_type: The tx_type of this Transaction.  # noqa: E501
        :type tx_type: str
        """
        allowed_values = [
            "pay",
            "keyreg",
            "acfg",
            "axfer",
            "afrz",
            "appl",
            "stpf",
            "hb",
        ]  # noqa: E501
        if tx_type not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `tx_type` ({0}), must be one of {1}".format(  # noqa: E501
                    tx_type, allowed_values
                )
            )

        self._tx_type = tx_type

    def dictify(self):
        """Returns the model properties as a dict"""
        result = {}

        for attr, oas_attr in self.attribute_map.items():
            value = getattr(self, attr)
            if isinstance(value, list):
                result[oas_attr] = list(
                    map(
                        lambda x: x.dictify() if hasattr(x, "dictify") else x,
                        value,
                    )
                )
            elif hasattr(value, "dictify"):
                result[oas_attr] = value.dictify()
            elif isinstance(value, dict):
                result[oas_attr] = dict(
                    map(
                        lambda item: (
                            (item[0], item[1].dictify())
                            if hasattr(item[1], "dictify")
                            else item
                        ),
                        value.items(),
                    )
                )
            else:
                result[oas_attr] = value

        return result

    def to_str(self):
        """Returns the string representation of the model"""
        return pprint.pformat(self.dictify())

    def __repr__(self):
        """For `print` and `pprint`"""
        return self.to_str()

    def __eq__(self, other):
        """Returns true if both objects are equal"""
        if not isinstance(other, Transaction):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Transaction):
            return True

        return self.dictify() != other.dictify()
