# coding: utf-8


import pprint


class MerkleArrayProof(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "hash_factory": "HashFactory",
        "path": "list[str]",
        "tree_depth": "int",
    }

    attribute_map = {
        "hash_factory": "hash-factory",
        "path": "path",
        "tree_depth": "tree-depth",
    }

    def __init__(
        self, *, hash_factory=None, path=None, tree_depth=None
    ):  # noqa: E501
        """MerkleArrayProof - a model defined in OpenAPI"""  # noqa: E501

        self._hash_factory = None
        self._path = None
        self._tree_depth = None

        if hash_factory is not None:
            self.hash_factory = hash_factory
        if path is not None:
            self.path = path
        if tree_depth is not None:
            self.tree_depth = tree_depth

    @property
    def hash_factory(self):
        """Gets the hash_factory of this MerkleArrayProof.  # noqa: E501



        :return: The hash_factory of this MerkleArrayProof.  # noqa: E501
        :rtype: HashFactory
        """
        return self._hash_factory

    @hash_factory.setter
    def hash_factory(self, hash_factory):
        """Sets the hash_factory of this MerkleArrayProof.



        :param hash_factory: The hash_factory of this MerkleArrayProof.  # noqa: E501
        :type hash_factory: HashFactory
        """

        self._hash_factory = hash_factory

    @property
    def path(self):
        """Gets the path of this MerkleArrayProof.  # noqa: E501

        \\[pth\\]  # noqa: E501

        :return: The path of this MerkleArrayProof.  # noqa: E501
        :rtype: list[str]
        """
        return self._path

    @path.setter
    def path(self, path):
        """Sets the path of this MerkleArrayProof.

        \\[pth\\]  # noqa: E501

        :param path: The path of this MerkleArrayProof.  # noqa: E501
        :type path: list[str]
        """

        self._path = path

    @property
    def tree_depth(self):
        """Gets the tree_depth of this MerkleArrayProof.  # noqa: E501

        \\[td\\]  # noqa: E501

        :return: The tree_depth of this MerkleArrayProof.  # noqa: E501
        :rtype: int
        """
        return self._tree_depth

    @tree_depth.setter
    def tree_depth(self, tree_depth):
        """Sets the tree_depth of this MerkleArrayProof.

        \\[td\\]  # noqa: E501

        :param tree_depth: The tree_depth of this MerkleArrayProof.  # noqa: E501
        :type tree_depth: int
        """

        self._tree_depth = tree_depth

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
        if not isinstance(other, MerkleArrayProof):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, MerkleArrayProof):
            return True

        return self.dictify() != other.dictify()
