# coding: utf-8


import pprint


class TransactionParametersResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "consensus_version": "str",
        "fee": "int",
        "genesis_hash": "str",
        "genesis_id": "str",
        "last_round": "int",
        "min_fee": "int",
    }

    attribute_map = {
        "consensus_version": "consensus-version",
        "fee": "fee",
        "genesis_hash": "genesis-hash",
        "genesis_id": "genesis-id",
        "last_round": "last-round",
        "min_fee": "min-fee",
    }

    def __init__(
        self,
        *,
        consensus_version=None,
        fee=None,
        genesis_hash=None,
        genesis_id=None,
        last_round=None,
        min_fee=None,
    ):  # noqa: E501
        """TransactionParametersResponse - a model defined in OpenAPI"""  # noqa: E501

        self._consensus_version = None
        self._fee = None
        self._genesis_hash = None
        self._genesis_id = None
        self._last_round = None
        self._min_fee = None

        self.consensus_version = consensus_version
        self.fee = fee
        self.genesis_hash = genesis_hash
        self.genesis_id = genesis_id
        self.last_round = last_round
        self.min_fee = min_fee

    @property
    def consensus_version(self):
        """Gets the consensus_version of this TransactionParametersResponse.  # noqa: E501

        ConsensusVersion indicates the consensus protocol version as of LastRound.  # noqa: E501

        :return: The consensus_version of this TransactionParametersResponse.  # noqa: E501
        :rtype: str
        """
        return self._consensus_version

    @consensus_version.setter
    def consensus_version(self, consensus_version):
        """Sets the consensus_version of this TransactionParametersResponse.

        ConsensusVersion indicates the consensus protocol version as of LastRound.  # noqa: E501

        :param consensus_version: The consensus_version of this TransactionParametersResponse.  # noqa: E501
        :type consensus_version: str
        """

        self._consensus_version = consensus_version

    @property
    def fee(self):
        """Gets the fee of this TransactionParametersResponse.  # noqa: E501

        Fee is the suggested transaction fee Fee is in units of micro-Algos per byte. Fee may fall to zero but transactions must still have a fee of at least MinTxnFee for the current network protocol.  # noqa: E501

        :return: The fee of this TransactionParametersResponse.  # noqa: E501
        :rtype: int
        """
        return self._fee

    @fee.setter
    def fee(self, fee):
        """Sets the fee of this TransactionParametersResponse.

        Fee is the suggested transaction fee Fee is in units of micro-Algos per byte. Fee may fall to zero but transactions must still have a fee of at least MinTxnFee for the current network protocol.  # noqa: E501

        :param fee: The fee of this TransactionParametersResponse.  # noqa: E501
        :type fee: int
        """

        self._fee = fee

    @property
    def genesis_hash(self):
        """Gets the genesis_hash of this TransactionParametersResponse.  # noqa: E501

        GenesisHash is the hash of the genesis block.  # noqa: E501

        :return: The genesis_hash of this TransactionParametersResponse.  # noqa: E501
        :rtype: str
        """
        return self._genesis_hash

    @genesis_hash.setter
    def genesis_hash(self, genesis_hash):
        """Sets the genesis_hash of this TransactionParametersResponse.

        GenesisHash is the hash of the genesis block.  # noqa: E501

        :param genesis_hash: The genesis_hash of this TransactionParametersResponse.  # noqa: E501
        :type genesis_hash: str
        """

        self._genesis_hash = genesis_hash

    @property
    def genesis_id(self):
        """Gets the genesis_id of this TransactionParametersResponse.  # noqa: E501

        GenesisID is an ID listed in the genesis block.  # noqa: E501

        :return: The genesis_id of this TransactionParametersResponse.  # noqa: E501
        :rtype: str
        """
        return self._genesis_id

    @genesis_id.setter
    def genesis_id(self, genesis_id):
        """Sets the genesis_id of this TransactionParametersResponse.

        GenesisID is an ID listed in the genesis block.  # noqa: E501

        :param genesis_id: The genesis_id of this TransactionParametersResponse.  # noqa: E501
        :type genesis_id: str
        """

        self._genesis_id = genesis_id

    @property
    def last_round(self):
        """Gets the last_round of this TransactionParametersResponse.  # noqa: E501

        LastRound indicates the last round seen  # noqa: E501

        :return: The last_round of this TransactionParametersResponse.  # noqa: E501
        :rtype: int
        """
        return self._last_round

    @last_round.setter
    def last_round(self, last_round):
        """Sets the last_round of this TransactionParametersResponse.

        LastRound indicates the last round seen  # noqa: E501

        :param last_round: The last_round of this TransactionParametersResponse.  # noqa: E501
        :type last_round: int
        """

        self._last_round = last_round

    @property
    def min_fee(self):
        """Gets the min_fee of this TransactionParametersResponse.  # noqa: E501

        The minimum transaction fee (not per byte) required for the txn to validate for the current network protocol.  # noqa: E501

        :return: The min_fee of this TransactionParametersResponse.  # noqa: E501
        :rtype: int
        """
        return self._min_fee

    @min_fee.setter
    def min_fee(self, min_fee):
        """Sets the min_fee of this TransactionParametersResponse.

        The minimum transaction fee (not per byte) required for the txn to validate for the current network protocol.  # noqa: E501

        :param min_fee: The min_fee of this TransactionParametersResponse.  # noqa: E501
        :type min_fee: int
        """

        self._min_fee = min_fee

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
        if not isinstance(other, TransactionParametersResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionParametersResponse):
            return True

        return self.dictify() != other.dictify()
