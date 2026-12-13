# coding: utf-8


import pprint


class HoldingRef(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"address": "str", "asset": "int"}

    attribute_map = {"address": "address", "asset": "asset"}

    def __init__(self, *, address=None, asset=None):  # noqa: E501
        """HoldingRef - a model defined in OpenAPI"""  # noqa: E501

        self._address = None
        self._asset = None

        self.address = address
        self.asset = asset

    @property
    def address(self):
        """Gets the address of this HoldingRef.  # noqa: E501

        \\[d\\] Address in access list, or the sender of the transaction.  # noqa: E501

        :return: The address of this HoldingRef.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this HoldingRef.

        \\[d\\] Address in access list, or the sender of the transaction.  # noqa: E501

        :param address: The address of this HoldingRef.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def asset(self):
        """Gets the asset of this HoldingRef.  # noqa: E501

        \\[s\\] Asset ID for asset in access list.  # noqa: E501

        :return: The asset of this HoldingRef.  # noqa: E501
        :rtype: int
        """
        return self._asset

    @asset.setter
    def asset(self, asset):
        """Sets the asset of this HoldingRef.

        \\[s\\] Asset ID for asset in access list.  # noqa: E501

        :param asset: The asset of this HoldingRef.  # noqa: E501
        :type asset: int
        """

        self._asset = asset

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
        if not isinstance(other, HoldingRef):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, HoldingRef):
            return True

        return self.dictify() != other.dictify()
