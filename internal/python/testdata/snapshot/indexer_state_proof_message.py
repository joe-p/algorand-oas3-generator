# coding: utf-8


import pprint


class IndexerStateProofMessage(object):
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
        "latest_attested_round": "int",
        "ln_proven_weight": "int",
        "voters_commitment": "str",
    }

    attribute_map = {
        "block_headers_commitment": "block-headers-commitment",
        "first_attested_round": "first-attested-round",
        "latest_attested_round": "latest-attested-round",
        "ln_proven_weight": "ln-proven-weight",
        "voters_commitment": "voters-commitment",
    }

    def __init__(
        self,
        *,
        block_headers_commitment=None,
        first_attested_round=None,
        latest_attested_round=None,
        ln_proven_weight=None,
        voters_commitment=None,
    ):  # noqa: E501
        """IndexerStateProofMessage - a model defined in OpenAPI"""  # noqa: E501

        self._block_headers_commitment = None
        self._first_attested_round = None
        self._latest_attested_round = None
        self._ln_proven_weight = None
        self._voters_commitment = None

        if block_headers_commitment is not None:
            self.block_headers_commitment = block_headers_commitment
        if first_attested_round is not None:
            self.first_attested_round = first_attested_round
        if latest_attested_round is not None:
            self.latest_attested_round = latest_attested_round
        if ln_proven_weight is not None:
            self.ln_proven_weight = ln_proven_weight
        if voters_commitment is not None:
            self.voters_commitment = voters_commitment

    @property
    def block_headers_commitment(self):
        """Gets the block_headers_commitment of this IndexerStateProofMessage.  # noqa: E501

        \\[b\\]  # noqa: E501

        :return: The block_headers_commitment of this IndexerStateProofMessage.  # noqa: E501
        :rtype: str
        """
        return self._block_headers_commitment

    @block_headers_commitment.setter
    def block_headers_commitment(self, block_headers_commitment):
        """Sets the block_headers_commitment of this IndexerStateProofMessage.

        \\[b\\]  # noqa: E501

        :param block_headers_commitment: The block_headers_commitment of this IndexerStateProofMessage.  # noqa: E501
        :type block_headers_commitment: str
        """

        self._block_headers_commitment = block_headers_commitment

    @property
    def first_attested_round(self):
        """Gets the first_attested_round of this IndexerStateProofMessage.  # noqa: E501

        \\[f\\]  # noqa: E501

        :return: The first_attested_round of this IndexerStateProofMessage.  # noqa: E501
        :rtype: int
        """
        return self._first_attested_round

    @first_attested_round.setter
    def first_attested_round(self, first_attested_round):
        """Sets the first_attested_round of this IndexerStateProofMessage.

        \\[f\\]  # noqa: E501

        :param first_attested_round: The first_attested_round of this IndexerStateProofMessage.  # noqa: E501
        :type first_attested_round: int
        """

        self._first_attested_round = first_attested_round

    @property
    def latest_attested_round(self):
        """Gets the latest_attested_round of this IndexerStateProofMessage.  # noqa: E501

        \\[l\\]  # noqa: E501

        :return: The latest_attested_round of this IndexerStateProofMessage.  # noqa: E501
        :rtype: int
        """
        return self._latest_attested_round

    @latest_attested_round.setter
    def latest_attested_round(self, latest_attested_round):
        """Sets the latest_attested_round of this IndexerStateProofMessage.

        \\[l\\]  # noqa: E501

        :param latest_attested_round: The latest_attested_round of this IndexerStateProofMessage.  # noqa: E501
        :type latest_attested_round: int
        """

        self._latest_attested_round = latest_attested_round

    @property
    def ln_proven_weight(self):
        """Gets the ln_proven_weight of this IndexerStateProofMessage.  # noqa: E501

        \\[P\\]  # noqa: E501

        :return: The ln_proven_weight of this IndexerStateProofMessage.  # noqa: E501
        :rtype: int
        """
        return self._ln_proven_weight

    @ln_proven_weight.setter
    def ln_proven_weight(self, ln_proven_weight):
        """Sets the ln_proven_weight of this IndexerStateProofMessage.

        \\[P\\]  # noqa: E501

        :param ln_proven_weight: The ln_proven_weight of this IndexerStateProofMessage.  # noqa: E501
        :type ln_proven_weight: int
        """

        self._ln_proven_weight = ln_proven_weight

    @property
    def voters_commitment(self):
        """Gets the voters_commitment of this IndexerStateProofMessage.  # noqa: E501

        \\[v\\]  # noqa: E501

        :return: The voters_commitment of this IndexerStateProofMessage.  # noqa: E501
        :rtype: str
        """
        return self._voters_commitment

    @voters_commitment.setter
    def voters_commitment(self, voters_commitment):
        """Sets the voters_commitment of this IndexerStateProofMessage.

        \\[v\\]  # noqa: E501

        :param voters_commitment: The voters_commitment of this IndexerStateProofMessage.  # noqa: E501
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
        if not isinstance(other, IndexerStateProofMessage):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, IndexerStateProofMessage):
            return True

        return self.dictify() != other.dictify()
