# coding: utf-8


import pprint


class AccountApplicationResource(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "app_local_state": "ApplicationLocalState",
        "created_at_round": "int",
        "deleted": "bool",
        "id": "int",
        "params": "ApplicationParams",
    }

    attribute_map = {
        "app_local_state": "app-local-state",
        "created_at_round": "created-at-round",
        "deleted": "deleted",
        "id": "id",
        "params": "params",
    }

    def __init__(
        self,
        *,
        app_local_state=None,
        created_at_round=None,
        deleted=None,
        id=None,
        params=None,
    ):  # noqa: E501
        """AccountApplicationResource - a model defined in OpenAPI"""  # noqa: E501

        self._app_local_state = None
        self._created_at_round = None
        self._deleted = None
        self._id = None
        self._params = None

        if app_local_state is not None:
            self.app_local_state = app_local_state
        if created_at_round is not None:
            self.created_at_round = created_at_round
        if deleted is not None:
            self.deleted = deleted
        self.id = id
        if params is not None:
            self.params = params

    @property
    def app_local_state(self):
        """Gets the app_local_state of this AccountApplicationResource.  # noqa: E501

        \\[appl\\] the application local data stored in this account.  The raw account uses `AppLocalState` for this type.  # noqa: E501

        :return: The app_local_state of this AccountApplicationResource.  # noqa: E501
        :rtype: ApplicationLocalState
        """
        return self._app_local_state

    @app_local_state.setter
    def app_local_state(self, app_local_state):
        """Sets the app_local_state of this AccountApplicationResource.

        \\[appl\\] the application local data stored in this account.  The raw account uses `AppLocalState` for this type.  # noqa: E501

        :param app_local_state: The app_local_state of this AccountApplicationResource.  # noqa: E501
        :type app_local_state: ApplicationLocalState
        """

        self._app_local_state = app_local_state

    @property
    def created_at_round(self):
        """Gets the created_at_round of this AccountApplicationResource.  # noqa: E501

        Round when the account opted into or created the application.  # noqa: E501

        :return: The created_at_round of this AccountApplicationResource.  # noqa: E501
        :rtype: int
        """
        return self._created_at_round

    @created_at_round.setter
    def created_at_round(self, created_at_round):
        """Sets the created_at_round of this AccountApplicationResource.

        Round when the account opted into or created the application.  # noqa: E501

        :param created_at_round: The created_at_round of this AccountApplicationResource.  # noqa: E501
        :type created_at_round: int
        """

        self._created_at_round = created_at_round

    @property
    def deleted(self):
        """Gets the deleted of this AccountApplicationResource.  # noqa: E501

        Whether the application has been deleted.  # noqa: E501

        :return: The deleted of this AccountApplicationResource.  # noqa: E501
        :rtype: bool
        """
        return self._deleted

    @deleted.setter
    def deleted(self, deleted):
        """Sets the deleted of this AccountApplicationResource.

        Whether the application has been deleted.  # noqa: E501

        :param deleted: The deleted of this AccountApplicationResource.  # noqa: E501
        :type deleted: bool
        """

        self._deleted = deleted

    @property
    def id(self):
        """Gets the id of this AccountApplicationResource.  # noqa: E501

        The application ID.  # noqa: E501

        :return: The id of this AccountApplicationResource.  # noqa: E501
        :rtype: int
        """
        return self._id

    @id.setter
    def id(self, id):
        """Sets the id of this AccountApplicationResource.

        The application ID.  # noqa: E501

        :param id: The id of this AccountApplicationResource.  # noqa: E501
        :type id: int
        """

        self._id = id

    @property
    def params(self):
        """Gets the params of this AccountApplicationResource.  # noqa: E501

        \\[appp\\] parameters of the application created by this account including app global data.  The raw account uses `AppParams` for this type. Only present if the account is the creator and `include=params` is specified.  # noqa: E501

        :return: The params of this AccountApplicationResource.  # noqa: E501
        :rtype: ApplicationParams
        """
        return self._params

    @params.setter
    def params(self, params):
        """Sets the params of this AccountApplicationResource.

        \\[appp\\] parameters of the application created by this account including app global data.  The raw account uses `AppParams` for this type. Only present if the account is the creator and `include=params` is specified.  # noqa: E501

        :param params: The params of this AccountApplicationResource.  # noqa: E501
        :type params: ApplicationParams
        """

        self._params = params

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
        if not isinstance(other, AccountApplicationResource):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountApplicationResource):
            return True

        return self.dictify() != other.dictify()
