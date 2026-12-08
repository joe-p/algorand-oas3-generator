# coding: utf-8


import pprint


class AccountParticipation(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"vote_key": "str"}

    attribute_map = {"vote_key": "vote-key"}

    def __init__(self, *, vote_key=None):  # noqa: E501
        """AccountParticipation - a model defined in OpenAPI"""  # noqa: E501

        self._vote_key = None

        self.vote_key = vote_key

    @property
    def vote_key(self):
        """Gets the vote_key of this AccountParticipation.  # noqa: E501

        root participation public key  # noqa: E501

        :return: The vote_key of this AccountParticipation.  # noqa: E501
        :rtype: str
        """
        return self._vote_key

    @vote_key.setter
    def vote_key(self, vote_key):
        """Sets the vote_key of this AccountParticipation.

        root participation public key  # noqa: E501

        :param vote_key: The vote_key of this AccountParticipation.  # noqa: E501
        :type vote_key: str
        """

        self._vote_key = vote_key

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
        if not isinstance(other, AccountParticipation):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AccountParticipation):
            return True

        return self.dictify() != other.dictify()
