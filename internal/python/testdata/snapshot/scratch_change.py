# coding: utf-8


import pprint


class ScratchChange(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"new_value": "AvmValue", "slot": "int"}

    attribute_map = {"new_value": "new-value", "slot": "slot"}

    def __init__(self, *, new_value=None, slot=None):  # noqa: E501
        """ScratchChange - a model defined in OpenAPI"""  # noqa: E501

        self._new_value = None
        self._slot = None

        self.new_value = new_value
        self.slot = slot

    @property
    def new_value(self):
        """Gets the new_value of this ScratchChange.  # noqa: E501

        Represents an AVM value.  # noqa: E501

        :return: The new_value of this ScratchChange.  # noqa: E501
        :rtype: AvmValue
        """
        return self._new_value

    @new_value.setter
    def new_value(self, new_value):
        """Sets the new_value of this ScratchChange.

        Represents an AVM value.  # noqa: E501

        :param new_value: The new_value of this ScratchChange.  # noqa: E501
        :type new_value: AvmValue
        """

        self._new_value = new_value

    @property
    def slot(self):
        """Gets the slot of this ScratchChange.  # noqa: E501

        The scratch slot written.  # noqa: E501

        :return: The slot of this ScratchChange.  # noqa: E501
        :rtype: int
        """
        return self._slot

    @slot.setter
    def slot(self, slot):
        """Sets the slot of this ScratchChange.

        The scratch slot written.  # noqa: E501

        :param slot: The slot of this ScratchChange.  # noqa: E501
        :type slot: int
        """

        self._slot = slot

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
        if not isinstance(other, ScratchChange):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ScratchChange):
            return True

        return self.dictify() != other.dictify()
