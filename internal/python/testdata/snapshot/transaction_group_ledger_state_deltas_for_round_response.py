# coding: utf-8


import pprint


class TransactionGroupLedgerStateDeltasForRoundResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"deltas": "list[LedgerStateDeltaForTransactionGroup]"}

    attribute_map = {"deltas": "Deltas"}

    def __init__(self, *, deltas=None):  # noqa: E501
        """TransactionGroupLedgerStateDeltasForRoundResponse - a model defined in OpenAPI"""  # noqa: E501

        self._deltas = None

        self.deltas = deltas

    @property
    def deltas(self):
        """Gets the deltas of this TransactionGroupLedgerStateDeltasForRoundResponse.  # noqa: E501



        :return: The deltas of this TransactionGroupLedgerStateDeltasForRoundResponse.  # noqa: E501
        :rtype: list[LedgerStateDeltaForTransactionGroup]
        """
        return self._deltas

    @deltas.setter
    def deltas(self, deltas):
        """Sets the deltas of this TransactionGroupLedgerStateDeltasForRoundResponse.



        :param deltas: The deltas of this TransactionGroupLedgerStateDeltasForRoundResponse.  # noqa: E501
        :type deltas: list[LedgerStateDeltaForTransactionGroup]
        """

        self._deltas = deltas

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
        if not isinstance(
            other, TransactionGroupLedgerStateDeltasForRoundResponse
        ):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(
            other, TransactionGroupLedgerStateDeltasForRoundResponse
        ):
            return True

        return self.dictify() != other.dictify()
