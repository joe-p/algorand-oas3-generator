# coding: utf-8


import pprint


class ApplicationStateOperation(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "account": "str",
        "app_state_type": "str",
        "key": "str",
        "new_value": "AvmValue",
        "operation": "str",
    }

    attribute_map = {
        "account": "account",
        "app_state_type": "app-state-type",
        "key": "key",
        "new_value": "new-value",
        "operation": "operation",
    }

    def __init__(
        self,
        *,
        account=None,
        app_state_type=None,
        key=None,
        new_value=None,
        operation=None,
    ):  # noqa: E501
        """ApplicationStateOperation - a model defined in OpenAPI"""  # noqa: E501

        self._account = None
        self._app_state_type = None
        self._key = None
        self._new_value = None
        self._operation = None

        if account is not None:
            self.account = account
        self.app_state_type = app_state_type
        self.key = key
        if new_value is not None:
            self.new_value = new_value
        self.operation = operation

    @property
    def account(self):
        """Gets the account of this ApplicationStateOperation.  # noqa: E501

        For local state changes, the address of the account associated with the local state.  # noqa: E501

        :return: The account of this ApplicationStateOperation.  # noqa: E501
        :rtype: str
        """
        return self._account

    @account.setter
    def account(self, account):
        """Sets the account of this ApplicationStateOperation.

        For local state changes, the address of the account associated with the local state.  # noqa: E501

        :param account: The account of this ApplicationStateOperation.  # noqa: E501
        :type account: str
        """

        self._account = account

    @property
    def app_state_type(self):
        """Gets the app_state_type of this ApplicationStateOperation.  # noqa: E501

        Type of application state. Value `g` is **global state**, `l` is **local state**, `b` is **boxes**.  # noqa: E501

        :return: The app_state_type of this ApplicationStateOperation.  # noqa: E501
        :rtype: str
        """
        return self._app_state_type

    @app_state_type.setter
    def app_state_type(self, app_state_type):
        """Sets the app_state_type of this ApplicationStateOperation.

        Type of application state. Value `g` is **global state**, `l` is **local state**, `b` is **boxes**.  # noqa: E501

        :param app_state_type: The app_state_type of this ApplicationStateOperation.  # noqa: E501
        :type app_state_type: str
        """

        self._app_state_type = app_state_type

    @property
    def key(self):
        """Gets the key of this ApplicationStateOperation.  # noqa: E501

        The key (name) of the global/local/box state.  # noqa: E501

        :return: The key of this ApplicationStateOperation.  # noqa: E501
        :rtype: str
        """
        return self._key

    @key.setter
    def key(self, key):
        """Sets the key of this ApplicationStateOperation.

        The key (name) of the global/local/box state.  # noqa: E501

        :param key: The key of this ApplicationStateOperation.  # noqa: E501
        :type key: str
        """

        self._key = key

    @property
    def new_value(self):
        """Gets the new_value of this ApplicationStateOperation.  # noqa: E501

        Represents an AVM value.  # noqa: E501

        :return: The new_value of this ApplicationStateOperation.  # noqa: E501
        :rtype: AvmValue
        """
        return self._new_value

    @new_value.setter
    def new_value(self, new_value):
        """Sets the new_value of this ApplicationStateOperation.

        Represents an AVM value.  # noqa: E501

        :param new_value: The new_value of this ApplicationStateOperation.  # noqa: E501
        :type new_value: AvmValue
        """

        self._new_value = new_value

    @property
    def operation(self):
        """Gets the operation of this ApplicationStateOperation.  # noqa: E501

        Operation type. Value `w` is **write**, `d` is **delete**.  # noqa: E501

        :return: The operation of this ApplicationStateOperation.  # noqa: E501
        :rtype: str
        """
        return self._operation

    @operation.setter
    def operation(self, operation):
        """Sets the operation of this ApplicationStateOperation.

        Operation type. Value `w` is **write**, `d` is **delete**.  # noqa: E501

        :param operation: The operation of this ApplicationStateOperation.  # noqa: E501
        :type operation: str
        """

        self._operation = operation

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
        if not isinstance(other, ApplicationStateOperation):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationStateOperation):
            return True

        return self.dictify() != other.dictify()
