# coding: utf-8


import pprint


class AccountApplicationResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "app_local_state": "ApplicationLocalState",
        "created_app": "ApplicationParams",
        "round": "int",
    }

    attribute_map = {
        "app_local_state": "app-local-state",
        "created_app": "created-app",
        "round": "round",
    }

    def __init__(
        self, *, app_local_state=None, created_app=None, round=None
    ):  # noqa: E501
        """AccountApplicationResponse - a model defined in OpenAPI"""  # noqa: E501

        self._app_local_state = None
        self._created_app = None
        self._round = None

        if app_local_state is not None:
            self.app_local_state = app_local_state
        if created_app is not None:
            self.created_app = created_app
        self.round = round

    @property
    def app_local_state(self):
        """Gets the app_local_state of this AccountApplicationResponse.  # noqa: E501

        \\[appl\\] the application local data stored in this account.  The raw account uses `AppLocalState` for this type.  # noqa: E501

        :return: The app_local_state of this AccountApplicationResponse.  # noqa: E501
        :rtype: ApplicationLocalState
        """
        return self._app_local_state

    @app_local_state.setter
    def app_local_state(self, app_local_state):
        """Sets the app_local_state of this AccountApplicationResponse.

        \\[appl\\] the application local data stored in this account.  The raw account uses `AppLocalState` for this type.  # noqa: E501

        :param app_local_state: The app_local_state of this AccountApplicationResponse.  # noqa: E501
        :type app_local_state: ApplicationLocalState
        """

        self._app_local_state = app_local_state

    @property
    def created_app(self):
        """Gets the created_app of this AccountApplicationResponse.  # noqa: E501

        \\[appp\\] parameters of the application created by this account including app global data.  The raw account uses `AppParams` for this type.  # noqa: E501

        :return: The created_app of this AccountApplicationResponse.  # noqa: E501
        :rtype: ApplicationParams
        """
        return self._created_app

    @created_app.setter
    def created_app(self, created_app):
        """Sets the created_app of this AccountApplicationResponse.

        \\[appp\\] parameters of the application created by this account including app global data.  The raw account uses `AppParams` for this type.  # noqa: E501

        :param created_app: The created_app of this AccountApplicationResponse.  # noqa: E501
        :type created_app: ApplicationParams
        """

        self._created_app = created_app

    @property
    def round(self):
        """Gets the round of this AccountApplicationResponse.  # noqa: E501

        The round for which this information is relevant.  # noqa: E501

        :return: The round of this AccountApplicationResponse.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this AccountApplicationResponse.

        The round for which this information is relevant.  # noqa: E501

        :param round: The round of this AccountApplicationResponse.  # noqa: E501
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
        if not isinstance(other, AccountApplicationResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountApplicationResponse):
            return True

        return self.dictify() != other.dictify()
