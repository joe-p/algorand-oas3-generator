# coding: utf-8


import pprint


class TransactionProof(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "hashtype": "str",
        "idx": "int",
        "proof": "str",
        "stibhash": "str",
        "treedepth": "int",
    }

    attribute_map = {
        "hashtype": "hashtype",
        "idx": "idx",
        "proof": "proof",
        "stibhash": "stibhash",
        "treedepth": "treedepth",
    }

    def __init__(
        self,
        *,
        hashtype=None,
        idx=None,
        proof=None,
        stibhash=None,
        treedepth=None,
    ):  # noqa: E501
        """TransactionProof - a model defined in OpenAPI"""  # noqa: E501

        self._hashtype = None
        self._idx = None
        self._proof = None
        self._stibhash = None
        self._treedepth = None

        if hashtype is not None:
            self.hashtype = hashtype
        self.idx = idx
        self.proof = proof
        self.stibhash = stibhash
        self.treedepth = treedepth

    @property
    def hashtype(self):
        """Gets the hashtype of this TransactionProof.  # noqa: E501

        The type of hash function used to create the proof, must be one of:  * sha512_256  * sha256  # noqa: E501

        :return: The hashtype of this TransactionProof.  # noqa: E501
        :rtype: str
        """
        return self._hashtype

    @hashtype.setter
    def hashtype(self, hashtype):
        """Sets the hashtype of this TransactionProof.

        The type of hash function used to create the proof, must be one of:  * sha512_256  * sha256  # noqa: E501

        :param hashtype: The hashtype of this TransactionProof.  # noqa: E501
        :type hashtype: str
        """
        allowed_values = ["sha512_256", "sha256"]  # noqa: E501
        if hashtype not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `hashtype` ({0}), must be one of {1}".format(  # noqa: E501
                    hashtype, allowed_values
                )
            )

        self._hashtype = hashtype

    @property
    def idx(self):
        """Gets the idx of this TransactionProof.  # noqa: E501

        Index of the transaction in the block's payset.  # noqa: E501

        :return: The idx of this TransactionProof.  # noqa: E501
        :rtype: int
        """
        return self._idx

    @idx.setter
    def idx(self, idx):
        """Sets the idx of this TransactionProof.

        Index of the transaction in the block's payset.  # noqa: E501

        :param idx: The idx of this TransactionProof.  # noqa: E501
        :type idx: int
        """

        self._idx = idx

    @property
    def proof(self):
        """Gets the proof of this TransactionProof.  # noqa: E501

        Proof of transaction membership.  # noqa: E501

        :return: The proof of this TransactionProof.  # noqa: E501
        :rtype: str
        """
        return self._proof

    @proof.setter
    def proof(self, proof):
        """Sets the proof of this TransactionProof.

        Proof of transaction membership.  # noqa: E501

        :param proof: The proof of this TransactionProof.  # noqa: E501
        :type proof: str
        """

        self._proof = proof

    @property
    def stibhash(self):
        """Gets the stibhash of this TransactionProof.  # noqa: E501

        Hash of SignedTxnInBlock for verifying proof.  # noqa: E501

        :return: The stibhash of this TransactionProof.  # noqa: E501
        :rtype: str
        """
        return self._stibhash

    @stibhash.setter
    def stibhash(self, stibhash):
        """Sets the stibhash of this TransactionProof.

        Hash of SignedTxnInBlock for verifying proof.  # noqa: E501

        :param stibhash: The stibhash of this TransactionProof.  # noqa: E501
        :type stibhash: str
        """

        self._stibhash = stibhash

    @property
    def treedepth(self):
        """Gets the treedepth of this TransactionProof.  # noqa: E501

        Represents the depth of the tree that is being proven, i.e. the number of edges from a leaf to the root.  # noqa: E501

        :return: The treedepth of this TransactionProof.  # noqa: E501
        :rtype: int
        """
        return self._treedepth

    @treedepth.setter
    def treedepth(self, treedepth):
        """Sets the treedepth of this TransactionProof.

        Represents the depth of the tree that is being proven, i.e. the number of edges from a leaf to the root.  # noqa: E501

        :param treedepth: The treedepth of this TransactionProof.  # noqa: E501
        :type treedepth: int
        """

        self._treedepth = treedepth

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
        if not isinstance(other, TransactionProof):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionProof):
            return True

        return self.dictify() != other.dictify()
