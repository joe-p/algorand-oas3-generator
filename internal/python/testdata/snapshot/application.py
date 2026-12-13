# coding: utf-8


import pprint


class Application(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "id": "int",
        "params": "ApplicationParams",
        "created_at_round": "int",
        "deleted": "bool",
        "deleted_at_round": "int",
    }

    attribute_map = {
        "id": "id",
        "params": "params",
        "created_at_round": "created-at-round",
        "deleted": "deleted",
        "deleted_at_round": "deleted-at-round",
    }

    def __init__(
        self,
        id=None,
        params=None,
        *,
        created_at_round=None,
        deleted=None,
        deleted_at_round=None,
    ):  # noqa: E501
        """Application - a model defined in OpenAPI"""  # noqa: E501

        self._id = None
        self._params = None
        self._created_at_round = None
        self._deleted = None
        self._deleted_at_round = None

        self.id = id
        if params is not None:
            self.params = params
        if created_at_round is not None:
            self.created_at_round = created_at_round
        if deleted is not None:
            self.deleted = deleted
        if deleted_at_round is not None:
            self.deleted_at_round = deleted_at_round

    @property
    def id(self):
        """Gets the id of this Application.  # noqa: E501

        \\[appidx\\] application index.  # noqa: E501

        :return: The id of this Application.  # noqa: E501
        :rtype: int
        """
        return self._id

    @id.setter
    def id(self, id):
        """Sets the id of this Application.

        \\[appidx\\] application index.  # noqa: E501

        :param id: The id of this Application.  # noqa: E501
        :type id: int
        """

        self._id = id

    @property
    def params(self):
        """Gets the params of this Application.  # noqa: E501

        \\[appparams\\] application parameters.  # noqa: E501

        :return: The params of this Application.  # noqa: E501
        :rtype: ApplicationParams
        """
        return self._params

    @params.setter
    def params(self, params):
        """Sets the params of this Application.

        \\[appparams\\] application parameters.  # noqa: E501

        :param params: The params of this Application.  # noqa: E501
        :type params: ApplicationParams
        """

        self._params = params

    @property
    def created_at_round(self):
        """Gets the created_at_round of this Application.  # noqa: E501

        Round when this application was created.  # noqa: E501

        :return: The created_at_round of this Application.  # noqa: E501
        :rtype: int
        """
        return self._created_at_round

    @created_at_round.setter
    def created_at_round(self, created_at_round):
        """Sets the created_at_round of this Application.

        Round when this application was created.  # noqa: E501

        :param created_at_round: The created_at_round of this Application.  # noqa: E501
        :type created_at_round: int
        """

        self._created_at_round = created_at_round

    @property
    def deleted(self):
        """Gets the deleted of this Application.  # noqa: E501

        Whether or not this application is currently deleted.  # noqa: E501

        :return: The deleted of this Application.  # noqa: E501
        :rtype: bool
        """
        return self._deleted

    @deleted.setter
    def deleted(self, deleted):
        """Sets the deleted of this Application.

        Whether or not this application is currently deleted.  # noqa: E501

        :param deleted: The deleted of this Application.  # noqa: E501
        :type deleted: bool
        """

        self._deleted = deleted

    @property
    def deleted_at_round(self):
        """Gets the deleted_at_round of this Application.  # noqa: E501

        Round when this application was deleted.  # noqa: E501

        :return: The deleted_at_round of this Application.  # noqa: E501
        :rtype: int
        """
        return self._deleted_at_round

    @deleted_at_round.setter
    def deleted_at_round(self, deleted_at_round):
        """Sets the deleted_at_round of this Application.

        Round when this application was deleted.  # noqa: E501

        :param deleted_at_round: The deleted_at_round of this Application.  # noqa: E501
        :type deleted_at_round: int
        """

        self._deleted_at_round = deleted_at_round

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
        if not isinstance(other, Application):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Application):
            return True

        return self.dictify() != other.dictify()
