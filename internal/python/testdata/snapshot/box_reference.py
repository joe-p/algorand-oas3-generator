# coding: utf-8


import pprint


class BoxReference(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"app": "int", "name": "str"}

    attribute_map = {"app": "app", "name": "name"}

    def __init__(self, *, app=None, name=None):  # noqa: E501
        """BoxReference - a model defined in OpenAPI"""  # noqa: E501

        self._app = None
        self._name = None

        self.app = app
        self.name = name

    @property
    def app(self):
        """Gets the app of this BoxReference.  # noqa: E501

        Application ID which this box belongs to  # noqa: E501

        :return: The app of this BoxReference.  # noqa: E501
        :rtype: int
        """
        return self._app

    @app.setter
    def app(self, app):
        """Sets the app of this BoxReference.

        Application ID which this box belongs to  # noqa: E501

        :param app: The app of this BoxReference.  # noqa: E501
        :type app: int
        """

        self._app = app

    @property
    def name(self):
        """Gets the name of this BoxReference.  # noqa: E501

        Base64 encoded box name  # noqa: E501

        :return: The name of this BoxReference.  # noqa: E501
        :rtype: str
        """
        return self._name

    @name.setter
    def name(self, name):
        """Sets the name of this BoxReference.

        Base64 encoded box name  # noqa: E501

        :param name: The name of this BoxReference.  # noqa: E501
        :type name: str
        """

        self._name = name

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
        if not isinstance(other, BoxReference):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BoxReference):
            return True

        return self.dictify() != other.dictify()
