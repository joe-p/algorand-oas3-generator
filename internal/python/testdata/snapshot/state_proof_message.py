# coding: utf-8


import pprint


class StateProofMessage(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "block_headers_commitment": "str",
        "first_attested_round": "int",
        "last_attested_round": "int",
        "ln_proven_weight": "int",
        "voters_commitment": "str",
    }

    attribute_map = {
        "block_headers_commitment": "BlockHeadersCommitment",
        "first_attested_round": "FirstAttestedRound",
        "last_attested_round": "LastAttestedRound",
        "ln_proven_weight": "LnProvenWeight",
        "voters_commitment": "VotersCommitment",
    }

    def __init__(
        self,
        *,
        block_headers_commitment=None,
        first_attested_round=None,
        last_attested_round=None,
        ln_proven_weight=None,
        voters_commitment=None,
    ):  # noqa: E501
        """StateProofMessage - a model defined in OpenAPI"""  # noqa: E501

        self._block_headers_commitment = None
        self._first_attested_round = None
        self._last_attested_round = None
        self._ln_proven_weight = None
        self._voters_commitment = None

        self.block_headers_commitment = block_headers_commitment
        self.first_attested_round = first_attested_round
        self.last_attested_round = last_attested_round
        self.ln_proven_weight = ln_proven_weight
        self.voters_commitment = voters_commitment

    @property
    def block_headers_commitment(self):
        """Gets the block_headers_commitment of this StateProofMessage.  # noqa: E501

        The vector commitment root on all light block headers within a state proof interval.  # noqa: E501

        :return: The block_headers_commitment of this StateProofMessage.  # noqa: E501
        :rtype: str
        """
        return self._block_headers_commitment

    @block_headers_commitment.setter
    def block_headers_commitment(self, block_headers_commitment):
        """Sets the block_headers_commitment of this StateProofMessage.

        The vector commitment root on all light block headers within a state proof interval.  # noqa: E501

        :param block_headers_commitment: The block_headers_commitment of this StateProofMessage.  # noqa: E501
        :type block_headers_commitment: str
        """

        self._block_headers_commitment = block_headers_commitment

    @property
    def first_attested_round(self):
        """Gets the first_attested_round of this StateProofMessage.  # noqa: E501

        The first round the message attests to.  # noqa: E501

        :return: The first_attested_round of this StateProofMessage.  # noqa: E501
        :rtype: int
        """
        return self._first_attested_round

    @first_attested_round.setter
    def first_attested_round(self, first_attested_round):
        """Sets the first_attested_round of this StateProofMessage.

        The first round the message attests to.  # noqa: E501

        :param first_attested_round: The first_attested_round of this StateProofMessage.  # noqa: E501
        :type first_attested_round: int
        """

        self._first_attested_round = first_attested_round

    @property
    def last_attested_round(self):
        """Gets the last_attested_round of this StateProofMessage.  # noqa: E501

        The last round the message attests to.  # noqa: E501

        :return: The last_attested_round of this StateProofMessage.  # noqa: E501
        :rtype: int
        """
        return self._last_attested_round

    @last_attested_round.setter
    def last_attested_round(self, last_attested_round):
        """Sets the last_attested_round of this StateProofMessage.

        The last round the message attests to.  # noqa: E501

        :param last_attested_round: The last_attested_round of this StateProofMessage.  # noqa: E501
        :type last_attested_round: int
        """

        self._last_attested_round = last_attested_round

    @property
    def ln_proven_weight(self):
        """Gets the ln_proven_weight of this StateProofMessage.  # noqa: E501

        An integer value representing the natural log of the proven weight with 16 bits of precision. This value would be used to verify the next state proof.  # noqa: E501

        :return: The ln_proven_weight of this StateProofMessage.  # noqa: E501
        :rtype: int
        """
        return self._ln_proven_weight

    @ln_proven_weight.setter
    def ln_proven_weight(self, ln_proven_weight):
        """Sets the ln_proven_weight of this StateProofMessage.

        An integer value representing the natural log of the proven weight with 16 bits of precision. This value would be used to verify the next state proof.  # noqa: E501

        :param ln_proven_weight: The ln_proven_weight of this StateProofMessage.  # noqa: E501
        :type ln_proven_weight: int
        """

        self._ln_proven_weight = ln_proven_weight

    @property
    def voters_commitment(self):
        """Gets the voters_commitment of this StateProofMessage.  # noqa: E501

        The vector commitment root of the top N accounts to sign the next StateProof.  # noqa: E501

        :return: The voters_commitment of this StateProofMessage.  # noqa: E501
        :rtype: str
        """
        return self._voters_commitment

    @voters_commitment.setter
    def voters_commitment(self, voters_commitment):
        """Sets the voters_commitment of this StateProofMessage.

        The vector commitment root of the top N accounts to sign the next StateProof.  # noqa: E501

        :param voters_commitment: The voters_commitment of this StateProofMessage.  # noqa: E501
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
        if not isinstance(other, StateProofMessage):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofMessage):
            return True

        return self.dictify() != other.dictify()
