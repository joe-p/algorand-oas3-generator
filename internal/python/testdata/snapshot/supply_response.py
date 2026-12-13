# coding: utf-8


import pprint


class SupplyResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "current_round": "int",
        "online_money": "int",
        "online_stake": "int",
        "total_money": "int",
    }

    attribute_map = {
        "current_round": "current_round",
        "online_money": "online-money",
        "online_stake": "online-stake",
        "total_money": "total-money",
    }

    def __init__(
        self,
        *,
        current_round=None,
        online_money=None,
        online_stake=None,
        total_money=None,
    ):  # noqa: E501
        """SupplyResponse - a model defined in OpenAPI"""  # noqa: E501

        self._current_round = None
        self._online_money = None
        self._online_stake = None
        self._total_money = None

        self.current_round = current_round
        self.online_money = online_money
        self.online_stake = online_stake
        self.total_money = total_money

    @property
    def current_round(self):
        """Gets the current_round of this SupplyResponse.  # noqa: E501

        Round  # noqa: E501

        :return: The current_round of this SupplyResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this SupplyResponse.

        Round  # noqa: E501

        :param current_round: The current_round of this SupplyResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

    @property
    def online_money(self):
        """Gets the online_money of this SupplyResponse.  # noqa: E501

        Total stake held by accounts with status Online at current_round, including those whose participation keys have expired but have not yet been marked offline.  # noqa: E501

        :return: The online_money of this SupplyResponse.  # noqa: E501
        :rtype: int
        """
        return self._online_money

    @online_money.setter
    def online_money(self, online_money):
        """Sets the online_money of this SupplyResponse.

        Total stake held by accounts with status Online at current_round, including those whose participation keys have expired but have not yet been marked offline.  # noqa: E501

        :param online_money: The online_money of this SupplyResponse.  # noqa: E501
        :type online_money: int
        """

        self._online_money = online_money

    @property
    def online_stake(self):
        """Gets the online_stake of this SupplyResponse.  # noqa: E501

        Online stake used by agreement to vote for current_round, excluding accounts whose participation keys have expired.  # noqa: E501

        :return: The online_stake of this SupplyResponse.  # noqa: E501
        :rtype: int
        """
        return self._online_stake

    @online_stake.setter
    def online_stake(self, online_stake):
        """Sets the online_stake of this SupplyResponse.

        Online stake used by agreement to vote for current_round, excluding accounts whose participation keys have expired.  # noqa: E501

        :param online_stake: The online_stake of this SupplyResponse.  # noqa: E501
        :type online_stake: int
        """

        self._online_stake = online_stake

    @property
    def total_money(self):
        """Gets the total_money of this SupplyResponse.  # noqa: E501

        TotalMoney  # noqa: E501

        :return: The total_money of this SupplyResponse.  # noqa: E501
        :rtype: int
        """
        return self._total_money

    @total_money.setter
    def total_money(self, total_money):
        """Sets the total_money of this SupplyResponse.

        TotalMoney  # noqa: E501

        :param total_money: The total_money of this SupplyResponse.  # noqa: E501
        :type total_money: int
        """

        self._total_money = total_money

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
        if not isinstance(other, SupplyResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SupplyResponse):
            return True

        return self.dictify() != other.dictify()
