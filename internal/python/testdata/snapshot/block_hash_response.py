# coding: utf-8


import pprint


class BlockHashResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"block_hash": "str"}

    attribute_map = {"block_hash": "blockHash"}

    def __init__(self, *, block_hash=None):  # noqa: E501
        """BlockHashResponse - a model defined in OpenAPI"""  # noqa: E501

        self._block_hash = None

        self.block_hash = block_hash

    @property
    def block_hash(self):
        """Gets the block_hash of this BlockHashResponse.  # noqa: E501

        Block header hash.  # noqa: E501

        :return: The block_hash of this BlockHashResponse.  # noqa: E501
        :rtype: str
        """
        return self._block_hash

    @block_hash.setter
    def block_hash(self, block_hash):
        """Sets the block_hash of this BlockHashResponse.

        Block header hash.  # noqa: E501

        :param block_hash: The block_hash of this BlockHashResponse.  # noqa: E501
        :type block_hash: str
        """

        self._block_hash = block_hash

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
        if not isinstance(other, BlockHashResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockHashResponse):
            return True

        return self.dictify() != other.dictify()
