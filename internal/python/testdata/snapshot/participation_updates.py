# coding: utf-8


import pprint


class ParticipationUpdates(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "absent_participation_accounts": "list[str]",
        "expired_participation_accounts": "list[str]",
    }

    attribute_map = {
        "absent_participation_accounts": "absent-participation-accounts",
        "expired_participation_accounts": "expired-participation-accounts",
    }

    def __init__(
        self,
        *,
        absent_participation_accounts=None,
        expired_participation_accounts=None,
    ):  # noqa: E501
        """ParticipationUpdates - a model defined in OpenAPI"""  # noqa: E501

        self._absent_participation_accounts = None
        self._expired_participation_accounts = None

        if absent_participation_accounts is not None:
            self.absent_participation_accounts = absent_participation_accounts
        if expired_participation_accounts is not None:
            self.expired_participation_accounts = (
                expired_participation_accounts
            )

    @property
    def absent_participation_accounts(self):
        """Gets the absent_participation_accounts of this ParticipationUpdates.  # noqa: E501

        \\[partupabs\\] a list of online accounts that need to be suspended.  # noqa: E501

        :return: The absent_participation_accounts of this ParticipationUpdates.  # noqa: E501
        :rtype: list[str]
        """
        return self._absent_participation_accounts

    @absent_participation_accounts.setter
    def absent_participation_accounts(self, absent_participation_accounts):
        """Sets the absent_participation_accounts of this ParticipationUpdates.

        \\[partupabs\\] a list of online accounts that need to be suspended.  # noqa: E501

        :param absent_participation_accounts: The absent_participation_accounts of this ParticipationUpdates.  # noqa: E501
        :type absent_participation_accounts: list[str]
        """

        self._absent_participation_accounts = absent_participation_accounts

    @property
    def expired_participation_accounts(self):
        """Gets the expired_participation_accounts of this ParticipationUpdates.  # noqa: E501

        \\[partupdrmv\\] a list of online accounts that needs to be converted to offline since their participation key expired.  # noqa: E501

        :return: The expired_participation_accounts of this ParticipationUpdates.  # noqa: E501
        :rtype: list[str]
        """
        return self._expired_participation_accounts

    @expired_participation_accounts.setter
    def expired_participation_accounts(self, expired_participation_accounts):
        """Sets the expired_participation_accounts of this ParticipationUpdates.

        \\[partupdrmv\\] a list of online accounts that needs to be converted to offline since their participation key expired.  # noqa: E501

        :param expired_participation_accounts: The expired_participation_accounts of this ParticipationUpdates.  # noqa: E501
        :type expired_participation_accounts: list[str]
        """

        self._expired_participation_accounts = expired_participation_accounts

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
        if not isinstance(other, ParticipationUpdates):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ParticipationUpdates):
            return True

        return self.dictify() != other.dictify()
