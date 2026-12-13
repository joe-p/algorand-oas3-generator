# coding: utf-8


import pprint


class BlockTxidsResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"block_txids": "list[str]"}

    attribute_map = {"block_txids": "blockTxids"}

    def __init__(self, *, block_txids=None):  # noqa: E501
        """BlockTxidsResponse - a model defined in OpenAPI"""  # noqa: E501

        self._block_txids = None

        self.block_txids = block_txids

    @property
    def block_txids(self):
        """Gets the block_txids of this BlockTxidsResponse.  # noqa: E501

        Block transaction IDs.  # noqa: E501

        :return: The block_txids of this BlockTxidsResponse.  # noqa: E501
        :rtype: list[str]
        """
        return self._block_txids

    @block_txids.setter
    def block_txids(self, block_txids):
        """Sets the block_txids of this BlockTxidsResponse.

        Block transaction IDs.  # noqa: E501

        :param block_txids: The block_txids of this BlockTxidsResponse.  # noqa: E501
        :type block_txids: list[str]
        """

        self._block_txids = block_txids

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
        if not isinstance(other, BlockTxidsResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockTxidsResponse):
            return True

        return self.dictify() != other.dictify()
