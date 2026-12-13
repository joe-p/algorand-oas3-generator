# coding: utf-8


import pprint


class ApplicationResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"application": "Application", "current_round": "int"}

    attribute_map = {
        "application": "application",
        "current_round": "current-round",
    }

    def __init__(self, *, application=None, current_round=None):  # noqa: E501
        """ApplicationResponse - a model defined in OpenAPI"""  # noqa: E501

        self._application = None
        self._current_round = None

        if application is not None:
            self.application = application
        self.current_round = current_round

    @property
    def application(self):
        """Gets the application of this ApplicationResponse.  # noqa: E501

        Application index and its parameters  # noqa: E501

        :return: The application of this ApplicationResponse.  # noqa: E501
        :rtype: Application
        """
        return self._application

    @application.setter
    def application(self, application):
        """Sets the application of this ApplicationResponse.

        Application index and its parameters  # noqa: E501

        :param application: The application of this ApplicationResponse.  # noqa: E501
        :type application: Application
        """

        self._application = application

    @property
    def current_round(self):
        """Gets the current_round of this ApplicationResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this ApplicationResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this ApplicationResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this ApplicationResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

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
        if not isinstance(other, ApplicationResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationResponse):
            return True

        return self.dictify() != other.dictify()
