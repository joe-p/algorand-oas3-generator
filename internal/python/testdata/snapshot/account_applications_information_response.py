# coding: utf-8


import pprint


class AccountApplicationsInformationResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "application_resources": "list[AccountApplicationResource]",
        "next_token": "str",
        "round": "int",
    }

    attribute_map = {
        "application_resources": "application-resources",
        "next_token": "next-token",
        "round": "round",
    }

    def __init__(
        self, *, application_resources=None, next_token=None, round=None
    ):  # noqa: E501
        """AccountApplicationsInformationResponse - a model defined in OpenAPI"""  # noqa: E501

        self._application_resources = None
        self._next_token = None
        self._round = None

        if application_resources is not None:
            self.application_resources = application_resources
        if next_token is not None:
            self.next_token = next_token
        self.round = round

    @property
    def application_resources(self):
        """Gets the application_resources of this AccountApplicationsInformationResponse.  # noqa: E501



        :return: The application_resources of this AccountApplicationsInformationResponse.  # noqa: E501
        :rtype: list[AccountApplicationResource]
        """
        return self._application_resources

    @application_resources.setter
    def application_resources(self, application_resources):
        """Sets the application_resources of this AccountApplicationsInformationResponse.



        :param application_resources: The application_resources of this AccountApplicationsInformationResponse.  # noqa: E501
        :type application_resources: list[AccountApplicationResource]
        """

        self._application_resources = application_resources

    @property
    def next_token(self):
        """Gets the next_token of this AccountApplicationsInformationResponse.  # noqa: E501

        Used for pagination, when making another request provide this token with the next parameter. The next token is the next application ID to use as the pagination cursor.  # noqa: E501

        :return: The next_token of this AccountApplicationsInformationResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_token

    @next_token.setter
    def next_token(self, next_token):
        """Sets the next_token of this AccountApplicationsInformationResponse.

        Used for pagination, when making another request provide this token with the next parameter. The next token is the next application ID to use as the pagination cursor.  # noqa: E501

        :param next_token: The next_token of this AccountApplicationsInformationResponse.  # noqa: E501
        :type next_token: str
        """

        self._next_token = next_token

    @property
    def round(self):
        """Gets the round of this AccountApplicationsInformationResponse.  # noqa: E501

        The round for which this information is relevant.  # noqa: E501

        :return: The round of this AccountApplicationsInformationResponse.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this AccountApplicationsInformationResponse.

        The round for which this information is relevant.  # noqa: E501

        :param round: The round of this AccountApplicationsInformationResponse.  # noqa: E501
        :type round: int
        """

        self._round = round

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
        if not isinstance(other, AccountApplicationsInformationResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountApplicationsInformationResponse):
            return True

        return self.dictify() != other.dictify()
