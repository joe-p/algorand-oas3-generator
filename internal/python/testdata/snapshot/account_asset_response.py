# coding: utf-8


import pprint


class AccountAssetResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "asset_holding": "AssetHolding",
        "created_asset": "AssetParams",
        "round": "int",
    }

    attribute_map = {
        "asset_holding": "asset-holding",
        "created_asset": "created-asset",
        "round": "round",
    }

    def __init__(
        self, *, asset_holding=None, created_asset=None, round=None
    ):  # noqa: E501
        """AccountAssetResponse - a model defined in OpenAPI"""  # noqa: E501

        self._asset_holding = None
        self._created_asset = None
        self._round = None

        if asset_holding is not None:
            self.asset_holding = asset_holding
        if created_asset is not None:
            self.created_asset = created_asset
        self.round = round

    @property
    def asset_holding(self):
        """Gets the asset_holding of this AccountAssetResponse.  # noqa: E501

        \\[asset\\] Details about the asset held by this account.  The raw account uses `AssetHolding` for this type.  # noqa: E501

        :return: The asset_holding of this AccountAssetResponse.  # noqa: E501
        :rtype: AssetHolding
        """
        return self._asset_holding

    @asset_holding.setter
    def asset_holding(self, asset_holding):
        """Sets the asset_holding of this AccountAssetResponse.

        \\[asset\\] Details about the asset held by this account.  The raw account uses `AssetHolding` for this type.  # noqa: E501

        :param asset_holding: The asset_holding of this AccountAssetResponse.  # noqa: E501
        :type asset_holding: AssetHolding
        """

        self._asset_holding = asset_holding

    @property
    def created_asset(self):
        """Gets the created_asset of this AccountAssetResponse.  # noqa: E501

        \\[apar\\] parameters of the asset created by this account.  The raw account uses `AssetParams` for this type.  # noqa: E501

        :return: The created_asset of this AccountAssetResponse.  # noqa: E501
        :rtype: AssetParams
        """
        return self._created_asset

    @created_asset.setter
    def created_asset(self, created_asset):
        """Sets the created_asset of this AccountAssetResponse.

        \\[apar\\] parameters of the asset created by this account.  The raw account uses `AssetParams` for this type.  # noqa: E501

        :param created_asset: The created_asset of this AccountAssetResponse.  # noqa: E501
        :type created_asset: AssetParams
        """

        self._created_asset = created_asset

    @property
    def round(self):
        """Gets the round of this AccountAssetResponse.  # noqa: E501

        The round for which this information is relevant.  # noqa: E501

        :return: The round of this AccountAssetResponse.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this AccountAssetResponse.

        The round for which this information is relevant.  # noqa: E501

        :param round: The round of this AccountAssetResponse.  # noqa: E501
        :type round: int
        """

        self._round = round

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
        if not isinstance(other, AccountAssetResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountAssetResponse):
            return True

        return self.dictify() != other.dictify()
