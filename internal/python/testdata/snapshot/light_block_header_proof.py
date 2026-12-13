# coding: utf-8


import pprint


class LightBlockHeaderProof(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"index": "int", "proof": "str", "treedepth": "int"}

    attribute_map = {
        "index": "index",
        "proof": "proof",
        "treedepth": "treedepth",
    }

    def __init__(
        self, *, index=None, proof=None, treedepth=None
    ):  # noqa: E501
        """LightBlockHeaderProof - a model defined in OpenAPI"""  # noqa: E501

        self._index = None
        self._proof = None
        self._treedepth = None

        self.index = index
        self.proof = proof
        self.treedepth = treedepth

    @property
    def index(self):
        """Gets the index of this LightBlockHeaderProof.  # noqa: E501

        The index of the light block header in the vector commitment tree  # noqa: E501

        :return: The index of this LightBlockHeaderProof.  # noqa: E501
        :rtype: int
        """
        return self._index

    @index.setter
    def index(self, index):
        """Sets the index of this LightBlockHeaderProof.

        The index of the light block header in the vector commitment tree  # noqa: E501

        :param index: The index of this LightBlockHeaderProof.  # noqa: E501
        :type index: int
        """

        self._index = index

    @property
    def proof(self):
        """Gets the proof of this LightBlockHeaderProof.  # noqa: E501

        The encoded proof.  # noqa: E501

        :return: The proof of this LightBlockHeaderProof.  # noqa: E501
        :rtype: str
        """
        return self._proof

    @proof.setter
    def proof(self, proof):
        """Sets the proof of this LightBlockHeaderProof.

        The encoded proof.  # noqa: E501

        :param proof: The proof of this LightBlockHeaderProof.  # noqa: E501
        :type proof: str
        """

        self._proof = proof

    @property
    def treedepth(self):
        """Gets the treedepth of this LightBlockHeaderProof.  # noqa: E501

        Represents the depth of the tree that is being proven, i.e. the number of edges from a leaf to the root.  # noqa: E501

        :return: The treedepth of this LightBlockHeaderProof.  # noqa: E501
        :rtype: int
        """
        return self._treedepth

    @treedepth.setter
    def treedepth(self, treedepth):
        """Sets the treedepth of this LightBlockHeaderProof.

        Represents the depth of the tree that is being proven, i.e. the number of edges from a leaf to the root.  # noqa: E501

        :param treedepth: The treedepth of this LightBlockHeaderProof.  # noqa: E501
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
        if not isinstance(other, LightBlockHeaderProof):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, LightBlockHeaderProof):
            return True

        return self.dictify() != other.dictify()
