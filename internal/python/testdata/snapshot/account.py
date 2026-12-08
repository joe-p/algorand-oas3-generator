# coding: utf-8


import pprint


class Account(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "status": "str",
        "address": "str",
        "retired": "str",
        "amount": "int",
        "args": "list[str]",
        "assets": "list[AssetHolding]",
        "auth_addr": "str",
        "key_value": "list[TealKeyValue]",
        "last_proposed": "int",
        "participation": "AccountParticipation",
        "pending": "object",
        "txn_id": "str",
    }

    attribute_map = {
        "status": "status",
        "address": "address",
        "retired": "retired",
        "amount": "amount",
        "args": "args",
        "assets": "assets",
        "auth_addr": "auth-addr",
        "key_value": "key-value",
        "last_proposed": "last-proposed",
        "participation": "participation",
        "pending": "pending",
        "txn_id": "txn-id",
    }

    def __init__(
        self,
        status=None,
        address=None,
        retired=None,
        amount=None,
        *,
        args=None,
        assets=None,
        auth_addr=None,
        key_value=None,
        last_proposed=None,
        participation=None,
        pending=None,
        txn_id=None,
    ):  # noqa: E501
        """Account - a model defined in OpenAPI"""  # noqa: E501

        self._status = None
        self._address = None
        self._retired = None
        self._amount = None
        self._args = None
        self._assets = None
        self._auth_addr = None
        self._key_value = None
        self._last_proposed = None
        self._participation = None
        self._pending = None
        self._txn_id = None

        if status is not None:
            self.status = status
        self.address = address
        if retired is not None:
            self.retired = retired
        self.amount = amount
        if args is not None:
            self.args = args
        if assets is not None:
            self.assets = assets
        if auth_addr is not None:
            self.auth_addr = auth_addr
        if key_value is not None:
            self.key_value = key_value
        if last_proposed is not None:
            self.last_proposed = last_proposed
        if participation is not None:
            self.participation = participation
        if pending is not None:
            self.pending = pending
        self.txn_id = txn_id

    @property
    def status(self):
        """Gets the status of this Account.  # noqa: E501

        delegation status  # noqa: E501

        :return: The status of this Account.  # noqa: E501
        :rtype: str
        """
        return self._status

    @status.setter
    def status(self, status):
        """Sets the status of this Account.

        delegation status  # noqa: E501

        :param status: The status of this Account.  # noqa: E501
        :type status: str
        """
        allowed_values = ["Offline", "Online"]  # noqa: E501
        if status not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `status` ({0}), must be one of {1}".format(  # noqa: E501
                    status, allowed_values
                )
            )

        self._status = status

    @property
    def address(self):
        """Gets the address of this Account.  # noqa: E501

        the account public key  # noqa: E501

        :return: The address of this Account.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this Account.

        the account public key  # noqa: E501

        :param address: The address of this Account.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def retired(self):
        """Gets the retired of this Account.  # noqa: E501

        A property the spec dropped.  # noqa: E501

        :return: The retired of this Account.  # noqa: E501
        :rtype: str
        """
        return self._retired

    @retired.setter
    def retired(self, retired):
        """Sets the retired of this Account.

        A property the spec dropped.  # noqa: E501

        :param retired: The retired of this Account.  # noqa: E501
        :type retired: str
        """

        self._retired = retired

    @property
    def amount(self):
        """Gets the amount of this Account.  # noqa: E501

        \\[algo\\] total number of MicroAlgos in the account  # noqa: E501

        :return: The amount of this Account.  # noqa: E501
        :rtype: int
        """
        return self._amount

    @amount.setter
    def amount(self, amount):
        """Sets the amount of this Account.

        \\[algo\\] total number of MicroAlgos in the account  # noqa: E501

        :param amount: The amount of this Account.  # noqa: E501
        :type amount: int
        """

        self._amount = amount

    @property
    def args(self):
        """Gets the args of this Account.  # noqa: E501

        byte arguments  # noqa: E501

        :return: The args of this Account.  # noqa: E501
        :rtype: list[str]
        """
        return self._args

    @args.setter
    def args(self, args):
        """Sets the args of this Account.

        byte arguments  # noqa: E501

        :param args: The args of this Account.  # noqa: E501
        :type args: list[str]
        """

        self._args = args

    @property
    def assets(self):
        """Gets the assets of this Account.  # noqa: E501

        assets held  # noqa: E501

        :return: The assets of this Account.  # noqa: E501
        :rtype: list[AssetHolding]
        """
        return self._assets

    @assets.setter
    def assets(self, assets):
        """Sets the assets of this Account.

        assets held  # noqa: E501

        :param assets: The assets of this Account.  # noqa: E501
        :type assets: list[AssetHolding]
        """

        self._assets = assets

    @property
    def auth_addr(self):
        """Gets the auth_addr of this Account.  # noqa: E501

        the address against which signing should be checked  # noqa: E501

        :return: The auth_addr of this Account.  # noqa: E501
        :rtype: str
        """
        return self._auth_addr

    @auth_addr.setter
    def auth_addr(self, auth_addr):
        """Sets the auth_addr of this Account.

        the address against which signing should be checked  # noqa: E501

        :param auth_addr: The auth_addr of this Account.  # noqa: E501
        :type auth_addr: str
        """

        self._auth_addr = auth_addr

    @property
    def key_value(self):
        """Gets the key_value of this Account.  # noqa: E501

        a key-value store  # noqa: E501

        :return: The key_value of this Account.  # noqa: E501
        :rtype: list[TealKeyValue]
        """
        return self._key_value

    @key_value.setter
    def key_value(self, key_value):
        """Sets the key_value of this Account.

        a key-value store  # noqa: E501

        :param key_value: The key_value of this Account.  # noqa: E501
        :type key_value: list[TealKeyValue]
        """

        self._key_value = key_value

    @property
    def last_proposed(self):
        """Gets the last_proposed of this Account.  # noqa: E501

        last proposed round  # noqa: E501

        :return: The last_proposed of this Account.  # noqa: E501
        :rtype: int
        """
        return self._last_proposed

    @last_proposed.setter
    def last_proposed(self, last_proposed):
        """Sets the last_proposed of this Account.

        last proposed round  # noqa: E501

        :param last_proposed: The last_proposed of this Account.  # noqa: E501
        :type last_proposed: int
        """

        self._last_proposed = last_proposed

    @property
    def participation(self):
        """Gets the participation of this Account.  # noqa: E501

        participation keys  # noqa: E501

        :return: The participation of this Account.  # noqa: E501
        :rtype: AccountParticipation
        """
        return self._participation

    @participation.setter
    def participation(self, participation):
        """Sets the participation of this Account.

        participation keys  # noqa: E501

        :param participation: The participation of this Account.  # noqa: E501
        :type participation: AccountParticipation
        """

        self._participation = participation

    @property
    def pending(self):
        """Gets the pending of this Account.  # noqa: E501

        a pending transaction  # noqa: E501

        :return: The pending of this Account.  # noqa: E501
        :rtype: object
        """
        return self._pending

    @pending.setter
    def pending(self, pending):
        """Sets the pending of this Account.

        a pending transaction  # noqa: E501

        :param pending: The pending of this Account.  # noqa: E501
        :type pending: object
        """

        self._pending = pending

    @property
    def txn_id(self):
        """Gets the txn_id of this Account.  # noqa: E501

        a transaction id  # noqa: E501

        :return: The txn_id of this Account.  # noqa: E501
        :rtype: str
        """
        return self._txn_id

    @txn_id.setter
    def txn_id(self, txn_id):
        """Sets the txn_id of this Account.

        a transaction id  # noqa: E501

        :param txn_id: The txn_id of this Account.  # noqa: E501
        :type txn_id: str
        """

        self._txn_id = txn_id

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
        if not isinstance(other, Account):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Account):
            return True

        return self.dictify() != other.dictify()
