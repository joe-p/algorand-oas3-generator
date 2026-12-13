# coding: utf-8


import pprint


class Block(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "bonus": "int",
        "congestion_tax": "int",
        "fees_collected": "int",
        "genesis_hash": "str",
        "genesis_id": "str",
        "load": "int",
        "participation_updates": "ParticipationUpdates",
        "previous_block_hash": "str",
        "previous_block_hash_512": "str",
        "proposer": "str",
        "proposer_payout": "int",
        "rewards": "BlockRewards",
        "round": "int",
        "seed": "str",
        "state_proof_tracking": "list[StateProofTracking]",
        "timestamp": "int",
        "transactions": "list[Transaction]",
        "transactions_root": "str",
        "transactions_root_sha256": "str",
        "transactions_root_sha512": "str",
        "txn_counter": "int",
        "upgrade_state": "BlockUpgradeState",
        "upgrade_vote": "BlockUpgradeVote",
    }

    attribute_map = {
        "bonus": "bonus",
        "congestion_tax": "congestion-tax",
        "fees_collected": "fees-collected",
        "genesis_hash": "genesis-hash",
        "genesis_id": "genesis-id",
        "load": "load",
        "participation_updates": "participation-updates",
        "previous_block_hash": "previous-block-hash",
        "previous_block_hash_512": "previous-block-hash-512",
        "proposer": "proposer",
        "proposer_payout": "proposer-payout",
        "rewards": "rewards",
        "round": "round",
        "seed": "seed",
        "state_proof_tracking": "state-proof-tracking",
        "timestamp": "timestamp",
        "transactions": "transactions",
        "transactions_root": "transactions-root",
        "transactions_root_sha256": "transactions-root-sha256",
        "transactions_root_sha512": "transactions-root-sha512",
        "txn_counter": "txn-counter",
        "upgrade_state": "upgrade-state",
        "upgrade_vote": "upgrade-vote",
    }

    def __init__(
        self,
        *,
        bonus=None,
        congestion_tax=None,
        fees_collected=None,
        genesis_hash=None,
        genesis_id=None,
        load=None,
        participation_updates=None,
        previous_block_hash=None,
        previous_block_hash_512=None,
        proposer=None,
        proposer_payout=None,
        rewards=None,
        round=None,
        seed=None,
        state_proof_tracking=None,
        timestamp=None,
        transactions=None,
        transactions_root=None,
        transactions_root_sha256=None,
        transactions_root_sha512=None,
        txn_counter=None,
        upgrade_state=None,
        upgrade_vote=None,
    ):  # noqa: E501
        """Block - a model defined in OpenAPI"""  # noqa: E501

        self._bonus = None
        self._congestion_tax = None
        self._fees_collected = None
        self._genesis_hash = None
        self._genesis_id = None
        self._load = None
        self._participation_updates = None
        self._previous_block_hash = None
        self._previous_block_hash_512 = None
        self._proposer = None
        self._proposer_payout = None
        self._rewards = None
        self._round = None
        self._seed = None
        self._state_proof_tracking = None
        self._timestamp = None
        self._transactions = None
        self._transactions_root = None
        self._transactions_root_sha256 = None
        self._transactions_root_sha512 = None
        self._txn_counter = None
        self._upgrade_state = None
        self._upgrade_vote = None

        if bonus is not None:
            self.bonus = bonus
        if congestion_tax is not None:
            self.congestion_tax = congestion_tax
        if fees_collected is not None:
            self.fees_collected = fees_collected
        self.genesis_hash = genesis_hash
        self.genesis_id = genesis_id
        if load is not None:
            self.load = load
        if participation_updates is not None:
            self.participation_updates = participation_updates
        self.previous_block_hash = previous_block_hash
        if previous_block_hash_512 is not None:
            self.previous_block_hash_512 = previous_block_hash_512
        if proposer is not None:
            self.proposer = proposer
        if proposer_payout is not None:
            self.proposer_payout = proposer_payout
        if rewards is not None:
            self.rewards = rewards
        self.round = round
        self.seed = seed
        if state_proof_tracking is not None:
            self.state_proof_tracking = state_proof_tracking
        self.timestamp = timestamp
        if transactions is not None:
            self.transactions = transactions
        self.transactions_root = transactions_root
        self.transactions_root_sha256 = transactions_root_sha256
        if transactions_root_sha512 is not None:
            self.transactions_root_sha512 = transactions_root_sha512
        if txn_counter is not None:
            self.txn_counter = txn_counter
        if upgrade_state is not None:
            self.upgrade_state = upgrade_state
        if upgrade_vote is not None:
            self.upgrade_vote = upgrade_vote

    @property
    def bonus(self):
        """Gets the bonus of this Block.  # noqa: E501

        the potential bonus payout for this block.  # noqa: E501

        :return: The bonus of this Block.  # noqa: E501
        :rtype: int
        """
        return self._bonus

    @bonus.setter
    def bonus(self, bonus):
        """Sets the bonus of this Block.

        the potential bonus payout for this block.  # noqa: E501

        :param bonus: The bonus of this Block.  # noqa: E501
        :type bonus: int
        """

        self._bonus = bonus

    @property
    def congestion_tax(self):
        """Gets the congestion_tax of this Block.  # noqa: E501

        the fee required, beyond the minimum fee, for "normal" transactions in this block.  # noqa: E501

        :return: The congestion_tax of this Block.  # noqa: E501
        :rtype: int
        """
        return self._congestion_tax

    @congestion_tax.setter
    def congestion_tax(self, congestion_tax):
        """Sets the congestion_tax of this Block.

        the fee required, beyond the minimum fee, for "normal" transactions in this block.  # noqa: E501

        :param congestion_tax: The congestion_tax of this Block.  # noqa: E501
        :type congestion_tax: int
        """

        self._congestion_tax = congestion_tax

    @property
    def fees_collected(self):
        """Gets the fees_collected of this Block.  # noqa: E501

        the sum of all fees paid by transactions in this block.  # noqa: E501

        :return: The fees_collected of this Block.  # noqa: E501
        :rtype: int
        """
        return self._fees_collected

    @fees_collected.setter
    def fees_collected(self, fees_collected):
        """Sets the fees_collected of this Block.

        the sum of all fees paid by transactions in this block.  # noqa: E501

        :param fees_collected: The fees_collected of this Block.  # noqa: E501
        :type fees_collected: int
        """

        self._fees_collected = fees_collected

    @property
    def genesis_hash(self):
        """Gets the genesis_hash of this Block.  # noqa: E501

        \\[gh\\] hash to which this block belongs.  # noqa: E501

        :return: The genesis_hash of this Block.  # noqa: E501
        :rtype: str
        """
        return self._genesis_hash

    @genesis_hash.setter
    def genesis_hash(self, genesis_hash):
        """Sets the genesis_hash of this Block.

        \\[gh\\] hash to which this block belongs.  # noqa: E501

        :param genesis_hash: The genesis_hash of this Block.  # noqa: E501
        :type genesis_hash: str
        """

        self._genesis_hash = genesis_hash

    @property
    def genesis_id(self):
        """Gets the genesis_id of this Block.  # noqa: E501

        \\[gen\\] ID to which this block belongs.  # noqa: E501

        :return: The genesis_id of this Block.  # noqa: E501
        :rtype: str
        """
        return self._genesis_id

    @genesis_id.setter
    def genesis_id(self, genesis_id):
        """Sets the genesis_id of this Block.

        \\[gen\\] ID to which this block belongs.  # noqa: E501

        :param genesis_id: The genesis_id of this Block.  # noqa: E501
        :type genesis_id: str
        """

        self._genesis_id = genesis_id

    @property
    def load(self):
        """Gets the load of this Block.  # noqa: E501

        the degree to which this block is full, based on the number of bytes in the final block compared to the maximum allowed. Expressed as a fixed-point integer with 6 digits of precision, so 1,000,000 is a completely full block.  # noqa: E501

        :return: The load of this Block.  # noqa: E501
        :rtype: int
        """
        return self._load

    @load.setter
    def load(self, load):
        """Sets the load of this Block.

        the degree to which this block is full, based on the number of bytes in the final block compared to the maximum allowed. Expressed as a fixed-point integer with 6 digits of precision, so 1,000,000 is a completely full block.  # noqa: E501

        :param load: The load of this Block.  # noqa: E501
        :type load: int
        """

        self._load = load

    @property
    def participation_updates(self):
        """Gets the participation_updates of this Block.  # noqa: E501

        Participation account data that needs to be checked/acted on by the network.  # noqa: E501

        :return: The participation_updates of this Block.  # noqa: E501
        :rtype: ParticipationUpdates
        """
        return self._participation_updates

    @participation_updates.setter
    def participation_updates(self, participation_updates):
        """Sets the participation_updates of this Block.

        Participation account data that needs to be checked/acted on by the network.  # noqa: E501

        :param participation_updates: The participation_updates of this Block.  # noqa: E501
        :type participation_updates: ParticipationUpdates
        """

        self._participation_updates = participation_updates

    @property
    def previous_block_hash(self):
        """Gets the previous_block_hash of this Block.  # noqa: E501

        \\[prev\\] Previous block hash.  # noqa: E501

        :return: The previous_block_hash of this Block.  # noqa: E501
        :rtype: str
        """
        return self._previous_block_hash

    @previous_block_hash.setter
    def previous_block_hash(self, previous_block_hash):
        """Sets the previous_block_hash of this Block.

        \\[prev\\] Previous block hash.  # noqa: E501

        :param previous_block_hash: The previous_block_hash of this Block.  # noqa: E501
        :type previous_block_hash: str
        """

        self._previous_block_hash = previous_block_hash

    @property
    def previous_block_hash_512(self):
        """Gets the previous_block_hash_512 of this Block.  # noqa: E501

        \\[prev512\\] Previous block hash, using SHA-512.  # noqa: E501

        :return: The previous_block_hash_512 of this Block.  # noqa: E501
        :rtype: str
        """
        return self._previous_block_hash_512

    @previous_block_hash_512.setter
    def previous_block_hash_512(self, previous_block_hash_512):
        """Sets the previous_block_hash_512 of this Block.

        \\[prev512\\] Previous block hash, using SHA-512.  # noqa: E501

        :param previous_block_hash_512: The previous_block_hash_512 of this Block.  # noqa: E501
        :type previous_block_hash_512: str
        """

        self._previous_block_hash_512 = previous_block_hash_512

    @property
    def proposer(self):
        """Gets the proposer of this Block.  # noqa: E501

        the proposer of this block.  # noqa: E501

        :return: The proposer of this Block.  # noqa: E501
        :rtype: str
        """
        return self._proposer

    @proposer.setter
    def proposer(self, proposer):
        """Sets the proposer of this Block.

        the proposer of this block.  # noqa: E501

        :param proposer: The proposer of this Block.  # noqa: E501
        :type proposer: str
        """

        self._proposer = proposer

    @property
    def proposer_payout(self):
        """Gets the proposer_payout of this Block.  # noqa: E501

        the actual amount transferred to the proposer from the fee sink.  # noqa: E501

        :return: The proposer_payout of this Block.  # noqa: E501
        :rtype: int
        """
        return self._proposer_payout

    @proposer_payout.setter
    def proposer_payout(self, proposer_payout):
        """Sets the proposer_payout of this Block.

        the actual amount transferred to the proposer from the fee sink.  # noqa: E501

        :param proposer_payout: The proposer_payout of this Block.  # noqa: E501
        :type proposer_payout: int
        """

        self._proposer_payout = proposer_payout

    @property
    def rewards(self):
        """Gets the rewards of this Block.  # noqa: E501

        Fields relating to rewards,  # noqa: E501

        :return: The rewards of this Block.  # noqa: E501
        :rtype: BlockRewards
        """
        return self._rewards

    @rewards.setter
    def rewards(self, rewards):
        """Sets the rewards of this Block.

        Fields relating to rewards,  # noqa: E501

        :param rewards: The rewards of this Block.  # noqa: E501
        :type rewards: BlockRewards
        """

        self._rewards = rewards

    @property
    def round(self):
        """Gets the round of this Block.  # noqa: E501

        \\[rnd\\] Current round on which this block was appended to the chain.  # noqa: E501

        :return: The round of this Block.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this Block.

        \\[rnd\\] Current round on which this block was appended to the chain.  # noqa: E501

        :param round: The round of this Block.  # noqa: E501
        :type round: int
        """

        self._round = round

    @property
    def seed(self):
        """Gets the seed of this Block.  # noqa: E501

        \\[seed\\] Sortition seed.  # noqa: E501

        :return: The seed of this Block.  # noqa: E501
        :rtype: str
        """
        return self._seed

    @seed.setter
    def seed(self, seed):
        """Sets the seed of this Block.

        \\[seed\\] Sortition seed.  # noqa: E501

        :param seed: The seed of this Block.  # noqa: E501
        :type seed: str
        """

        self._seed = seed

    @property
    def state_proof_tracking(self):
        """Gets the state_proof_tracking of this Block.  # noqa: E501

        Tracks the status of state proofs.  # noqa: E501

        :return: The state_proof_tracking of this Block.  # noqa: E501
        :rtype: list[StateProofTracking]
        """
        return self._state_proof_tracking

    @state_proof_tracking.setter
    def state_proof_tracking(self, state_proof_tracking):
        """Sets the state_proof_tracking of this Block.

        Tracks the status of state proofs.  # noqa: E501

        :param state_proof_tracking: The state_proof_tracking of this Block.  # noqa: E501
        :type state_proof_tracking: list[StateProofTracking]
        """

        self._state_proof_tracking = state_proof_tracking

    @property
    def timestamp(self):
        """Gets the timestamp of this Block.  # noqa: E501

        \\[ts\\] Block creation timestamp in seconds since eposh  # noqa: E501

        :return: The timestamp of this Block.  # noqa: E501
        :rtype: int
        """
        return self._timestamp

    @timestamp.setter
    def timestamp(self, timestamp):
        """Sets the timestamp of this Block.

        \\[ts\\] Block creation timestamp in seconds since eposh  # noqa: E501

        :param timestamp: The timestamp of this Block.  # noqa: E501
        :type timestamp: int
        """

        self._timestamp = timestamp

    @property
    def transactions(self):
        """Gets the transactions of this Block.  # noqa: E501

        \\[txns\\] list of transactions corresponding to a given round.  # noqa: E501

        :return: The transactions of this Block.  # noqa: E501
        :rtype: list[Transaction]
        """
        return self._transactions

    @transactions.setter
    def transactions(self, transactions):
        """Sets the transactions of this Block.

        \\[txns\\] list of transactions corresponding to a given round.  # noqa: E501

        :param transactions: The transactions of this Block.  # noqa: E501
        :type transactions: list[Transaction]
        """

        self._transactions = transactions

    @property
    def transactions_root(self):
        """Gets the transactions_root of this Block.  # noqa: E501

        \\[txn\\] TransactionsRoot authenticates the set of transactions appearing in the block. More specifically, it's the root of a merkle tree whose leaves are the block's Txids, in lexicographic order. For the empty block, it's 0. Note that the TxnRoot does not authenticate the signatures on the transactions, only the transactions themselves. Two blocks with the same transactions but in a different order and with different signatures will have the same TxnRoot.  # noqa: E501

        :return: The transactions_root of this Block.  # noqa: E501
        :rtype: str
        """
        return self._transactions_root

    @transactions_root.setter
    def transactions_root(self, transactions_root):
        """Sets the transactions_root of this Block.

        \\[txn\\] TransactionsRoot authenticates the set of transactions appearing in the block. More specifically, it's the root of a merkle tree whose leaves are the block's Txids, in lexicographic order. For the empty block, it's 0. Note that the TxnRoot does not authenticate the signatures on the transactions, only the transactions themselves. Two blocks with the same transactions but in a different order and with different signatures will have the same TxnRoot.  # noqa: E501

        :param transactions_root: The transactions_root of this Block.  # noqa: E501
        :type transactions_root: str
        """

        self._transactions_root = transactions_root

    @property
    def transactions_root_sha256(self):
        """Gets the transactions_root_sha256 of this Block.  # noqa: E501

        \\[txn256\\] TransactionsRootSHA256 is an auxiliary TransactionRoot, built using a vector commitment instead of a merkle tree, and SHA256 hash function instead of the default SHA512_256. This commitment can be used on environments where only the SHA256 function exists.  # noqa: E501

        :return: The transactions_root_sha256 of this Block.  # noqa: E501
        :rtype: str
        """
        return self._transactions_root_sha256

    @transactions_root_sha256.setter
    def transactions_root_sha256(self, transactions_root_sha256):
        """Sets the transactions_root_sha256 of this Block.

        \\[txn256\\] TransactionsRootSHA256 is an auxiliary TransactionRoot, built using a vector commitment instead of a merkle tree, and SHA256 hash function instead of the default SHA512_256. This commitment can be used on environments where only the SHA256 function exists.  # noqa: E501

        :param transactions_root_sha256: The transactions_root_sha256 of this Block.  # noqa: E501
        :type transactions_root_sha256: str
        """

        self._transactions_root_sha256 = transactions_root_sha256

    @property
    def transactions_root_sha512(self):
        """Gets the transactions_root_sha512 of this Block.  # noqa: E501

        \\[txn512\\] TransactionsRootSHA512 is an auxiliary TransactionRoot, built using a vector commitment instead of a merkle tree, and SHA512 hash function instead of the default SHA512_256.  # noqa: E501

        :return: The transactions_root_sha512 of this Block.  # noqa: E501
        :rtype: str
        """
        return self._transactions_root_sha512

    @transactions_root_sha512.setter
    def transactions_root_sha512(self, transactions_root_sha512):
        """Sets the transactions_root_sha512 of this Block.

        \\[txn512\\] TransactionsRootSHA512 is an auxiliary TransactionRoot, built using a vector commitment instead of a merkle tree, and SHA512 hash function instead of the default SHA512_256.  # noqa: E501

        :param transactions_root_sha512: The transactions_root_sha512 of this Block.  # noqa: E501
        :type transactions_root_sha512: str
        """

        self._transactions_root_sha512 = transactions_root_sha512

    @property
    def txn_counter(self):
        """Gets the txn_counter of this Block.  # noqa: E501

        \\[tc\\] TxnCounter counts the number of transactions committed in the ledger, from the time at which support for this feature was introduced.  Specifically, TxnCounter is the number of the next transaction that will be committed after this block.  It is 0 when no transactions have ever been committed (since TxnCounter started being supported).  # noqa: E501

        :return: The txn_counter of this Block.  # noqa: E501
        :rtype: int
        """
        return self._txn_counter

    @txn_counter.setter
    def txn_counter(self, txn_counter):
        """Sets the txn_counter of this Block.

        \\[tc\\] TxnCounter counts the number of transactions committed in the ledger, from the time at which support for this feature was introduced.  Specifically, TxnCounter is the number of the next transaction that will be committed after this block.  It is 0 when no transactions have ever been committed (since TxnCounter started being supported).  # noqa: E501

        :param txn_counter: The txn_counter of this Block.  # noqa: E501
        :type txn_counter: int
        """

        self._txn_counter = txn_counter

    @property
    def upgrade_state(self):
        """Gets the upgrade_state of this Block.  # noqa: E501

        Fields relating to a protocol upgrade.  # noqa: E501

        :return: The upgrade_state of this Block.  # noqa: E501
        :rtype: BlockUpgradeState
        """
        return self._upgrade_state

    @upgrade_state.setter
    def upgrade_state(self, upgrade_state):
        """Sets the upgrade_state of this Block.

        Fields relating to a protocol upgrade.  # noqa: E501

        :param upgrade_state: The upgrade_state of this Block.  # noqa: E501
        :type upgrade_state: BlockUpgradeState
        """

        self._upgrade_state = upgrade_state

    @property
    def upgrade_vote(self):
        """Gets the upgrade_vote of this Block.  # noqa: E501

        Fields relating to voting for a protocol upgrade.  # noqa: E501

        :return: The upgrade_vote of this Block.  # noqa: E501
        :rtype: BlockUpgradeVote
        """
        return self._upgrade_vote

    @upgrade_vote.setter
    def upgrade_vote(self, upgrade_vote):
        """Sets the upgrade_vote of this Block.

        Fields relating to voting for a protocol upgrade.  # noqa: E501

        :param upgrade_vote: The upgrade_vote of this Block.  # noqa: E501
        :type upgrade_vote: BlockUpgradeVote
        """

        self._upgrade_vote = upgrade_vote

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
        if not isinstance(other, Block):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Block):
            return True

        return self.dictify() != other.dictify()
