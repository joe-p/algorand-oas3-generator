# coding: utf-8


import pprint


class StateProofVerifier(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"commitment": "str", "key_lifetime": "int"}

    attribute_map = {
        "commitment": "commitment",
        "key_lifetime": "key-lifetime",
    }

    def __init__(self, *, commitment=None, key_lifetime=None):  # noqa: E501
        """StateProofVerifier - a model defined in OpenAPI"""  # noqa: E501

        self._commitment = None
        self._key_lifetime = None

        if commitment is not None:
            self.commitment = commitment
        if key_lifetime is not None:
            self.key_lifetime = key_lifetime

    @property
    def commitment(self):
        """Gets the commitment of this StateProofVerifier.  # noqa: E501

        \\[cmt\\] Represents the root of the vector commitment tree.  # noqa: E501

        :return: The commitment of this StateProofVerifier.  # noqa: E501
        :rtype: str
        """
        return self._commitment

    @commitment.setter
    def commitment(self, commitment):
        """Sets the commitment of this StateProofVerifier.

        \\[cmt\\] Represents the root of the vector commitment tree.  # noqa: E501

        :param commitment: The commitment of this StateProofVerifier.  # noqa: E501
        :type commitment: str
        """

        self._commitment = commitment

    @property
    def key_lifetime(self):
        """Gets the key_lifetime of this StateProofVerifier.  # noqa: E501

        \\[lf\\] Key lifetime.  # noqa: E501

        :return: The key_lifetime of this StateProofVerifier.  # noqa: E501
        :rtype: int
        """
        return self._key_lifetime

    @key_lifetime.setter
    def key_lifetime(self, key_lifetime):
        """Sets the key_lifetime of this StateProofVerifier.

        \\[lf\\] Key lifetime.  # noqa: E501

        :param key_lifetime: The key_lifetime of this StateProofVerifier.  # noqa: E501
        :type key_lifetime: int
        """

        self._key_lifetime = key_lifetime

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
        if not isinstance(other, StateProofVerifier):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofVerifier):
            return True

        return self.dictify() != other.dictify()
