# coding: utf-8


import pprint


class GetSyncRoundResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"round": "int"}

    attribute_map = {"round": "round"}

    def __init__(self, *, round=None):  # noqa: E501
        """GetSyncRoundResponse - a model defined in OpenAPI"""  # noqa: E501

        self._round = None

        self.round = round

    @property
    def round(self):
        """Gets the round of this GetSyncRoundResponse.  # noqa: E501

        The minimum sync round for the ledger.  # noqa: E501

        :return: The round of this GetSyncRoundResponse.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this GetSyncRoundResponse.

        The minimum sync round for the ledger.  # noqa: E501

        :param round: The round of this GetSyncRoundResponse.  # noqa: E501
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
        if not isinstance(other, GetSyncRoundResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, GetSyncRoundResponse):
            return True

        return self.dictify() != other.dictify()
