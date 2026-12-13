# coding: utf-8


import pprint


class StateProofTracking(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "next_round": "int",
        "online_total_weight": "int",
        "type": "int",
        "voters_commitment": "str",
    }

    attribute_map = {
        "next_round": "next-round",
        "online_total_weight": "online-total-weight",
        "type": "type",
        "voters_commitment": "voters-commitment",
    }

    def __init__(
        self,
        *,
        next_round=None,
        online_total_weight=None,
        type=None,
        voters_commitment=None,
    ):  # noqa: E501
        """StateProofTracking - a model defined in OpenAPI"""  # noqa: E501

        self._next_round = None
        self._online_total_weight = None
        self._type = None
        self._voters_commitment = None

        if next_round is not None:
            self.next_round = next_round
        if online_total_weight is not None:
            self.online_total_weight = online_total_weight
        if type is not None:
            self.type = type
        if voters_commitment is not None:
            self.voters_commitment = voters_commitment

    @property
    def next_round(self):
        """Gets the next_round of this StateProofTracking.  # noqa: E501

        \\[n\\] Next round for which we will accept a state proof transaction.  # noqa: E501

        :return: The next_round of this StateProofTracking.  # noqa: E501
        :rtype: int
        """
        return self._next_round

    @next_round.setter
    def next_round(self, next_round):
        """Sets the next_round of this StateProofTracking.

        \\[n\\] Next round for which we will accept a state proof transaction.  # noqa: E501

        :param next_round: The next_round of this StateProofTracking.  # noqa: E501
        :type next_round: int
        """

        self._next_round = next_round

    @property
    def online_total_weight(self):
        """Gets the online_total_weight of this StateProofTracking.  # noqa: E501

        \\[t\\] The total number of microalgos held by the online accounts during the StateProof round.  # noqa: E501

        :return: The online_total_weight of this StateProofTracking.  # noqa: E501
        :rtype: int
        """
        return self._online_total_weight

    @online_total_weight.setter
    def online_total_weight(self, online_total_weight):
        """Sets the online_total_weight of this StateProofTracking.

        \\[t\\] The total number of microalgos held by the online accounts during the StateProof round.  # noqa: E501

        :param online_total_weight: The online_total_weight of this StateProofTracking.  # noqa: E501
        :type online_total_weight: int
        """

        self._online_total_weight = online_total_weight

    @property
    def type(self):
        """Gets the type of this StateProofTracking.  # noqa: E501

        State Proof Type. Note the raw object uses map with this as key.  # noqa: E501

        :return: The type of this StateProofTracking.  # noqa: E501
        :rtype: int
        """
        return self._type

    @type.setter
    def type(self, type):
        """Sets the type of this StateProofTracking.

        State Proof Type. Note the raw object uses map with this as key.  # noqa: E501

        :param type: The type of this StateProofTracking.  # noqa: E501
        :type type: int
        """

        self._type = type

    @property
    def voters_commitment(self):
        """Gets the voters_commitment of this StateProofTracking.  # noqa: E501

        \\[v\\] Root of a vector commitment containing online accounts that will help sign the proof.  # noqa: E501

        :return: The voters_commitment of this StateProofTracking.  # noqa: E501
        :rtype: str
        """
        return self._voters_commitment

    @voters_commitment.setter
    def voters_commitment(self, voters_commitment):
        """Sets the voters_commitment of this StateProofTracking.

        \\[v\\] Root of a vector commitment containing online accounts that will help sign the proof.  # noqa: E501

        :param voters_commitment: The voters_commitment of this StateProofTracking.  # noqa: E501
        :type voters_commitment: str
        """

        self._voters_commitment = voters_commitment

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
        if not isinstance(other, StateProofTracking):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofTracking):
            return True

        return self.dictify() != other.dictify()
