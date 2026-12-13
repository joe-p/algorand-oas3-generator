# coding: utf-8


import pprint


class StateProofFields(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "part_proofs": "MerkleArrayProof",
        "positions_to_reveal": "list[int]",
        "reveals": "list[StateProofReveal]",
        "salt_version": "int",
        "sig_commit": "str",
        "sig_proofs": "MerkleArrayProof",
        "signed_weight": "int",
    }

    attribute_map = {
        "part_proofs": "part-proofs",
        "positions_to_reveal": "positions-to-reveal",
        "reveals": "reveals",
        "salt_version": "salt-version",
        "sig_commit": "sig-commit",
        "sig_proofs": "sig-proofs",
        "signed_weight": "signed-weight",
    }

    def __init__(
        self,
        *,
        part_proofs=None,
        positions_to_reveal=None,
        reveals=None,
        salt_version=None,
        sig_commit=None,
        sig_proofs=None,
        signed_weight=None,
    ):  # noqa: E501
        """StateProofFields - a model defined in OpenAPI"""  # noqa: E501

        self._part_proofs = None
        self._positions_to_reveal = None
        self._reveals = None
        self._salt_version = None
        self._sig_commit = None
        self._sig_proofs = None
        self._signed_weight = None

        if part_proofs is not None:
            self.part_proofs = part_proofs
        if positions_to_reveal is not None:
            self.positions_to_reveal = positions_to_reveal
        if reveals is not None:
            self.reveals = reveals
        if salt_version is not None:
            self.salt_version = salt_version
        if sig_commit is not None:
            self.sig_commit = sig_commit
        if sig_proofs is not None:
            self.sig_proofs = sig_proofs
        if signed_weight is not None:
            self.signed_weight = signed_weight

    @property
    def part_proofs(self):
        """Gets the part_proofs of this StateProofFields.  # noqa: E501

        \\[P\\]  # noqa: E501

        :return: The part_proofs of this StateProofFields.  # noqa: E501
        :rtype: MerkleArrayProof
        """
        return self._part_proofs

    @part_proofs.setter
    def part_proofs(self, part_proofs):
        """Sets the part_proofs of this StateProofFields.

        \\[P\\]  # noqa: E501

        :param part_proofs: The part_proofs of this StateProofFields.  # noqa: E501
        :type part_proofs: MerkleArrayProof
        """

        self._part_proofs = part_proofs

    @property
    def positions_to_reveal(self):
        """Gets the positions_to_reveal of this StateProofFields.  # noqa: E501

        \\[pr\\] Sequence of reveal positions.  # noqa: E501

        :return: The positions_to_reveal of this StateProofFields.  # noqa: E501
        :rtype: list[int]
        """
        return self._positions_to_reveal

    @positions_to_reveal.setter
    def positions_to_reveal(self, positions_to_reveal):
        """Sets the positions_to_reveal of this StateProofFields.

        \\[pr\\] Sequence of reveal positions.  # noqa: E501

        :param positions_to_reveal: The positions_to_reveal of this StateProofFields.  # noqa: E501
        :type positions_to_reveal: list[int]
        """

        self._positions_to_reveal = positions_to_reveal

    @property
    def reveals(self):
        """Gets the reveals of this StateProofFields.  # noqa: E501

        \\[r\\] Note that this is actually stored as a map[uint64] - Reveal in the actual msgp  # noqa: E501

        :return: The reveals of this StateProofFields.  # noqa: E501
        :rtype: list[StateProofReveal]
        """
        return self._reveals

    @reveals.setter
    def reveals(self, reveals):
        """Sets the reveals of this StateProofFields.

        \\[r\\] Note that this is actually stored as a map[uint64] - Reveal in the actual msgp  # noqa: E501

        :param reveals: The reveals of this StateProofFields.  # noqa: E501
        :type reveals: list[StateProofReveal]
        """

        self._reveals = reveals

    @property
    def salt_version(self):
        """Gets the salt_version of this StateProofFields.  # noqa: E501

        \\[v\\] Salt version of the merkle signature.  # noqa: E501

        :return: The salt_version of this StateProofFields.  # noqa: E501
        :rtype: int
        """
        return self._salt_version

    @salt_version.setter
    def salt_version(self, salt_version):
        """Sets the salt_version of this StateProofFields.

        \\[v\\] Salt version of the merkle signature.  # noqa: E501

        :param salt_version: The salt_version of this StateProofFields.  # noqa: E501
        :type salt_version: int
        """

        self._salt_version = salt_version

    @property
    def sig_commit(self):
        """Gets the sig_commit of this StateProofFields.  # noqa: E501

        \\[c\\]  # noqa: E501

        :return: The sig_commit of this StateProofFields.  # noqa: E501
        :rtype: str
        """
        return self._sig_commit

    @sig_commit.setter
    def sig_commit(self, sig_commit):
        """Sets the sig_commit of this StateProofFields.

        \\[c\\]  # noqa: E501

        :param sig_commit: The sig_commit of this StateProofFields.  # noqa: E501
        :type sig_commit: str
        """

        self._sig_commit = sig_commit

    @property
    def sig_proofs(self):
        """Gets the sig_proofs of this StateProofFields.  # noqa: E501

        \\[S\\]  # noqa: E501

        :return: The sig_proofs of this StateProofFields.  # noqa: E501
        :rtype: MerkleArrayProof
        """
        return self._sig_proofs

    @sig_proofs.setter
    def sig_proofs(self, sig_proofs):
        """Sets the sig_proofs of this StateProofFields.

        \\[S\\]  # noqa: E501

        :param sig_proofs: The sig_proofs of this StateProofFields.  # noqa: E501
        :type sig_proofs: MerkleArrayProof
        """

        self._sig_proofs = sig_proofs

    @property
    def signed_weight(self):
        """Gets the signed_weight of this StateProofFields.  # noqa: E501

        \\[w\\]  # noqa: E501

        :return: The signed_weight of this StateProofFields.  # noqa: E501
        :rtype: int
        """
        return self._signed_weight

    @signed_weight.setter
    def signed_weight(self, signed_weight):
        """Sets the signed_weight of this StateProofFields.

        \\[w\\]  # noqa: E501

        :param signed_weight: The signed_weight of this StateProofFields.  # noqa: E501
        :type signed_weight: int
        """

        self._signed_weight = signed_weight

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
        if not isinstance(other, StateProofFields):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofFields):
            return True

        return self.dictify() != other.dictify()
