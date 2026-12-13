# coding: utf-8


import pprint


class PostTransactionsResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"tx_id": "str"}

    attribute_map = {"tx_id": "txId"}

    def __init__(self, *, tx_id=None):  # noqa: E501
        """PostTransactionsResponse - a model defined in OpenAPI"""  # noqa: E501

        self._tx_id = None

        self.tx_id = tx_id

    @property
    def tx_id(self):
        """Gets the tx_id of this PostTransactionsResponse.  # noqa: E501

        encoding of the transaction hash.  # noqa: E501

        :return: The tx_id of this PostTransactionsResponse.  # noqa: E501
        :rtype: str
        """
        return self._tx_id

    @tx_id.setter
    def tx_id(self, tx_id):
        """Sets the tx_id of this PostTransactionsResponse.

        encoding of the transaction hash.  # noqa: E501

        :param tx_id: The tx_id of this PostTransactionsResponse.  # noqa: E501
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
        if not isinstance(other, PostTransactionsResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, PostTransactionsResponse):
            return True

        return self.dictify() != other.dictify()
