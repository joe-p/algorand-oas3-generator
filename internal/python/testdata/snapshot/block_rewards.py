# coding: utf-8


import pprint


class BlockRewards(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "fee_sink": "str",
        "rewards_calculation_round": "int",
        "rewards_level": "int",
        "rewards_pool": "str",
        "rewards_rate": "int",
        "rewards_residue": "int",
    }

    attribute_map = {
        "fee_sink": "fee-sink",
        "rewards_calculation_round": "rewards-calculation-round",
        "rewards_level": "rewards-level",
        "rewards_pool": "rewards-pool",
        "rewards_rate": "rewards-rate",
        "rewards_residue": "rewards-residue",
    }

    def __init__(
        self,
        *,
        fee_sink=None,
        rewards_calculation_round=None,
        rewards_level=None,
        rewards_pool=None,
        rewards_rate=None,
        rewards_residue=None,
    ):  # noqa: E501
        """BlockRewards - a model defined in OpenAPI"""  # noqa: E501

        self._fee_sink = None
        self._rewards_calculation_round = None
        self._rewards_level = None
        self._rewards_pool = None
        self._rewards_rate = None
        self._rewards_residue = None

        self.fee_sink = fee_sink
        self.rewards_calculation_round = rewards_calculation_round
        self.rewards_level = rewards_level
        self.rewards_pool = rewards_pool
        self.rewards_rate = rewards_rate
        self.rewards_residue = rewards_residue

    @property
    def fee_sink(self):
        """Gets the fee_sink of this BlockRewards.  # noqa: E501

        \\[fees\\] accepts transaction fees, it can only spend to the incentive pool.  # noqa: E501

        :return: The fee_sink of this BlockRewards.  # noqa: E501
        :rtype: str
        """
        return self._fee_sink

    @fee_sink.setter
    def fee_sink(self, fee_sink):
        """Sets the fee_sink of this BlockRewards.

        \\[fees\\] accepts transaction fees, it can only spend to the incentive pool.  # noqa: E501

        :param fee_sink: The fee_sink of this BlockRewards.  # noqa: E501
        :type fee_sink: str
        """

        self._fee_sink = fee_sink

    @property
    def rewards_calculation_round(self):
        """Gets the rewards_calculation_round of this BlockRewards.  # noqa: E501

        \\[rwcalr\\] number of leftover MicroAlgos after the distribution of rewards-rate MicroAlgos for every reward unit in the next round.  # noqa: E501

        :return: The rewards_calculation_round of this BlockRewards.  # noqa: E501
        :rtype: int
        """
        return self._rewards_calculation_round

    @rewards_calculation_round.setter
    def rewards_calculation_round(self, rewards_calculation_round):
        """Sets the rewards_calculation_round of this BlockRewards.

        \\[rwcalr\\] number of leftover MicroAlgos after the distribution of rewards-rate MicroAlgos for every reward unit in the next round.  # noqa: E501

        :param rewards_calculation_round: The rewards_calculation_round of this BlockRewards.  # noqa: E501
        :type rewards_calculation_round: int
        """

        self._rewards_calculation_round = rewards_calculation_round

    @property
    def rewards_level(self):
        """Gets the rewards_level of this BlockRewards.  # noqa: E501

        \\[earn\\] How many rewards, in MicroAlgos, have been distributed to each RewardUnit of MicroAlgos since genesis.  # noqa: E501

        :return: The rewards_level of this BlockRewards.  # noqa: E501
        :rtype: int
        """
        return self._rewards_level

    @rewards_level.setter
    def rewards_level(self, rewards_level):
        """Sets the rewards_level of this BlockRewards.

        \\[earn\\] How many rewards, in MicroAlgos, have been distributed to each RewardUnit of MicroAlgos since genesis.  # noqa: E501

        :param rewards_level: The rewards_level of this BlockRewards.  # noqa: E501
        :type rewards_level: int
        """

        self._rewards_level = rewards_level

    @property
    def rewards_pool(self):
        """Gets the rewards_pool of this BlockRewards.  # noqa: E501

        \\[rwd\\] accepts periodic injections from the fee-sink and continually redistributes them as rewards.  # noqa: E501

        :return: The rewards_pool of this BlockRewards.  # noqa: E501
        :rtype: str
        """
        return self._rewards_pool

    @rewards_pool.setter
    def rewards_pool(self, rewards_pool):
        """Sets the rewards_pool of this BlockRewards.

        \\[rwd\\] accepts periodic injections from the fee-sink and continually redistributes them as rewards.  # noqa: E501

        :param rewards_pool: The rewards_pool of this BlockRewards.  # noqa: E501
        :type rewards_pool: str
        """

        self._rewards_pool = rewards_pool

    @property
    def rewards_rate(self):
        """Gets the rewards_rate of this BlockRewards.  # noqa: E501

        \\[rate\\] Number of new MicroAlgos added to the participation stake from rewards at the next round.  # noqa: E501

        :return: The rewards_rate of this BlockRewards.  # noqa: E501
        :rtype: int
        """
        return self._rewards_rate

    @rewards_rate.setter
    def rewards_rate(self, rewards_rate):
        """Sets the rewards_rate of this BlockRewards.

        \\[rate\\] Number of new MicroAlgos added to the participation stake from rewards at the next round.  # noqa: E501

        :param rewards_rate: The rewards_rate of this BlockRewards.  # noqa: E501
        :type rewards_rate: int
        """

        self._rewards_rate = rewards_rate

    @property
    def rewards_residue(self):
        """Gets the rewards_residue of this BlockRewards.  # noqa: E501

        \\[frac\\] Number of leftover MicroAlgos after the distribution of RewardsRate/rewardUnits MicroAlgos for every reward unit in the next round.  # noqa: E501

        :return: The rewards_residue of this BlockRewards.  # noqa: E501
        :rtype: int
        """
        return self._rewards_residue

    @rewards_residue.setter
    def rewards_residue(self, rewards_residue):
        """Sets the rewards_residue of this BlockRewards.

        \\[frac\\] Number of leftover MicroAlgos after the distribution of RewardsRate/rewardUnits MicroAlgos for every reward unit in the next round.  # noqa: E501

        :param rewards_residue: The rewards_residue of this BlockRewards.  # noqa: E501
        :type rewards_residue: int
        """

        self._rewards_residue = rewards_residue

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
        if not isinstance(other, BlockRewards):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockRewards):
            return True

        return self.dictify() != other.dictify()
