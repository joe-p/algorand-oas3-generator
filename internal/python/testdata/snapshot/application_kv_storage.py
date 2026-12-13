# coding: utf-8


import pprint


class ApplicationKVStorage(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"account": "str", "kvs": "list[AvmKeyValue]"}

    attribute_map = {"account": "account", "kvs": "kvs"}

    def __init__(self, *, account=None, kvs=None):  # noqa: E501
        """ApplicationKVStorage - a model defined in OpenAPI"""  # noqa: E501

        self._account = None
        self._kvs = None

        if account is not None:
            self.account = account
        self.kvs = kvs

    @property
    def account(self):
        """Gets the account of this ApplicationKVStorage.  # noqa: E501

        The address of the account associated with the local state.  # noqa: E501

        :return: The account of this ApplicationKVStorage.  # noqa: E501
        :rtype: str
        """
        return self._account

    @account.setter
    def account(self, account):
        """Sets the account of this ApplicationKVStorage.

        The address of the account associated with the local state.  # noqa: E501

        :param account: The account of this ApplicationKVStorage.  # noqa: E501
        :type account: str
        """

        self._account = account

    @property
    def kvs(self):
        """Gets the kvs of this ApplicationKVStorage.  # noqa: E501

        Key-Value pairs representing application states.  # noqa: E501

        :return: The kvs of this ApplicationKVStorage.  # noqa: E501
        :rtype: list[AvmKeyValue]
        """
        return self._kvs

    @kvs.setter
    def kvs(self, kvs):
        """Sets the kvs of this ApplicationKVStorage.

        Key-Value pairs representing application states.  # noqa: E501

        :param kvs: The kvs of this ApplicationKVStorage.  # noqa: E501
        :type kvs: list[AvmKeyValue]
        """

        self._kvs = kvs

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
        if not isinstance(other, ApplicationKVStorage):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationKVStorage):
            return True

        return self.dictify() != other.dictify()
