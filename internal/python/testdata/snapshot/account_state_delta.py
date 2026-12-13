# coding: utf-8


import pprint


class AccountStateDelta(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"address": "str", "delta": "list[EvalDeltaKeyValue]"}

    attribute_map = {"address": "address", "delta": "delta"}

    def __init__(self, *, address=None, delta=None):  # noqa: E501
        """AccountStateDelta - a model defined in OpenAPI"""  # noqa: E501

        self._address = None
        self._delta = None

        self.address = address
        self.delta = delta

    @property
    def address(self):
        """Gets the address of this AccountStateDelta.  # noqa: E501



        :return: The address of this AccountStateDelta.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this AccountStateDelta.



        :param address: The address of this AccountStateDelta.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def delta(self):
        """Gets the delta of this AccountStateDelta.  # noqa: E501

        Application state delta.  # noqa: E501

        :return: The delta of this AccountStateDelta.  # noqa: E501
        :rtype: list[EvalDeltaKeyValue]
        """
        return self._delta

    @delta.setter
    def delta(self, delta):
        """Sets the delta of this AccountStateDelta.

        Application state delta.  # noqa: E501

        :param delta: The delta of this AccountStateDelta.  # noqa: E501
        :type delta: list[EvalDeltaKeyValue]
        """

        self._delta = delta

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
        if not isinstance(other, AccountStateDelta):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountStateDelta):
            return True

        return self.dictify() != other.dictify()
