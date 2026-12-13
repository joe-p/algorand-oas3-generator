# coding: utf-8


import pprint


class TransactionResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"current_round": "int", "transaction": "Transaction"}

    attribute_map = {
        "current_round": "current-round",
        "transaction": "transaction",
    }

    def __init__(self, *, current_round=None, transaction=None):  # noqa: E501
        """TransactionResponse - a model defined in OpenAPI"""  # noqa: E501

        self._current_round = None
        self._transaction = None

        self.current_round = current_round
        self.transaction = transaction

    @property
    def current_round(self):
        """Gets the current_round of this TransactionResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this TransactionResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this TransactionResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this TransactionResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

    @property
    def transaction(self):
        """Gets the transaction of this TransactionResponse.  # noqa: E501

        Contains all fields common to all transactions and serves as an envelope to all transactions type. Represents both regular and inner transactions.  Definition: data/transactions/signedtxn.go : SignedTxn data/transactions/transaction.go : Transaction  # noqa: E501

        :return: The transaction of this TransactionResponse.  # noqa: E501
        :rtype: Transaction
        """
        return self._transaction

    @transaction.setter
    def transaction(self, transaction):
        """Sets the transaction of this TransactionResponse.

        Contains all fields common to all transactions and serves as an envelope to all transactions type. Represents both regular and inner transactions.  Definition: data/transactions/signedtxn.go : SignedTxn data/transactions/transaction.go : Transaction  # noqa: E501

        :param transaction: The transaction of this TransactionResponse.  # noqa: E501
        :type transaction: Transaction
        """

        self._transaction = transaction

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
        if not isinstance(other, TransactionResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionResponse):
            return True

        return self.dictify() != other.dictify()
