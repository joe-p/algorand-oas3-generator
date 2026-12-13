# coding: utf-8


import pprint


class BoxDescriptor(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"name": "str", "value": "str"}

    attribute_map = {"name": "name", "value": "value"}

    def __init__(self, *, name=None, value=None):  # noqa: E501
        """BoxDescriptor - a model defined in OpenAPI"""  # noqa: E501

        self._name = None
        self._value = None

        self.name = name
        if value is not None:
            self.value = value

    @property
    def name(self):
        """Gets the name of this BoxDescriptor.  # noqa: E501

        Base64 encoded box name  # noqa: E501

        :return: The name of this BoxDescriptor.  # noqa: E501
        :rtype: str
        """
        return self._name

    @name.setter
    def name(self, name):
        """Sets the name of this BoxDescriptor.

        Base64 encoded box name  # noqa: E501

        :param name: The name of this BoxDescriptor.  # noqa: E501
        :type name: str
        """

        self._name = name

    @property
    def value(self):
        """Gets the value of this BoxDescriptor.  # noqa: E501

        Base64 encoded box value. Present only when the `values` query parameter is set to true.  # noqa: E501

        :return: The value of this BoxDescriptor.  # noqa: E501
        :rtype: str
        """
        return self._value

    @value.setter
    def value(self, value):
        """Sets the value of this BoxDescriptor.

        Base64 encoded box value. Present only when the `values` query parameter is set to true.  # noqa: E501

        :param value: The value of this BoxDescriptor.  # noqa: E501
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
        if not isinstance(other, BoxDescriptor):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BoxDescriptor):
            return True

        return self.dictify() != other.dictify()
