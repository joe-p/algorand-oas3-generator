# coding: utf-8


import pprint


class ApplicationLocalState(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "id": "int",
        "schema": "ApplicationStateSchema",
        "key_value": "list[TealKeyValue]",
        "closed_out_at_round": "int",
        "deleted": "bool",
        "opted_in_at_round": "int",
    }

    attribute_map = {
        "id": "id",
        "schema": "schema",
        "key_value": "key-value",
        "closed_out_at_round": "closed-out-at-round",
        "deleted": "deleted",
        "opted_in_at_round": "opted-in-at-round",
    }

    def __init__(
        self,
        id=None,
        schema=None,
        key_value=None,
        *,
        closed_out_at_round=None,
        deleted=None,
        opted_in_at_round=None,
    ):  # noqa: E501
        """ApplicationLocalState - a model defined in OpenAPI"""  # noqa: E501

        self._id = None
        self._schema = None
        self._key_value = None
        self._closed_out_at_round = None
        self._deleted = None
        self._opted_in_at_round = None

        self.id = id
        self.schema = schema
        if key_value is not None:
            self.key_value = key_value
        if closed_out_at_round is not None:
            self.closed_out_at_round = closed_out_at_round
        if deleted is not None:
            self.deleted = deleted
        if opted_in_at_round is not None:
            self.opted_in_at_round = opted_in_at_round

    @property
    def id(self):
        """Gets the id of this ApplicationLocalState.  # noqa: E501

        The application which this local state is for.  # noqa: E501

        :return: The id of this ApplicationLocalState.  # noqa: E501
        :rtype: int
        """
        return self._id

    @id.setter
    def id(self, id):
        """Sets the id of this ApplicationLocalState.

        The application which this local state is for.  # noqa: E501

        :param id: The id of this ApplicationLocalState.  # noqa: E501
        :type id: int
        """

        self._id = id

    @property
    def schema(self):
        """Gets the schema of this ApplicationLocalState.  # noqa: E501

        \\[hsch\\] schema.  # noqa: E501

        :return: The schema of this ApplicationLocalState.  # noqa: E501
        :rtype: ApplicationStateSchema
        """
        return self._schema

    @schema.setter
    def schema(self, schema):
        """Sets the schema of this ApplicationLocalState.

        \\[hsch\\] schema.  # noqa: E501

        :param schema: The schema of this ApplicationLocalState.  # noqa: E501
        :type schema: ApplicationStateSchema
        """

        self._schema = schema

    @property
    def key_value(self):
        """Gets the key_value of this ApplicationLocalState.  # noqa: E501

        \\[tkv\\] storage.  # noqa: E501

        :return: The key_value of this ApplicationLocalState.  # noqa: E501
        :rtype: list[TealKeyValue]
        """
        return self._key_value

    @key_value.setter
    def key_value(self, key_value):
        """Sets the key_value of this ApplicationLocalState.

        \\[tkv\\] storage.  # noqa: E501

        :param key_value: The key_value of this ApplicationLocalState.  # noqa: E501
        :type key_value: list[TealKeyValue]
        """

        self._key_value = key_value

    @property
    def closed_out_at_round(self):
        """Gets the closed_out_at_round of this ApplicationLocalState.  # noqa: E501

        Round when account closed out of the application.  # noqa: E501

        :return: The closed_out_at_round of this ApplicationLocalState.  # noqa: E501
        :rtype: int
        """
        return self._closed_out_at_round

    @closed_out_at_round.setter
    def closed_out_at_round(self, closed_out_at_round):
        """Sets the closed_out_at_round of this ApplicationLocalState.

        Round when account closed out of the application.  # noqa: E501

        :param closed_out_at_round: The closed_out_at_round of this ApplicationLocalState.  # noqa: E501
        :type closed_out_at_round: int
        """

        self._closed_out_at_round = closed_out_at_round

    @property
    def deleted(self):
        """Gets the deleted of this ApplicationLocalState.  # noqa: E501

        Whether or not the application local state is currently deleted from its account.  # noqa: E501

        :return: The deleted of this ApplicationLocalState.  # noqa: E501
        :rtype: bool
        """
        return self._deleted

    @deleted.setter
    def deleted(self, deleted):
        """Sets the deleted of this ApplicationLocalState.

        Whether or not the application local state is currently deleted from its account.  # noqa: E501

        :param deleted: The deleted of this ApplicationLocalState.  # noqa: E501
        :type deleted: bool
        """

        self._deleted = deleted

    @property
    def opted_in_at_round(self):
        """Gets the opted_in_at_round of this ApplicationLocalState.  # noqa: E501

        Round when the account opted into the application.  # noqa: E501

        :return: The opted_in_at_round of this ApplicationLocalState.  # noqa: E501
        :rtype: int
        """
        return self._opted_in_at_round

    @opted_in_at_round.setter
    def opted_in_at_round(self, opted_in_at_round):
        """Sets the opted_in_at_round of this ApplicationLocalState.

        Round when the account opted into the application.  # noqa: E501

        :param opted_in_at_round: The opted_in_at_round of this ApplicationLocalState.  # noqa: E501
        :type opted_in_at_round: int
        """

        self._opted_in_at_round = opted_in_at_round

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
        if not isinstance(other, ApplicationLocalState):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationLocalState):
            return True

        return self.dictify() != other.dictify()
