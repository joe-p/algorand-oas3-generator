# coding: utf-8


import pprint


class TransactionPayment(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "amount": "int",
        "close_amount": "int",
        "close_remainder_to": "str",
        "receiver": "str",
    }

    attribute_map = {
        "amount": "amount",
        "close_amount": "close-amount",
        "close_remainder_to": "close-remainder-to",
        "receiver": "receiver",
    }

    def __init__(
        self,
        *,
        amount=None,
        close_amount=None,
        close_remainder_to=None,
        receiver=None,
    ):  # noqa: E501
        """TransactionPayment - a model defined in OpenAPI"""  # noqa: E501

        self._amount = None
        self._close_amount = None
        self._close_remainder_to = None
        self._receiver = None

        self.amount = amount
        if close_amount is not None:
            self.close_amount = close_amount
        if close_remainder_to is not None:
            self.close_remainder_to = close_remainder_to
        self.receiver = receiver

    @property
    def amount(self):
        """Gets the amount of this TransactionPayment.  # noqa: E501

        \\[amt\\] number of MicroAlgos intended to be transferred.  # noqa: E501

        :return: The amount of this TransactionPayment.  # noqa: E501
        :rtype: int
        """
        return self._amount

    @amount.setter
    def amount(self, amount):
        """Sets the amount of this TransactionPayment.

        \\[amt\\] number of MicroAlgos intended to be transferred.  # noqa: E501

        :param amount: The amount of this TransactionPayment.  # noqa: E501
        :type amount: int
        """

        self._amount = amount

    @property
    def close_amount(self):
        """Gets the close_amount of this TransactionPayment.  # noqa: E501

        Number of MicroAlgos that were sent to the close-remainder-to address when closing the sender account.  # noqa: E501

        :return: The close_amount of this TransactionPayment.  # noqa: E501
        :rtype: int
        """
        return self._close_amount

    @close_amount.setter
    def close_amount(self, close_amount):
        """Sets the close_amount of this TransactionPayment.

        Number of MicroAlgos that were sent to the close-remainder-to address when closing the sender account.  # noqa: E501

        :param close_amount: The close_amount of this TransactionPayment.  # noqa: E501
        :type close_amount: int
        """

        self._close_amount = close_amount

    @property
    def close_remainder_to(self):
        """Gets the close_remainder_to of this TransactionPayment.  # noqa: E501

        \\[close\\] when set, indicates that the sending account should be closed and all remaining funds be transferred to this address.  # noqa: E501

        :return: The close_remainder_to of this TransactionPayment.  # noqa: E501
        :rtype: str
        """
        return self._close_remainder_to

    @close_remainder_to.setter
    def close_remainder_to(self, close_remainder_to):
        """Sets the close_remainder_to of this TransactionPayment.

        \\[close\\] when set, indicates that the sending account should be closed and all remaining funds be transferred to this address.  # noqa: E501

        :param close_remainder_to: The close_remainder_to of this TransactionPayment.  # noqa: E501
        :type close_remainder_to: str
        """

        self._close_remainder_to = close_remainder_to

    @property
    def receiver(self):
        """Gets the receiver of this TransactionPayment.  # noqa: E501

        \\[rcv\\] receiver's address.  # noqa: E501

        :return: The receiver of this TransactionPayment.  # noqa: E501
        :rtype: str
        """
        return self._receiver

    @receiver.setter
    def receiver(self, receiver):
        """Sets the receiver of this TransactionPayment.

        \\[rcv\\] receiver's address.  # noqa: E501

        :param receiver: The receiver of this TransactionPayment.  # noqa: E501
        :type receiver: str
        """

        self._receiver = receiver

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
        if not isinstance(other, TransactionPayment):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionPayment):
            return True

        return self.dictify() != other.dictify()
