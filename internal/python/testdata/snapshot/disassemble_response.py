# coding: utf-8


import pprint


class DisassembleResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"result": "str"}

    attribute_map = {"result": "result"}

    def __init__(self, *, result=None):  # noqa: E501
        """DisassembleResponse - a model defined in OpenAPI"""  # noqa: E501

        self._result = None

        self.result = result

    @property
    def result(self):
        """Gets the result of this DisassembleResponse.  # noqa: E501

        disassembled Teal code  # noqa: E501

        :return: The result of this DisassembleResponse.  # noqa: E501
        :rtype: str
        """
        return self._result

    @result.setter
    def result(self, result):
        """Sets the result of this DisassembleResponse.

        disassembled Teal code  # noqa: E501

        :param result: The result of this DisassembleResponse.  # noqa: E501
        :type result: str
        """

        self._result = result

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
        if not isinstance(other, DisassembleResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, DisassembleResponse):
            return True

        return self.dictify() != other.dictify()
