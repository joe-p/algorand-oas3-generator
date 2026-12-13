# coding: utf-8


import pprint


class HashFactory(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"hash_type": "int"}

    attribute_map = {"hash_type": "hash-type"}

    def __init__(self, *, hash_type=None):  # noqa: E501
        """HashFactory - a model defined in OpenAPI"""  # noqa: E501

        self._hash_type = None

        if hash_type is not None:
            self.hash_type = hash_type

    @property
    def hash_type(self):
        """Gets the hash_type of this HashFactory.  # noqa: E501

        \\[t\\]  # noqa: E501

        :return: The hash_type of this HashFactory.  # noqa: E501
        :rtype: int
        """
        return self._hash_type

    @hash_type.setter
    def hash_type(self, hash_type):
        """Sets the hash_type of this HashFactory.

        \\[t\\]  # noqa: E501

        :param hash_type: The hash_type of this HashFactory.  # noqa: E501
        :type hash_type: int
        """

        self._hash_type = hash_type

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
        if not isinstance(other, HashFactory):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, HashFactory):
            return True

        return self.dictify() != other.dictify()
