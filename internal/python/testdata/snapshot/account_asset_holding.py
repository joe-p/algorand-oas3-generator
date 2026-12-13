# coding: utf-8


import pprint


class AccountAssetHolding(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "asset_holding": "AssetHolding",
        "asset_params": "AssetParams",
    }

    attribute_map = {
        "asset_holding": "asset-holding",
        "asset_params": "asset-params",
    }

    def __init__(self, *, asset_holding=None, asset_params=None):  # noqa: E501
        """AccountAssetHolding - a model defined in OpenAPI"""  # noqa: E501

        self._asset_holding = None
        self._asset_params = None

        self.asset_holding = asset_holding
        if asset_params is not None:
            self.asset_params = asset_params

    @property
    def asset_holding(self):
        """Gets the asset_holding of this AccountAssetHolding.  # noqa: E501

        \\[asset\\] Details about the asset held by this account.  The raw account uses `AssetHolding` for this type.  # noqa: E501

        :return: The asset_holding of this AccountAssetHolding.  # noqa: E501
        :rtype: AssetHolding
        """
        return self._asset_holding

    @asset_holding.setter
    def asset_holding(self, asset_holding):
        """Sets the asset_holding of this AccountAssetHolding.

        \\[asset\\] Details about the asset held by this account.  The raw account uses `AssetHolding` for this type.  # noqa: E501

        :param asset_holding: The asset_holding of this AccountAssetHolding.  # noqa: E501
        :type asset_holding: AssetHolding
        """

        self._asset_holding = asset_holding

    @property
    def asset_params(self):
        """Gets the asset_params of this AccountAssetHolding.  # noqa: E501

        \\[apar\\] parameters of the asset held by this account.  The raw account uses `AssetParams` for this type.  # noqa: E501

        :return: The asset_params of this AccountAssetHolding.  # noqa: E501
        :rtype: AssetParams
        """
        return self._asset_params

    @asset_params.setter
    def asset_params(self, asset_params):
        """Sets the asset_params of this AccountAssetHolding.

        \\[apar\\] parameters of the asset held by this account.  The raw account uses `AssetParams` for this type.  # noqa: E501

        :param asset_params: The asset_params of this AccountAssetHolding.  # noqa: E501
        :type asset_params: AssetParams
        """

        self._asset_params = asset_params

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
        if not isinstance(other, AccountAssetHolding):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountAssetHolding):
            return True

        return self.dictify() != other.dictify()
