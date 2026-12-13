# coding: utf-8


import pprint


class EvalDelta(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"action": "int", "bytes": "str", "uint": "int"}

    attribute_map = {"action": "action", "bytes": "bytes", "uint": "uint"}

    def __init__(self, *, action=None, bytes=None, uint=None):  # noqa: E501
        """EvalDelta - a model defined in OpenAPI"""  # noqa: E501

        self._action = None
        self._bytes = None
        self._uint = None

        self.action = action
        if bytes is not None:
            self.bytes = bytes
        if uint is not None:
            self.uint = uint

    @property
    def action(self):
        """Gets the action of this EvalDelta.  # noqa: E501

        \\[at\\] delta action.  # noqa: E501

        :return: The action of this EvalDelta.  # noqa: E501
        :rtype: int
        """
        return self._action

    @action.setter
    def action(self, action):
        """Sets the action of this EvalDelta.

        \\[at\\] delta action.  # noqa: E501

        :param action: The action of this EvalDelta.  # noqa: E501
        :type action: int
        """

        self._action = action

    @property
    def bytes(self):
        """Gets the bytes of this EvalDelta.  # noqa: E501

        \\[bs\\] bytes value.  # noqa: E501

        :return: The bytes of this EvalDelta.  # noqa: E501
        :rtype: str
        """
        return self._bytes

    @bytes.setter
    def bytes(self, bytes):
        """Sets the bytes of this EvalDelta.

        \\[bs\\] bytes value.  # noqa: E501

        :param bytes: The bytes of this EvalDelta.  # noqa: E501
        :type bytes: str
        """

        self._bytes = bytes

    @property
    def uint(self):
        """Gets the uint of this EvalDelta.  # noqa: E501

        \\[ui\\] uint value.  # noqa: E501

        :return: The uint of this EvalDelta.  # noqa: E501
        :rtype: int
        """
        return self._uint

    @uint.setter
    def uint(self, uint):
        """Sets the uint of this EvalDelta.

        \\[ui\\] uint value.  # noqa: E501

        :param uint: The uint of this EvalDelta.  # noqa: E501
        :type uint: int
        """

        self._uint = uint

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
        if not isinstance(other, EvalDelta):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, EvalDelta):
            return True

        return self.dictify() != other.dictify()
