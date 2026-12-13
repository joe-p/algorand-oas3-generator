# coding: utf-8


import pprint


class Box(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"name": "str", "round": "int", "value": "str"}

    attribute_map = {"name": "name", "round": "round", "value": "value"}

    def __init__(self, *, name=None, round=None, value=None):  # noqa: E501
        """Box - a model defined in OpenAPI"""  # noqa: E501

        self._name = None
        self._round = None
        self._value = None

        self.name = name
        self.round = round
        self.value = value

    @property
    def name(self):
        """Gets the name of this Box.  # noqa: E501

        The box name, base64 encoded  # noqa: E501

        :return: The name of this Box.  # noqa: E501
        :rtype: str
        """
        return self._name

    @name.setter
    def name(self, name):
        """Sets the name of this Box.

        The box name, base64 encoded  # noqa: E501

        :param name: The name of this Box.  # noqa: E501
        :type name: str
        """

        self._name = name

    @property
    def round(self):
        """Gets the round of this Box.  # noqa: E501

        The round for which this information is relevant  # noqa: E501

        :return: The round of this Box.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this Box.

        The round for which this information is relevant  # noqa: E501

        :param round: The round of this Box.  # noqa: E501
        :type round: int
        """

        self._round = round

    @property
    def value(self):
        """Gets the value of this Box.  # noqa: E501

        The box value, base64 encoded.  # noqa: E501

        :return: The value of this Box.  # noqa: E501
        :rtype: str
        """
        return self._value

    @value.setter
    def value(self, value):
        """Sets the value of this Box.

        The box value, base64 encoded.  # noqa: E501

        :param value: The value of this Box.  # noqa: E501
        :type value: str
        """

        self._value = value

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
        if not isinstance(other, Box):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Box):
            return True

        return self.dictify() != other.dictify()
