# coding: utf-8


import pprint


class BlockUpgradeVote(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "upgrade_approve": "bool",
        "upgrade_delay": "int",
        "upgrade_propose": "str",
    }

    attribute_map = {
        "upgrade_approve": "upgrade-approve",
        "upgrade_delay": "upgrade-delay",
        "upgrade_propose": "upgrade-propose",
    }

    def __init__(
        self, *, upgrade_approve=None, upgrade_delay=None, upgrade_propose=None
    ):  # noqa: E501
        """BlockUpgradeVote - a model defined in OpenAPI"""  # noqa: E501

        self._upgrade_approve = None
        self._upgrade_delay = None
        self._upgrade_propose = None

        if upgrade_approve is not None:
            self.upgrade_approve = upgrade_approve
        if upgrade_delay is not None:
            self.upgrade_delay = upgrade_delay
        if upgrade_propose is not None:
            self.upgrade_propose = upgrade_propose

    @property
    def upgrade_approve(self):
        """Gets the upgrade_approve of this BlockUpgradeVote.  # noqa: E501

        \\[upgradeyes\\] Indicates a yes vote for the current proposal.  # noqa: E501

        :return: The upgrade_approve of this BlockUpgradeVote.  # noqa: E501
        :rtype: bool
        """
        return self._upgrade_approve

    @upgrade_approve.setter
    def upgrade_approve(self, upgrade_approve):
        """Sets the upgrade_approve of this BlockUpgradeVote.

        \\[upgradeyes\\] Indicates a yes vote for the current proposal.  # noqa: E501

        :param upgrade_approve: The upgrade_approve of this BlockUpgradeVote.  # noqa: E501
        :type upgrade_approve: bool
        """

        self._upgrade_approve = upgrade_approve

    @property
    def upgrade_delay(self):
        """Gets the upgrade_delay of this BlockUpgradeVote.  # noqa: E501

        \\[upgradedelay\\] Indicates the time between acceptance and execution.  # noqa: E501

        :return: The upgrade_delay of this BlockUpgradeVote.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_delay

    @upgrade_delay.setter
    def upgrade_delay(self, upgrade_delay):
        """Sets the upgrade_delay of this BlockUpgradeVote.

        \\[upgradedelay\\] Indicates the time between acceptance and execution.  # noqa: E501

        :param upgrade_delay: The upgrade_delay of this BlockUpgradeVote.  # noqa: E501
        :type upgrade_delay: int
        """

        self._upgrade_delay = upgrade_delay

    @property
    def upgrade_propose(self):
        """Gets the upgrade_propose of this BlockUpgradeVote.  # noqa: E501

        \\[upgradeprop\\] Indicates a proposed upgrade.  # noqa: E501

        :return: The upgrade_propose of this BlockUpgradeVote.  # noqa: E501
        :rtype: str
        """
        return self._upgrade_propose

    @upgrade_propose.setter
    def upgrade_propose(self, upgrade_propose):
        """Sets the upgrade_propose of this BlockUpgradeVote.

        \\[upgradeprop\\] Indicates a proposed upgrade.  # noqa: E501

        :param upgrade_propose: The upgrade_propose of this BlockUpgradeVote.  # noqa: E501
        :type upgrade_propose: str
        """

        self._upgrade_propose = upgrade_propose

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
        if not isinstance(other, BlockUpgradeVote):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockUpgradeVote):
            return True

        return self.dictify() != other.dictify()
