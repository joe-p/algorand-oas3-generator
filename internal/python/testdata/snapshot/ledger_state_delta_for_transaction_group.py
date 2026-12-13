# coding: utf-8


import pprint


class LedgerStateDeltaForTransactionGroup(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"delta": "object", "ids": "list[str]"}

    attribute_map = {"delta": "Delta", "ids": "Ids"}

    def __init__(self, *, delta=None, ids=None):  # noqa: E501
        """LedgerStateDeltaForTransactionGroup - a model defined in OpenAPI"""  # noqa: E501

        self._delta = None
        self._ids = None

        self.delta = delta
        self.ids = ids

    @property
    def delta(self):
        """Gets the delta of this LedgerStateDeltaForTransactionGroup.  # noqa: E501

        Ledger StateDelta object describing the state changes for a round or transaction group.  # noqa: E501

        :return: The delta of this LedgerStateDeltaForTransactionGroup.  # noqa: E501
        :rtype: object
        """
        return self._delta

    @delta.setter
    def delta(self, delta):
        """Sets the delta of this LedgerStateDeltaForTransactionGroup.

        Ledger StateDelta object describing the state changes for a round or transaction group.  # noqa: E501

        :param delta: The delta of this LedgerStateDeltaForTransactionGroup.  # noqa: E501
        :type delta: object
        """

        self._delta = delta

    @property
    def ids(self):
        """Gets the ids of this LedgerStateDeltaForTransactionGroup.  # noqa: E501



        :return: The ids of this LedgerStateDeltaForTransactionGroup.  # noqa: E501
        :rtype: list[str]
        """
        return self._ids

    @ids.setter
    def ids(self, ids):
        """Sets the ids of this LedgerStateDeltaForTransactionGroup.



        :param ids: The ids of this LedgerStateDeltaForTransactionGroup.  # noqa: E501
        :type ids: list[str]
        """

        self._ids = ids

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
        if not isinstance(other, LedgerStateDeltaForTransactionGroup):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, LedgerStateDeltaForTransactionGroup):
            return True

        return self.dictify() != other.dictify()
