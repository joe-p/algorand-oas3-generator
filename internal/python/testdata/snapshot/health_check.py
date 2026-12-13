# coding: utf-8


import pprint


class HealthCheck(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "data": "object",
        "db_available": "bool",
        "errors": "list[str]",
        "is_migrating": "bool",
        "message": "str",
        "round": "int",
        "version": "str",
    }

    attribute_map = {
        "data": "data",
        "db_available": "db-available",
        "errors": "errors",
        "is_migrating": "is-migrating",
        "message": "message",
        "round": "round",
        "version": "version",
    }

    def __init__(
        self,
        *,
        data=None,
        db_available=None,
        errors=None,
        is_migrating=None,
        message=None,
        round=None,
        version=None,
    ):  # noqa: E501
        """HealthCheck - a model defined in OpenAPI"""  # noqa: E501

        self._data = None
        self._db_available = None
        self._errors = None
        self._is_migrating = None
        self._message = None
        self._round = None
        self._version = None

        if data is not None:
            self.data = data
        self.db_available = db_available
        if errors is not None:
            self.errors = errors
        self.is_migrating = is_migrating
        self.message = message
        self.round = round
        self.version = version

    @property
    def data(self):
        """Gets the data of this HealthCheck.  # noqa: E501



        :return: The data of this HealthCheck.  # noqa: E501
        :rtype: object
        """
        return self._data

    @data.setter
    def data(self, data):
        """Sets the data of this HealthCheck.



        :param data: The data of this HealthCheck.  # noqa: E501
        :type data: object
        """

        self._data = data

    @property
    def db_available(self):
        """Gets the db_available of this HealthCheck.  # noqa: E501



        :return: The db_available of this HealthCheck.  # noqa: E501
        :rtype: bool
        """
        return self._db_available

    @db_available.setter
    def db_available(self, db_available):
        """Sets the db_available of this HealthCheck.



        :param db_available: The db_available of this HealthCheck.  # noqa: E501
        :type db_available: bool
        """

        self._db_available = db_available

    @property
    def errors(self):
        """Gets the errors of this HealthCheck.  # noqa: E501



        :return: The errors of this HealthCheck.  # noqa: E501
        :rtype: list[str]
        """
        return self._errors

    @errors.setter
    def errors(self, errors):
        """Sets the errors of this HealthCheck.



        :param errors: The errors of this HealthCheck.  # noqa: E501
        :type errors: list[str]
        """

        self._errors = errors

    @property
    def is_migrating(self):
        """Gets the is_migrating of this HealthCheck.  # noqa: E501



        :return: The is_migrating of this HealthCheck.  # noqa: E501
        :rtype: bool
        """
        return self._is_migrating

    @is_migrating.setter
    def is_migrating(self, is_migrating):
        """Sets the is_migrating of this HealthCheck.



        :param is_migrating: The is_migrating of this HealthCheck.  # noqa: E501
        :type is_migrating: bool
        """

        self._is_migrating = is_migrating

    @property
    def message(self):
        """Gets the message of this HealthCheck.  # noqa: E501



        :return: The message of this HealthCheck.  # noqa: E501
        :rtype: str
        """
        return self._message

    @message.setter
    def message(self, message):
        """Sets the message of this HealthCheck.



        :param message: The message of this HealthCheck.  # noqa: E501
        :type message: str
        """

        self._message = message

    @property
    def round(self):
        """Gets the round of this HealthCheck.  # noqa: E501



        :return: The round of this HealthCheck.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this HealthCheck.



        :param round: The round of this HealthCheck.  # noqa: E501
        :type round: int
        """

        self._round = round

    @property
    def version(self):
        """Gets the version of this HealthCheck.  # noqa: E501

        Current version.  # noqa: E501

        :return: The version of this HealthCheck.  # noqa: E501
        :rtype: str
        """
        return self._version

    @version.setter
    def version(self, version):
        """Sets the version of this HealthCheck.

        Current version.  # noqa: E501

        :param version: The version of this HealthCheck.  # noqa: E501
        :type version: str
        """

        self._version = version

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
        if not isinstance(other, HealthCheck):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, HealthCheck):
            return True

        return self.dictify() != other.dictify()
