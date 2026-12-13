# coding: utf-8


import pprint


class GetBlockTimeStampOffsetResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"offset": "int"}

    attribute_map = {"offset": "offset"}

    def __init__(self, *, offset=None):  # noqa: E501
        """GetBlockTimeStampOffsetResponse - a model defined in OpenAPI"""  # noqa: E501

        self._offset = None

        self.offset = offset

    @property
    def offset(self):
        """Gets the offset of this GetBlockTimeStampOffsetResponse.  # noqa: E501

        Timestamp offset in seconds.  # noqa: E501

        :return: The offset of this GetBlockTimeStampOffsetResponse.  # noqa: E501
        :rtype: int
        """
        return self._offset

    @offset.setter
    def offset(self, offset):
        """Sets the offset of this GetBlockTimeStampOffsetResponse.

        Timestamp offset in seconds.  # noqa: E501

        :param offset: The offset of this GetBlockTimeStampOffsetResponse.  # noqa: E501
        :type offset: int
        """

        self._offset = offset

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
        if not isinstance(other, GetBlockTimeStampOffsetResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, GetBlockTimeStampOffsetResponse):
            return True

        return self.dictify() != other.dictify()
