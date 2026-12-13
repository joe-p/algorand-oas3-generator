# coding: utf-8


import pprint


class AccountResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"account": "Account", "current_round": "int"}

    attribute_map = {"account": "account", "current_round": "current-round"}

    def __init__(self, *, account=None, current_round=None):  # noqa: E501
        """AccountResponse - a model defined in OpenAPI"""  # noqa: E501

        self._account = None
        self._current_round = None

        self.account = account
        self.current_round = current_round

    @property
    def account(self):
        """Gets the account of this AccountResponse.  # noqa: E501

        Account information at a given round.  Definition: data/basics/userBalance.go : AccountData  # noqa: E501

        :return: The account of this AccountResponse.  # noqa: E501
        :rtype: Account
        """
        return self._account

    @account.setter
    def account(self, account):
        """Sets the account of this AccountResponse.

        Account information at a given round.  Definition: data/basics/userBalance.go : AccountData  # noqa: E501

        :param account: The account of this AccountResponse.  # noqa: E501
        :type account: Account
        """

        self._account = account

    @property
    def current_round(self):
        """Gets the current_round of this AccountResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this AccountResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this AccountResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this AccountResponse.  # noqa: E501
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
        if not isinstance(other, AccountResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountResponse):
            return True

        return self.dictify() != other.dictify()
