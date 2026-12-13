# coding: utf-8


import pprint


class BlockResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"block": "object", "cert": "object"}

    attribute_map = {"block": "block", "cert": "cert"}

    def __init__(self, *, block=None, cert=None):  # noqa: E501
        """BlockResponse - a model defined in OpenAPI"""  # noqa: E501

        self._block = None
        self._cert = None

        self.block = block
        if cert is not None:
            self.cert = cert

    @property
    def block(self):
        """Gets the block of this BlockResponse.  # noqa: E501

        Block header data and optional payset of transactions.  # noqa: E501

        :return: The block of this BlockResponse.  # noqa: E501
        :rtype: object
        """
        return self._block

    @block.setter
    def block(self, block):
        """Sets the block of this BlockResponse.

        Block header data and optional payset of transactions.  # noqa: E501

        :param block: The block of this BlockResponse.  # noqa: E501
        :type block: object
        """

        self._block = block

    @property
    def cert(self):
        """Gets the cert of this BlockResponse.  # noqa: E501

        Cryptographic certificate proving agreement was reached on a block. Only included when format is msgpack.  # noqa: E501

        :return: The cert of this BlockResponse.  # noqa: E501
        :rtype: object
        """
        return self._cert

    @cert.setter
    def cert(self, cert):
        """Sets the cert of this BlockResponse.

        Cryptographic certificate proving agreement was reached on a block. Only included when format is msgpack.  # noqa: E501

        :param cert: The cert of this BlockResponse.  # noqa: E501
        :type cert: object
        """

        self._cert = cert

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
        if not isinstance(other, BlockResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockResponse):
            return True

        return self.dictify() != other.dictify()
