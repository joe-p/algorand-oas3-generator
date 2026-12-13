# coding: utf-8


import pprint


class PendingTransactionResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "application_index": "int",
        "asset_closing_amount": "int",
        "asset_index": "int",
        "close_rewards": "int",
        "closing_amount": "int",
        "confirmed_round": "int",
        "global_state_delta": "list[EvalDeltaKeyValue]",
        "inner_txns": "list[PendingTransactionResponse]",
        "local_state_delta": "list[AccountStateDelta]",
        "logs": "list[str]",
        "pool_error": "str",
        "receiver_rewards": "int",
        "sender_rewards": "int",
        "txn": "object",
    }

    attribute_map = {
        "application_index": "application-index",
        "asset_closing_amount": "asset-closing-amount",
        "asset_index": "asset-index",
        "close_rewards": "close-rewards",
        "closing_amount": "closing-amount",
        "confirmed_round": "confirmed-round",
        "global_state_delta": "global-state-delta",
        "inner_txns": "inner-txns",
        "local_state_delta": "local-state-delta",
        "logs": "logs",
        "pool_error": "pool-error",
        "receiver_rewards": "receiver-rewards",
        "sender_rewards": "sender-rewards",
        "txn": "txn",
    }

    def __init__(
        self,
        *,
        application_index=None,
        asset_closing_amount=None,
        asset_index=None,
        close_rewards=None,
        closing_amount=None,
        confirmed_round=None,
        global_state_delta=None,
        inner_txns=None,
        local_state_delta=None,
        logs=None,
        pool_error=None,
        receiver_rewards=None,
        sender_rewards=None,
        txn=None,
    ):  # noqa: E501
        """PendingTransactionResponse - a model defined in OpenAPI"""  # noqa: E501

        self._application_index = None
        self._asset_closing_amount = None
        self._asset_index = None
        self._close_rewards = None
        self._closing_amount = None
        self._confirmed_round = None
        self._global_state_delta = None
        self._inner_txns = None
        self._local_state_delta = None
        self._logs = None
        self._pool_error = None
        self._receiver_rewards = None
        self._sender_rewards = None
        self._txn = None

        if application_index is not None:
            self.application_index = application_index
        if asset_closing_amount is not None:
            self.asset_closing_amount = asset_closing_amount
        if asset_index is not None:
            self.asset_index = asset_index
        if close_rewards is not None:
            self.close_rewards = close_rewards
        if closing_amount is not None:
            self.closing_amount = closing_amount
        if confirmed_round is not None:
            self.confirmed_round = confirmed_round
        if global_state_delta is not None:
            self.global_state_delta = global_state_delta
        if inner_txns is not None:
            self.inner_txns = inner_txns
        if local_state_delta is not None:
            self.local_state_delta = local_state_delta
        if logs is not None:
            self.logs = logs
        self.pool_error = pool_error
        if receiver_rewards is not None:
            self.receiver_rewards = receiver_rewards
        if sender_rewards is not None:
            self.sender_rewards = sender_rewards
        self.txn = txn

    @property
    def application_index(self):
        """Gets the application_index of this PendingTransactionResponse.  # noqa: E501

        The application index if the transaction was found and it created an application.  # noqa: E501

        :return: The application_index of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._application_index

    @application_index.setter
    def application_index(self, application_index):
        """Sets the application_index of this PendingTransactionResponse.

        The application index if the transaction was found and it created an application.  # noqa: E501

        :param application_index: The application_index of this PendingTransactionResponse.  # noqa: E501
        :type application_index: int
        """

        self._application_index = application_index

    @property
    def asset_closing_amount(self):
        """Gets the asset_closing_amount of this PendingTransactionResponse.  # noqa: E501

        The number of the asset's unit that were transferred to the close-to address.  # noqa: E501

        :return: The asset_closing_amount of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._asset_closing_amount

    @asset_closing_amount.setter
    def asset_closing_amount(self, asset_closing_amount):
        """Sets the asset_closing_amount of this PendingTransactionResponse.

        The number of the asset's unit that were transferred to the close-to address.  # noqa: E501

        :param asset_closing_amount: The asset_closing_amount of this PendingTransactionResponse.  # noqa: E501
        :type asset_closing_amount: int
        """

        self._asset_closing_amount = asset_closing_amount

    @property
    def asset_index(self):
        """Gets the asset_index of this PendingTransactionResponse.  # noqa: E501

        The asset index if the transaction was found and it created an asset.  # noqa: E501

        :return: The asset_index of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._asset_index

    @asset_index.setter
    def asset_index(self, asset_index):
        """Sets the asset_index of this PendingTransactionResponse.

        The asset index if the transaction was found and it created an asset.  # noqa: E501

        :param asset_index: The asset_index of this PendingTransactionResponse.  # noqa: E501
        :type asset_index: int
        """

        self._asset_index = asset_index

    @property
    def close_rewards(self):
        """Gets the close_rewards of this PendingTransactionResponse.  # noqa: E501

        Rewards in microalgos applied to the close remainder to account.  # noqa: E501

        :return: The close_rewards of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._close_rewards

    @close_rewards.setter
    def close_rewards(self, close_rewards):
        """Sets the close_rewards of this PendingTransactionResponse.

        Rewards in microalgos applied to the close remainder to account.  # noqa: E501

        :param close_rewards: The close_rewards of this PendingTransactionResponse.  # noqa: E501
        :type close_rewards: int
        """

        self._close_rewards = close_rewards

    @property
    def closing_amount(self):
        """Gets the closing_amount of this PendingTransactionResponse.  # noqa: E501

        Closing amount for the transaction.  # noqa: E501

        :return: The closing_amount of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._closing_amount

    @closing_amount.setter
    def closing_amount(self, closing_amount):
        """Sets the closing_amount of this PendingTransactionResponse.

        Closing amount for the transaction.  # noqa: E501

        :param closing_amount: The closing_amount of this PendingTransactionResponse.  # noqa: E501
        :type closing_amount: int
        """

        self._closing_amount = closing_amount

    @property
    def confirmed_round(self):
        """Gets the confirmed_round of this PendingTransactionResponse.  # noqa: E501

        The round where this transaction was confirmed, if present.  # noqa: E501

        :return: The confirmed_round of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._confirmed_round

    @confirmed_round.setter
    def confirmed_round(self, confirmed_round):
        """Sets the confirmed_round of this PendingTransactionResponse.

        The round where this transaction was confirmed, if present.  # noqa: E501

        :param confirmed_round: The confirmed_round of this PendingTransactionResponse.  # noqa: E501
        :type confirmed_round: int
        """

        self._confirmed_round = confirmed_round

    @property
    def global_state_delta(self):
        """Gets the global_state_delta of this PendingTransactionResponse.  # noqa: E501

        Global state key/value changes for the application being executed by this transaction.  # noqa: E501

        :return: The global_state_delta of this PendingTransactionResponse.  # noqa: E501
        :rtype: list[EvalDeltaKeyValue]
        """
        return self._global_state_delta

    @global_state_delta.setter
    def global_state_delta(self, global_state_delta):
        """Sets the global_state_delta of this PendingTransactionResponse.

        Global state key/value changes for the application being executed by this transaction.  # noqa: E501

        :param global_state_delta: The global_state_delta of this PendingTransactionResponse.  # noqa: E501
        :type global_state_delta: list[EvalDeltaKeyValue]
        """

        self._global_state_delta = global_state_delta

    @property
    def inner_txns(self):
        """Gets the inner_txns of this PendingTransactionResponse.  # noqa: E501

        Inner transactions produced by application execution.  # noqa: E501

        :return: The inner_txns of this PendingTransactionResponse.  # noqa: E501
        :rtype: list[PendingTransactionResponse]
        """
        return self._inner_txns

    @inner_txns.setter
    def inner_txns(self, inner_txns):
        """Sets the inner_txns of this PendingTransactionResponse.

        Inner transactions produced by application execution.  # noqa: E501

        :param inner_txns: The inner_txns of this PendingTransactionResponse.  # noqa: E501
        :type inner_txns: list[PendingTransactionResponse]
        """

        self._inner_txns = inner_txns

    @property
    def local_state_delta(self):
        """Gets the local_state_delta of this PendingTransactionResponse.  # noqa: E501

        Local state key/value changes for the application being executed by this transaction.  # noqa: E501

        :return: The local_state_delta of this PendingTransactionResponse.  # noqa: E501
        :rtype: list[AccountStateDelta]
        """
        return self._local_state_delta

    @local_state_delta.setter
    def local_state_delta(self, local_state_delta):
        """Sets the local_state_delta of this PendingTransactionResponse.

        Local state key/value changes for the application being executed by this transaction.  # noqa: E501

        :param local_state_delta: The local_state_delta of this PendingTransactionResponse.  # noqa: E501
        :type local_state_delta: list[AccountStateDelta]
        """

        self._local_state_delta = local_state_delta

    @property
    def logs(self):
        """Gets the logs of this PendingTransactionResponse.  # noqa: E501

        Logs for the application being executed by this transaction.  # noqa: E501

        :return: The logs of this PendingTransactionResponse.  # noqa: E501
        :rtype: list[str]
        """
        return self._logs

    @logs.setter
    def logs(self, logs):
        """Sets the logs of this PendingTransactionResponse.

        Logs for the application being executed by this transaction.  # noqa: E501

        :param logs: The logs of this PendingTransactionResponse.  # noqa: E501
        :type logs: list[str]
        """

        self._logs = logs

    @property
    def pool_error(self):
        """Gets the pool_error of this PendingTransactionResponse.  # noqa: E501

        Indicates that the transaction was kicked out of this node's transaction pool (and specifies why that happened).  An empty string indicates the transaction wasn't kicked out of this node's txpool due to an error.  # noqa: E501

        :return: The pool_error of this PendingTransactionResponse.  # noqa: E501
        :rtype: str
        """
        return self._pool_error

    @pool_error.setter
    def pool_error(self, pool_error):
        """Sets the pool_error of this PendingTransactionResponse.

        Indicates that the transaction was kicked out of this node's transaction pool (and specifies why that happened).  An empty string indicates the transaction wasn't kicked out of this node's txpool due to an error.  # noqa: E501

        :param pool_error: The pool_error of this PendingTransactionResponse.  # noqa: E501
        :type pool_error: str
        """

        self._pool_error = pool_error

    @property
    def receiver_rewards(self):
        """Gets the receiver_rewards of this PendingTransactionResponse.  # noqa: E501

        Rewards in microalgos applied to the receiver account.  # noqa: E501

        :return: The receiver_rewards of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._receiver_rewards

    @receiver_rewards.setter
    def receiver_rewards(self, receiver_rewards):
        """Sets the receiver_rewards of this PendingTransactionResponse.

        Rewards in microalgos applied to the receiver account.  # noqa: E501

        :param receiver_rewards: The receiver_rewards of this PendingTransactionResponse.  # noqa: E501
        :type receiver_rewards: int
        """

        self._receiver_rewards = receiver_rewards

    @property
    def sender_rewards(self):
        """Gets the sender_rewards of this PendingTransactionResponse.  # noqa: E501

        Rewards in microalgos applied to the sender account.  # noqa: E501

        :return: The sender_rewards of this PendingTransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._sender_rewards

    @sender_rewards.setter
    def sender_rewards(self, sender_rewards):
        """Sets the sender_rewards of this PendingTransactionResponse.

        Rewards in microalgos applied to the sender account.  # noqa: E501

        :param sender_rewards: The sender_rewards of this PendingTransactionResponse.  # noqa: E501
        :type sender_rewards: int
        """

        self._sender_rewards = sender_rewards

    @property
    def txn(self):
        """Gets the txn of this PendingTransactionResponse.  # noqa: E501

        The raw signed transaction.  # noqa: E501

        :return: The txn of this PendingTransactionResponse.  # noqa: E501
        :rtype: object
        """
        return self._txn

    @txn.setter
    def txn(self, txn):
        """Sets the txn of this PendingTransactionResponse.

        The raw signed transaction.  # noqa: E501

        :param txn: The txn of this PendingTransactionResponse.  # noqa: E501
        :type txn: object
        """

        self._txn = txn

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
        if not isinstance(other, PendingTransactionResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, PendingTransactionResponse):
            return True

        return self.dictify() != other.dictify()
