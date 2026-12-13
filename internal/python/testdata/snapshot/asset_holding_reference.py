# coding: utf-8


import pprint


class AssetHoldingReference(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"account": "str", "asset": "int"}

    attribute_map = {"account": "account", "asset": "asset"}

    def __init__(self, *, account=None, asset=None):  # noqa: E501
        """AssetHoldingReference - a model defined in OpenAPI"""  # noqa: E501

        self._account = None
        self._asset = None

        self.account = account
        self.asset = asset

    @property
    def account(self):
        """Gets the account of this AssetHoldingReference.  # noqa: E501

        Address of the account holding the asset.  # noqa: E501

        :return: The account of this AssetHoldingReference.  # noqa: E501
        :rtype: str
        """
        return self._account

    @account.setter
    def account(self, account):
        """Sets the account of this AssetHoldingReference.

        Address of the account holding the asset.  # noqa: E501

        :param account: The account of this AssetHoldingReference.  # noqa: E501
        :type account: str
        """

        self._account = account

    @property
    def asset(self):
        """Gets the asset of this AssetHoldingReference.  # noqa: E501

        Asset ID of the holding.  # noqa: E501

        :return: The asset of this AssetHoldingReference.  # noqa: E501
        :rtype: int
        """
        return self._asset

    @asset.setter
    def asset(self, asset):
        """Sets the asset of this AssetHoldingReference.

        Asset ID of the holding.  # noqa: E501

        :param asset: The asset of this AssetHoldingReference.  # noqa: E501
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
        if not isinstance(other, AssetHoldingReference):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AssetHoldingReference):
            return True

        return self.dictify() != other.dictify()
