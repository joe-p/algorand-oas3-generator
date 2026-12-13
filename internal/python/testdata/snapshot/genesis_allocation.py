# coding: utf-8


import pprint


class GenesisAllocation(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"addr": "str", "comment": "str", "state": "object"}

    attribute_map = {"addr": "addr", "comment": "comment", "state": "state"}

    def __init__(self, *, addr=None, comment=None, state=None):  # noqa: E501
        """GenesisAllocation - a model defined in OpenAPI"""  # noqa: E501

        self._addr = None
        self._comment = None
        self._state = None

        self.addr = addr
        self.comment = comment
        self.state = state

    @property
    def addr(self):
        """Gets the addr of this GenesisAllocation.  # noqa: E501



        :return: The addr of this GenesisAllocation.  # noqa: E501
        :rtype: str
        """
        return self._addr

    @addr.setter
    def addr(self, addr):
        """Sets the addr of this GenesisAllocation.



        :param addr: The addr of this GenesisAllocation.  # noqa: E501
        :type addr: str
        """

        self._addr = addr

    @property
    def comment(self):
        """Gets the comment of this GenesisAllocation.  # noqa: E501



        :return: The comment of this GenesisAllocation.  # noqa: E501
        :rtype: str
        """
        return self._comment

    @comment.setter
    def comment(self, comment):
        """Sets the comment of this GenesisAllocation.



        :param comment: The comment of this GenesisAllocation.  # noqa: E501
        :type comment: str
        """

        self._comment = comment

    @property
    def state(self):
        """Gets the state of this GenesisAllocation.  # noqa: E501



        :return: The state of this GenesisAllocation.  # noqa: E501
        :rtype: object
        """
        return self._state

    @state.setter
    def state(self, state):
        """Sets the state of this GenesisAllocation.



        :param state: The state of this GenesisAllocation.  # noqa: E501
        :type state: object
        """

        self._state = state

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
        if not isinstance(other, GenesisAllocation):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, GenesisAllocation):
            return True

        return self.dictify() != other.dictify()
