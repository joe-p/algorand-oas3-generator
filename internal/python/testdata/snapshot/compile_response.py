# coding: utf-8


import pprint


class CompileResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"hash": "str", "result": "str", "sourcemap": "object"}

    attribute_map = {
        "hash": "hash",
        "result": "result",
        "sourcemap": "sourcemap",
    }

    def __init__(
        self, *, hash=None, result=None, sourcemap=None
    ):  # noqa: E501
        """CompileResponse - a model defined in OpenAPI"""  # noqa: E501

        self._hash = None
        self._result = None
        self._sourcemap = None

        self.hash = hash
        self.result = result
        if sourcemap is not None:
            self.sourcemap = sourcemap

    @property
    def hash(self):
        """Gets the hash of this CompileResponse.  # noqa: E501

        base32 SHA512_256 of program bytes (Address style)  # noqa: E501

        :return: The hash of this CompileResponse.  # noqa: E501
        :rtype: str
        """
        return self._hash

    @hash.setter
    def hash(self, hash):
        """Sets the hash of this CompileResponse.

        base32 SHA512_256 of program bytes (Address style)  # noqa: E501

        :param hash: The hash of this CompileResponse.  # noqa: E501
        :type hash: str
        """

        self._hash = hash

    @property
    def result(self):
        """Gets the result of this CompileResponse.  # noqa: E501

        base64 encoded program bytes  # noqa: E501

        :return: The result of this CompileResponse.  # noqa: E501
        :rtype: str
        """
        return self._result

    @result.setter
    def result(self, result):
        """Sets the result of this CompileResponse.

        base64 encoded program bytes  # noqa: E501

        :param result: The result of this CompileResponse.  # noqa: E501
        :type result: str
        """

        self._result = result

    @property
    def sourcemap(self):
        """Gets the sourcemap of this CompileResponse.  # noqa: E501

        Source map for a compiled TEAL program following Source Map Revision 3.  # noqa: E501

        :return: The sourcemap of this CompileResponse.  # noqa: E501
        :rtype: object
        """
        return self._sourcemap

    @sourcemap.setter
    def sourcemap(self, sourcemap):
        """Sets the sourcemap of this CompileResponse.

        Source map for a compiled TEAL program following Source Map Revision 3.  # noqa: E501

        :param sourcemap: The sourcemap of this CompileResponse.  # noqa: E501
        :type sourcemap: object
        """

        self._sourcemap = sourcemap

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
        if not isinstance(other, CompileResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, CompileResponse):
            return True

        return self.dictify() != other.dictify()
