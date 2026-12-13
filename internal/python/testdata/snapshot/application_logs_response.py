# coding: utf-8


import pprint


class ApplicationLogsResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "application_id": "int",
        "current_round": "int",
        "log_data": "list[ApplicationLogData]",
        "next_token": "str",
    }

    attribute_map = {
        "application_id": "application-id",
        "current_round": "current-round",
        "log_data": "log-data",
        "next_token": "next-token",
    }

    def __init__(
        self,
        *,
        application_id=None,
        current_round=None,
        log_data=None,
        next_token=None,
    ):  # noqa: E501
        """ApplicationLogsResponse - a model defined in OpenAPI"""  # noqa: E501

        self._application_id = None
        self._current_round = None
        self._log_data = None
        self._next_token = None

        self.application_id = application_id
        self.current_round = current_round
        if log_data is not None:
            self.log_data = log_data
        if next_token is not None:
            self.next_token = next_token

    @property
    def application_id(self):
        """Gets the application_id of this ApplicationLogsResponse.  # noqa: E501

        \\[appidx\\] application index.  # noqa: E501

        :return: The application_id of this ApplicationLogsResponse.  # noqa: E501
        :rtype: int
        """
        return self._application_id

    @application_id.setter
    def application_id(self, application_id):
        """Sets the application_id of this ApplicationLogsResponse.

        \\[appidx\\] application index.  # noqa: E501

        :param application_id: The application_id of this ApplicationLogsResponse.  # noqa: E501
        :type application_id: int
        """

        self._application_id = application_id

    @property
    def current_round(self):
        """Gets the current_round of this ApplicationLogsResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this ApplicationLogsResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this ApplicationLogsResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this ApplicationLogsResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

    @property
    def log_data(self):
        """Gets the log_data of this ApplicationLogsResponse.  # noqa: E501



        :return: The log_data of this ApplicationLogsResponse.  # noqa: E501
        :rtype: list[ApplicationLogData]
        """
        return self._log_data

    @log_data.setter
    def log_data(self, log_data):
        """Sets the log_data of this ApplicationLogsResponse.



        :param log_data: The log_data of this ApplicationLogsResponse.  # noqa: E501
        :type log_data: list[ApplicationLogData]
        """

        self._log_data = log_data

    @property
    def next_token(self):
        """Gets the next_token of this ApplicationLogsResponse.  # noqa: E501

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :return: The next_token of this ApplicationLogsResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_token

    @next_token.setter
    def next_token(self, next_token):
        """Sets the next_token of this ApplicationLogsResponse.

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :param next_token: The next_token of this ApplicationLogsResponse.  # noqa: E501
        :type next_token: str
        """

        self._next_token = next_token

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
        if not isinstance(other, ApplicationLogsResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationLogsResponse):
            return True

        return self.dictify() != other.dictify()
