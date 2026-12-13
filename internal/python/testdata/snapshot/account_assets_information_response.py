# coding: utf-8


import pprint


class AccountAssetsInformationResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "asset_holdings": "list[AccountAssetHolding]",
        "next_token": "str",
        "round": "int",
    }

    attribute_map = {
        "asset_holdings": "asset-holdings",
        "next_token": "next-token",
        "round": "round",
    }

    def __init__(
        self, *, asset_holdings=None, next_token=None, round=None
    ):  # noqa: E501
        """AccountAssetsInformationResponse - a model defined in OpenAPI"""  # noqa: E501

        self._asset_holdings = None
        self._next_token = None
        self._round = None

        if asset_holdings is not None:
            self.asset_holdings = asset_holdings
        if next_token is not None:
            self.next_token = next_token
        self.round = round

    @property
    def asset_holdings(self):
        """Gets the asset_holdings of this AccountAssetsInformationResponse.  # noqa: E501



        :return: The asset_holdings of this AccountAssetsInformationResponse.  # noqa: E501
        :rtype: list[AccountAssetHolding]
        """
        return self._asset_holdings

    @asset_holdings.setter
    def asset_holdings(self, asset_holdings):
        """Sets the asset_holdings of this AccountAssetsInformationResponse.



        :param asset_holdings: The asset_holdings of this AccountAssetsInformationResponse.  # noqa: E501
        :type asset_holdings: list[AccountAssetHolding]
        """

        self._asset_holdings = asset_holdings

    @property
    def next_token(self):
        """Gets the next_token of this AccountAssetsInformationResponse.  # noqa: E501

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :return: The next_token of this AccountAssetsInformationResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_token

    @next_token.setter
    def next_token(self, next_token):
        """Sets the next_token of this AccountAssetsInformationResponse.

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :param next_token: The next_token of this AccountAssetsInformationResponse.  # noqa: E501
        :type next_token: str
        """

        self._next_token = next_token

    @property
    def round(self):
        """Gets the round of this AccountAssetsInformationResponse.  # noqa: E501

        The round for which this information is relevant.  # noqa: E501

        :return: The round of this AccountAssetsInformationResponse.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this AccountAssetsInformationResponse.

        The round for which this information is relevant.  # noqa: E501

        :param round: The round of this AccountAssetsInformationResponse.  # noqa: E501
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
        if not isinstance(other, AccountAssetsInformationResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountAssetsInformationResponse):
            return True

        return self.dictify() != other.dictify()
