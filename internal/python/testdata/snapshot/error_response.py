# coding: utf-8


import pprint


class ErrorResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"data": "object", "message": "str"}

    attribute_map = {"data": "data", "message": "message"}

    def __init__(self, *, data=None, message=None):  # noqa: E501
        """ErrorResponse - a model defined in OpenAPI"""  # noqa: E501

        self._data = None
        self._message = None

        if data is not None:
            self.data = data
        self.message = message

    @property
    def data(self):
        """Gets the data of this ErrorResponse.  # noqa: E501

        Additional structured error data, if any.  # noqa: E501

        :return: The data of this ErrorResponse.  # noqa: E501
        :rtype: object
        """
        return self._data

    @data.setter
    def data(self, data):
        """Sets the data of this ErrorResponse.

        Additional structured error data, if any.  # noqa: E501

        :param data: The data of this ErrorResponse.  # noqa: E501
        :type data: object
        """

        self._data = data

    @property
    def message(self):
        """Gets the message of this ErrorResponse.  # noqa: E501



        :return: The message of this ErrorResponse.  # noqa: E501
        :rtype: str
        """
        return self._message

    @message.setter
    def message(self, message):
        """Sets the message of this ErrorResponse.



        :param message: The message of this ErrorResponse.  # noqa: E501
        :type message: str
        """

        self._message = message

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
        if not isinstance(other, ErrorResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ErrorResponse):
            return True

        return self.dictify() != other.dictify()
