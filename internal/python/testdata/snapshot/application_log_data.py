# coding: utf-8


import pprint


class ApplicationLogData(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"logs": "list[str]", "txid": "str"}

    attribute_map = {"logs": "logs", "txid": "txid"}

    def __init__(self, *, logs=None, txid=None):  # noqa: E501
        """ApplicationLogData - a model defined in OpenAPI"""  # noqa: E501

        self._logs = None
        self._txid = None

        self.logs = logs
        self.txid = txid

    @property
    def logs(self):
        """Gets the logs of this ApplicationLogData.  # noqa: E501

        Logs for the application being executed by the transaction.  # noqa: E501

        :return: The logs of this ApplicationLogData.  # noqa: E501
        :rtype: list[str]
        """
        return self._logs

    @logs.setter
    def logs(self, logs):
        """Sets the logs of this ApplicationLogData.

        Logs for the application being executed by the transaction.  # noqa: E501

        :param logs: The logs of this ApplicationLogData.  # noqa: E501
        :type logs: list[str]
        """

        self._logs = logs

    @property
    def txid(self):
        """Gets the txid of this ApplicationLogData.  # noqa: E501

        Transaction ID  # noqa: E501

        :return: The txid of this ApplicationLogData.  # noqa: E501
        :rtype: str
        """
        return self._txid

    @txid.setter
    def txid(self, txid):
        """Sets the txid of this ApplicationLogData.

        Transaction ID  # noqa: E501

        :param txid: The txid of this ApplicationLogData.  # noqa: E501
        :type txid: str
        """

        self._txid = txid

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
        if not isinstance(other, ApplicationLogData):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationLogData):
            return True

        return self.dictify() != other.dictify()
