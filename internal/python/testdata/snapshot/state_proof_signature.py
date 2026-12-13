# coding: utf-8


import pprint


class StateProofSignature(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "falcon_signature": "str",
        "merkle_array_index": "int",
        "proof": "MerkleArrayProof",
        "verifying_key": "str",
    }

    attribute_map = {
        "falcon_signature": "falcon-signature",
        "merkle_array_index": "merkle-array-index",
        "proof": "proof",
        "verifying_key": "verifying-key",
    }

    def __init__(
        self,
        *,
        falcon_signature=None,
        merkle_array_index=None,
        proof=None,
        verifying_key=None,
    ):  # noqa: E501
        """StateProofSignature - a model defined in OpenAPI"""  # noqa: E501

        self._falcon_signature = None
        self._merkle_array_index = None
        self._proof = None
        self._verifying_key = None

        if falcon_signature is not None:
            self.falcon_signature = falcon_signature
        if merkle_array_index is not None:
            self.merkle_array_index = merkle_array_index
        if proof is not None:
            self.proof = proof
        if verifying_key is not None:
            self.verifying_key = verifying_key

    @property
    def falcon_signature(self):
        """Gets the falcon_signature of this StateProofSignature.  # noqa: E501



        :return: The falcon_signature of this StateProofSignature.  # noqa: E501
        :rtype: str
        """
        return self._falcon_signature

    @falcon_signature.setter
    def falcon_signature(self, falcon_signature):
        """Sets the falcon_signature of this StateProofSignature.



        :param falcon_signature: The falcon_signature of this StateProofSignature.  # noqa: E501
        :type falcon_signature: str
        """

        self._falcon_signature = falcon_signature

    @property
    def merkle_array_index(self):
        """Gets the merkle_array_index of this StateProofSignature.  # noqa: E501



        :return: The merkle_array_index of this StateProofSignature.  # noqa: E501
        :rtype: int
        """
        return self._merkle_array_index

    @merkle_array_index.setter
    def merkle_array_index(self, merkle_array_index):
        """Sets the merkle_array_index of this StateProofSignature.



        :param merkle_array_index: The merkle_array_index of this StateProofSignature.  # noqa: E501
        :type merkle_array_index: int
        """

        self._merkle_array_index = merkle_array_index

    @property
    def proof(self):
        """Gets the proof of this StateProofSignature.  # noqa: E501



        :return: The proof of this StateProofSignature.  # noqa: E501
        :rtype: MerkleArrayProof
        """
        return self._proof

    @proof.setter
    def proof(self, proof):
        """Sets the proof of this StateProofSignature.



        :param proof: The proof of this StateProofSignature.  # noqa: E501
        :type proof: MerkleArrayProof
        """

        self._proof = proof

    @property
    def verifying_key(self):
        """Gets the verifying_key of this StateProofSignature.  # noqa: E501

        \\[vkey\\]  # noqa: E501

        :return: The verifying_key of this StateProofSignature.  # noqa: E501
        :rtype: str
        """
        return self._verifying_key

    @verifying_key.setter
    def verifying_key(self, verifying_key):
        """Sets the verifying_key of this StateProofSignature.

        \\[vkey\\]  # noqa: E501

        :param verifying_key: The verifying_key of this StateProofSignature.  # noqa: E501
        :type verifying_key: str
        """

        self._verifying_key = verifying_key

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
        if not isinstance(other, StateProofSignature):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofSignature):
            return True

        return self.dictify() != other.dictify()
