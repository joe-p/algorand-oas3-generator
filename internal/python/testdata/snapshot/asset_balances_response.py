# coding: utf-8


import pprint


class AssetBalancesResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "balances": "list[MiniAssetHolding]",
        "current_round": "int",
        "next_token": "str",
    }

    attribute_map = {
        "balances": "balances",
        "current_round": "current-round",
        "next_token": "next-token",
    }

    def __init__(
        self, *, balances=None, current_round=None, next_token=None
    ):  # noqa: E501
        """AssetBalancesResponse - a model defined in OpenAPI"""  # noqa: E501

        self._balances = None
        self._current_round = None
        self._next_token = None

        self.balances = balances
        self.current_round = current_round
        if next_token is not None:
            self.next_token = next_token

    @property
    def balances(self):
        """Gets the balances of this AssetBalancesResponse.  # noqa: E501



        :return: The balances of this AssetBalancesResponse.  # noqa: E501
        :rtype: list[MiniAssetHolding]
        """
        return self._balances

    @balances.setter
    def balances(self, balances):
        """Sets the balances of this AssetBalancesResponse.



        :param balances: The balances of this AssetBalancesResponse.  # noqa: E501
        :type balances: list[MiniAssetHolding]
        """

        self._balances = balances

    @property
    def current_round(self):
        """Gets the current_round of this AssetBalancesResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this AssetBalancesResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this AssetBalancesResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this AssetBalancesResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

    @property
    def next_token(self):
        """Gets the next_token of this AssetBalancesResponse.  # noqa: E501

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :return: The next_token of this AssetBalancesResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_token

    @next_token.setter
    def next_token(self, next_token):
        """Sets the next_token of this AssetBalancesResponse.

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :param next_token: The next_token of this AssetBalancesResponse.  # noqa: E501
        :type next_token: str
        """

        self._next_token = next_token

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
        if not isinstance(other, AssetBalancesResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AssetBalancesResponse):
            return True

        return self.dictify() != other.dictify()
