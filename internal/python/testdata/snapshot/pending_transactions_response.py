# coding: utf-8


import pprint


class PendingTransactionsResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "top_transactions": "list[object]",
        "total_transactions": "int",
    }

    attribute_map = {
        "top_transactions": "top-transactions",
        "total_transactions": "total-transactions",
    }

    def __init__(
        self, *, top_transactions=None, total_transactions=None
    ):  # noqa: E501
        """PendingTransactionsResponse - a model defined in OpenAPI"""  # noqa: E501

        self._top_transactions = None
        self._total_transactions = None

        self.top_transactions = top_transactions
        self.total_transactions = total_transactions

    @property
    def top_transactions(self):
        """Gets the top_transactions of this PendingTransactionsResponse.  # noqa: E501

        An array of signed transaction objects.  # noqa: E501

        :return: The top_transactions of this PendingTransactionsResponse.  # noqa: E501
        :rtype: list[object]
        """
        return self._top_transactions

    @top_transactions.setter
    def top_transactions(self, top_transactions):
        """Sets the top_transactions of this PendingTransactionsResponse.

        An array of signed transaction objects.  # noqa: E501

        :param top_transactions: The top_transactions of this PendingTransactionsResponse.  # noqa: E501
        :type top_transactions: list[object]
        """

        self._top_transactions = top_transactions

    @property
    def total_transactions(self):
        """Gets the total_transactions of this PendingTransactionsResponse.  # noqa: E501

        Total number of transactions in the pool.  # noqa: E501

        :return: The total_transactions of this PendingTransactionsResponse.  # noqa: E501
        :rtype: int
        """
        return self._total_transactions

    @total_transactions.setter
    def total_transactions(self, total_transactions):
        """Sets the total_transactions of this PendingTransactionsResponse.

        Total number of transactions in the pool.  # noqa: E501

        :param total_transactions: The total_transactions of this PendingTransactionsResponse.  # noqa: E501
        :type total_transactions: int
        """

        self._total_transactions = total_transactions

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
        if not isinstance(other, PendingTransactionsResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, PendingTransactionsResponse):
            return True

        return self.dictify() != other.dictify()
