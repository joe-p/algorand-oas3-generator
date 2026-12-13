# coding: utf-8


import pprint


class AppCallLogs(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "application_index": "int",
        "logs": "list[str]",
        "tx_id": "str",
    }

    attribute_map = {
        "application_index": "application-index",
        "logs": "logs",
        "tx_id": "txId",
    }

    def __init__(
        self, *, application_index=None, logs=None, tx_id=None
    ):  # noqa: E501
        """AppCallLogs - a model defined in OpenAPI"""  # noqa: E501

        self._application_index = None
        self._logs = None
        self._tx_id = None

        self.application_index = application_index
        self.logs = logs
        self.tx_id = tx_id

    @property
    def application_index(self):
        """Gets the application_index of this AppCallLogs.  # noqa: E501

        The application from which the logs were generated  # noqa: E501

        :return: The application_index of this AppCallLogs.  # noqa: E501
        :rtype: int
        """
        return self._application_index

    @application_index.setter
    def application_index(self, application_index):
        """Sets the application_index of this AppCallLogs.

        The application from which the logs were generated  # noqa: E501

        :param application_index: The application_index of this AppCallLogs.  # noqa: E501
        :type application_index: int
        """

        self._application_index = application_index

    @property
    def logs(self):
        """Gets the logs of this AppCallLogs.  # noqa: E501

        An array of logs  # noqa: E501

        :return: The logs of this AppCallLogs.  # noqa: E501
        :rtype: list[str]
        """
        return self._logs

    @logs.setter
    def logs(self, logs):
        """Sets the logs of this AppCallLogs.

        An array of logs  # noqa: E501

        :param logs: The logs of this AppCallLogs.  # noqa: E501
        :type logs: list[str]
        """

        self._logs = logs

    @property
    def tx_id(self):
        """Gets the tx_id of this AppCallLogs.  # noqa: E501

        The transaction ID of the outer app call that lead to these logs  # noqa: E501

        :return: The tx_id of this AppCallLogs.  # noqa: E501
        :rtype: str
        """
        return self._tx_id

    @tx_id.setter
    def tx_id(self, tx_id):
        """Sets the tx_id of this AppCallLogs.

        The transaction ID of the outer app call that lead to these logs  # noqa: E501

        :param tx_id: The tx_id of this AppCallLogs.  # noqa: E501
        :type tx_id: str
        """

        self._tx_id = tx_id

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
        if not isinstance(other, AppCallLogs):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AppCallLogs):
            return True

        return self.dictify() != other.dictify()
