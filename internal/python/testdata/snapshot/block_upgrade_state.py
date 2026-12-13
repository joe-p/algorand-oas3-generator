# coding: utf-8


import pprint


class BlockUpgradeState(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "current_protocol": "str",
        "next_protocol": "str",
        "next_protocol_approvals": "int",
        "next_protocol_switch_on": "int",
        "next_protocol_vote_before": "int",
    }

    attribute_map = {
        "current_protocol": "current-protocol",
        "next_protocol": "next-protocol",
        "next_protocol_approvals": "next-protocol-approvals",
        "next_protocol_switch_on": "next-protocol-switch-on",
        "next_protocol_vote_before": "next-protocol-vote-before",
    }

    def __init__(
        self,
        *,
        current_protocol=None,
        next_protocol=None,
        next_protocol_approvals=None,
        next_protocol_switch_on=None,
        next_protocol_vote_before=None,
    ):  # noqa: E501
        """BlockUpgradeState - a model defined in OpenAPI"""  # noqa: E501

        self._current_protocol = None
        self._next_protocol = None
        self._next_protocol_approvals = None
        self._next_protocol_switch_on = None
        self._next_protocol_vote_before = None

        self.current_protocol = current_protocol
        if next_protocol is not None:
            self.next_protocol = next_protocol
        if next_protocol_approvals is not None:
            self.next_protocol_approvals = next_protocol_approvals
        if next_protocol_switch_on is not None:
            self.next_protocol_switch_on = next_protocol_switch_on
        if next_protocol_vote_before is not None:
            self.next_protocol_vote_before = next_protocol_vote_before

    @property
    def current_protocol(self):
        """Gets the current_protocol of this BlockUpgradeState.  # noqa: E501

        \\[proto\\] The current protocol version.  # noqa: E501

        :return: The current_protocol of this BlockUpgradeState.  # noqa: E501
        :rtype: str
        """
        return self._current_protocol

    @current_protocol.setter
    def current_protocol(self, current_protocol):
        """Sets the current_protocol of this BlockUpgradeState.

        \\[proto\\] The current protocol version.  # noqa: E501

        :param current_protocol: The current_protocol of this BlockUpgradeState.  # noqa: E501
        :type current_protocol: str
        """

        self._current_protocol = current_protocol

    @property
    def next_protocol(self):
        """Gets the next_protocol of this BlockUpgradeState.  # noqa: E501

        \\[nextproto\\] The next proposed protocol version.  # noqa: E501

        :return: The next_protocol of this BlockUpgradeState.  # noqa: E501
        :rtype: str
        """
        return self._next_protocol

    @next_protocol.setter
    def next_protocol(self, next_protocol):
        """Sets the next_protocol of this BlockUpgradeState.

        \\[nextproto\\] The next proposed protocol version.  # noqa: E501

        :param next_protocol: The next_protocol of this BlockUpgradeState.  # noqa: E501
        :type next_protocol: str
        """

        self._next_protocol = next_protocol

    @property
    def next_protocol_approvals(self):
        """Gets the next_protocol_approvals of this BlockUpgradeState.  # noqa: E501

        \\[nextyes\\] Number of blocks which approved the protocol upgrade.  # noqa: E501

        :return: The next_protocol_approvals of this BlockUpgradeState.  # noqa: E501
        :rtype: int
        """
        return self._next_protocol_approvals

    @next_protocol_approvals.setter
    def next_protocol_approvals(self, next_protocol_approvals):
        """Sets the next_protocol_approvals of this BlockUpgradeState.

        \\[nextyes\\] Number of blocks which approved the protocol upgrade.  # noqa: E501

        :param next_protocol_approvals: The next_protocol_approvals of this BlockUpgradeState.  # noqa: E501
        :type next_protocol_approvals: int
        """

        self._next_protocol_approvals = next_protocol_approvals

    @property
    def next_protocol_switch_on(self):
        """Gets the next_protocol_switch_on of this BlockUpgradeState.  # noqa: E501

        \\[nextswitch\\] Round on which the protocol upgrade will take effect.  # noqa: E501

        :return: The next_protocol_switch_on of this BlockUpgradeState.  # noqa: E501
        :rtype: int
        """
        return self._next_protocol_switch_on

    @next_protocol_switch_on.setter
    def next_protocol_switch_on(self, next_protocol_switch_on):
        """Sets the next_protocol_switch_on of this BlockUpgradeState.

        \\[nextswitch\\] Round on which the protocol upgrade will take effect.  # noqa: E501

        :param next_protocol_switch_on: The next_protocol_switch_on of this BlockUpgradeState.  # noqa: E501
        :type next_protocol_switch_on: int
        """

        self._next_protocol_switch_on = next_protocol_switch_on

    @property
    def next_protocol_vote_before(self):
        """Gets the next_protocol_vote_before of this BlockUpgradeState.  # noqa: E501

        \\[nextbefore\\] Deadline round for this protocol upgrade (No votes will be consider after this round).  # noqa: E501

        :return: The next_protocol_vote_before of this BlockUpgradeState.  # noqa: E501
        :rtype: int
        """
        return self._next_protocol_vote_before

    @next_protocol_vote_before.setter
    def next_protocol_vote_before(self, next_protocol_vote_before):
        """Sets the next_protocol_vote_before of this BlockUpgradeState.

        \\[nextbefore\\] Deadline round for this protocol upgrade (No votes will be consider after this round).  # noqa: E501

        :param next_protocol_vote_before: The next_protocol_vote_before of this BlockUpgradeState.  # noqa: E501
        :type next_protocol_vote_before: int
        """

        self._next_protocol_vote_before = next_protocol_vote_before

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
        if not isinstance(other, BlockUpgradeState):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockUpgradeState):
            return True

        return self.dictify() != other.dictify()
