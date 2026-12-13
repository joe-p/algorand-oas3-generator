# coding: utf-8


import pprint


class TransactionSignaturePQsig(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "public_key": "str",
        "salt": "int",
        "scheme": "str",
        "signature": "str",
    }

    attribute_map = {
        "public_key": "public-key",
        "salt": "salt",
        "scheme": "scheme",
        "signature": "signature",
    }

    def __init__(
        self, *, public_key=None, salt=None, scheme=None, signature=None
    ):  # noqa: E501
        """TransactionSignaturePQsig - a model defined in OpenAPI"""  # noqa: E501

        self._public_key = None
        self._salt = None
        self._scheme = None
        self._signature = None

        self.public_key = public_key
        if salt is not None:
            self.salt = salt
        self.scheme = scheme
        self.signature = signature

    @property
    def public_key(self):
        """Gets the public_key of this TransactionSignaturePQsig.  # noqa: E501

        \\[pk\\]  # noqa: E501

        :return: The public_key of this TransactionSignaturePQsig.  # noqa: E501
        :rtype: str
        """
        return self._public_key

    @public_key.setter
    def public_key(self, public_key):
        """Sets the public_key of this TransactionSignaturePQsig.

        \\[pk\\]  # noqa: E501

        :param public_key: The public_key of this TransactionSignaturePQsig.  # noqa: E501
        :type public_key: str
        """

        self._public_key = public_key

    @property
    def salt(self):
        """Gets the salt of this TransactionSignaturePQsig.  # noqa: E501

        \\[slt\\] a single byte, added to ensure the hashed address is not an Ed25519 curve point  # noqa: E501

        :return: The salt of this TransactionSignaturePQsig.  # noqa: E501
        :rtype: int
        """
        return self._salt

    @salt.setter
    def salt(self, salt):
        """Sets the salt of this TransactionSignaturePQsig.

        \\[slt\\] a single byte, added to ensure the hashed address is not an Ed25519 curve point  # noqa: E501

        :param salt: The salt of this TransactionSignaturePQsig.  # noqa: E501
        :type salt: int
        """

        self._salt = salt

    @property
    def scheme(self):
        """Gets the scheme of this TransactionSignaturePQsig.  # noqa: E501

        \\[sch\\] identifies the internal signature scheme.  # noqa: E501

        :return: The scheme of this TransactionSignaturePQsig.  # noqa: E501
        :rtype: str
        """
        return self._scheme

    @scheme.setter
    def scheme(self, scheme):
        """Sets the scheme of this TransactionSignaturePQsig.

        \\[sch\\] identifies the internal signature scheme.  # noqa: E501

        :param scheme: The scheme of this TransactionSignaturePQsig.  # noqa: E501
        :type scheme: str
        """

        self._scheme = scheme

    @property
    def signature(self):
        """Gets the signature of this TransactionSignaturePQsig.  # noqa: E501

        \\[sig\\]  # noqa: E501

        :return: The signature of this TransactionSignaturePQsig.  # noqa: E501
        :rtype: str
        """
        return self._signature

    @signature.setter
    def signature(self, signature):
        """Sets the signature of this TransactionSignaturePQsig.

        \\[sig\\]  # noqa: E501

        :param signature: The signature of this TransactionSignaturePQsig.  # noqa: E501
        :type signature: str
        """

        self._signature = signature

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
        if not isinstance(other, TransactionSignaturePQsig):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionSignaturePQsig):
            return True

        return self.dictify() != other.dictify()
