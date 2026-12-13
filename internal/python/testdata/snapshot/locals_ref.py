# coding: utf-8


import pprint


class LocalsRef(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"address": "str", "app": "int"}

    attribute_map = {"address": "address", "app": "app"}

    def __init__(self, *, address=None, app=None):  # noqa: E501
        """LocalsRef - a model defined in OpenAPI"""  # noqa: E501

        self._address = None
        self._app = None

        self.address = address
        self.app = app

    @property
    def address(self):
        """Gets the address of this LocalsRef.  # noqa: E501

        \\[d\\] Address in access list, or the sender of the transaction.  # noqa: E501

        :return: The address of this LocalsRef.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this LocalsRef.

        \\[d\\] Address in access list, or the sender of the transaction.  # noqa: E501

        :param address: The address of this LocalsRef.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def app(self):
        """Gets the app of this LocalsRef.  # noqa: E501

        \\[p\\] Application ID for app in access list, or zero if referring to the called application.  # noqa: E501

        :return: The app of this LocalsRef.  # noqa: E501
        :rtype: int
        """
        return self._app

    @app.setter
    def app(self, app):
        """Sets the app of this LocalsRef.

        \\[p\\] Application ID for app in access list, or zero if referring to the called application.  # noqa: E501

        :param app: The app of this LocalsRef.  # noqa: E501
        :type app: int
        """

        self._app = app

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
        if not isinstance(other, LocalsRef):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, LocalsRef):
            return True

        return self.dictify() != other.dictify()
