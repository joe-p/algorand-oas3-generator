# coding: utf-8


import pprint


class AssetResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"asset": "Asset", "current_round": "int"}

    attribute_map = {"asset": "asset", "current_round": "current-round"}

    def __init__(self, *, asset=None, current_round=None):  # noqa: E501
        """AssetResponse - a model defined in OpenAPI"""  # noqa: E501

        self._asset = None
        self._current_round = None

        self.asset = asset
        self.current_round = current_round

    @property
    def asset(self):
        """Gets the asset of this AssetResponse.  # noqa: E501

        Specifies both the unique identifier and the parameters for an asset  # noqa: E501

        :return: The asset of this AssetResponse.  # noqa: E501
        :rtype: Asset
        """
        return self._asset

    @asset.setter
    def asset(self, asset):
        """Sets the asset of this AssetResponse.

        Specifies both the unique identifier and the parameters for an asset  # noqa: E501

        :param asset: The asset of this AssetResponse.  # noqa: E501
        :type asset: Asset
        """

        self._asset = asset

    @property
    def current_round(self):
        """Gets the current_round of this AssetResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this AssetResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this AssetResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this AssetResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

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
        if not isinstance(other, AssetResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AssetResponse):
            return True

        return self.dictify() != other.dictify()
