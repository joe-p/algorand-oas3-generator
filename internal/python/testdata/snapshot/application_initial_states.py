# coding: utf-8


import pprint


class ApplicationInitialStates(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "app_boxes": "ApplicationKVStorage",
        "app_globals": "ApplicationKVStorage",
        "app_locals": "list[ApplicationKVStorage]",
        "id": "int",
    }

    attribute_map = {
        "app_boxes": "app-boxes",
        "app_globals": "app-globals",
        "app_locals": "app-locals",
        "id": "id",
    }

    def __init__(
        self, *, app_boxes=None, app_globals=None, app_locals=None, id=None
    ):  # noqa: E501
        """ApplicationInitialStates - a model defined in OpenAPI"""  # noqa: E501

        self._app_boxes = None
        self._app_globals = None
        self._app_locals = None
        self._id = None

        if app_boxes is not None:
            self.app_boxes = app_boxes
        if app_globals is not None:
            self.app_globals = app_globals
        if app_locals is not None:
            self.app_locals = app_locals
        self.id = id

    @property
    def app_boxes(self):
        """Gets the app_boxes of this ApplicationInitialStates.  # noqa: E501

        An application's global/local/box state.  # noqa: E501

        :return: The app_boxes of this ApplicationInitialStates.  # noqa: E501
        :rtype: ApplicationKVStorage
        """
        return self._app_boxes

    @app_boxes.setter
    def app_boxes(self, app_boxes):
        """Sets the app_boxes of this ApplicationInitialStates.

        An application's global/local/box state.  # noqa: E501

        :param app_boxes: The app_boxes of this ApplicationInitialStates.  # noqa: E501
        :type app_boxes: ApplicationKVStorage
        """

        self._app_boxes = app_boxes

    @property
    def app_globals(self):
        """Gets the app_globals of this ApplicationInitialStates.  # noqa: E501

        An application's global/local/box state.  # noqa: E501

        :return: The app_globals of this ApplicationInitialStates.  # noqa: E501
        :rtype: ApplicationKVStorage
        """
        return self._app_globals

    @app_globals.setter
    def app_globals(self, app_globals):
        """Sets the app_globals of this ApplicationInitialStates.

        An application's global/local/box state.  # noqa: E501

        :param app_globals: The app_globals of this ApplicationInitialStates.  # noqa: E501
        :type app_globals: ApplicationKVStorage
        """

        self._app_globals = app_globals

    @property
    def app_locals(self):
        """Gets the app_locals of this ApplicationInitialStates.  # noqa: E501

        An application's initial local states tied to different accounts.  # noqa: E501

        :return: The app_locals of this ApplicationInitialStates.  # noqa: E501
        :rtype: list[ApplicationKVStorage]
        """
        return self._app_locals

    @app_locals.setter
    def app_locals(self, app_locals):
        """Sets the app_locals of this ApplicationInitialStates.

        An application's initial local states tied to different accounts.  # noqa: E501

        :param app_locals: The app_locals of this ApplicationInitialStates.  # noqa: E501
        :type app_locals: list[ApplicationKVStorage]
        """

        self._app_locals = app_locals

    @property
    def id(self):
        """Gets the id of this ApplicationInitialStates.  # noqa: E501

        Application index.  # noqa: E501

        :return: The id of this ApplicationInitialStates.  # noqa: E501
        :rtype: int
        """
        return self._id

    @id.setter
    def id(self, id):
        """Sets the id of this ApplicationInitialStates.

        Application index.  # noqa: E501

        :param id: The id of this ApplicationInitialStates.  # noqa: E501
        :type id: int
        """

        self._id = id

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
        if not isinstance(other, ApplicationInitialStates):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationInitialStates):
            return True

        return self.dictify() != other.dictify()
