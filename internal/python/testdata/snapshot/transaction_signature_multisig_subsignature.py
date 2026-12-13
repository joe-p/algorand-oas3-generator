# coding: utf-8


import pprint


class TransactionSignatureMultisigSubsignature(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"public_key": "str", "signature": "str"}

    attribute_map = {"public_key": "public-key", "signature": "signature"}

    def __init__(self, *, public_key=None, signature=None):  # noqa: E501
        """TransactionSignatureMultisigSubsignature - a model defined in OpenAPI"""  # noqa: E501

        self._public_key = None
        self._signature = None

        if public_key is not None:
            self.public_key = public_key
        if signature is not None:
            self.signature = signature

    @property
    def public_key(self):
        """Gets the public_key of this TransactionSignatureMultisigSubsignature.  # noqa: E501

        \\[pk\\]  # noqa: E501

        :return: The public_key of this TransactionSignatureMultisigSubsignature.  # noqa: E501
        :rtype: str
        """
        return self._public_key

    @public_key.setter
    def public_key(self, public_key):
        """Sets the public_key of this TransactionSignatureMultisigSubsignature.

        \\[pk\\]  # noqa: E501

        :param public_key: The public_key of this TransactionSignatureMultisigSubsignature.  # noqa: E501
        :type public_key: str
        """

        self._public_key = public_key

    @property
    def signature(self):
        """Gets the signature of this TransactionSignatureMultisigSubsignature.  # noqa: E501

        \\[s\\]  # noqa: E501

        :return: The signature of this TransactionSignatureMultisigSubsignature.  # noqa: E501
        :rtype: str
        """
        return self._signature

    @signature.setter
    def signature(self, signature):
        """Sets the signature of this TransactionSignatureMultisigSubsignature.

        \\[s\\]  # noqa: E501

        :param signature: The signature of this TransactionSignatureMultisigSubsignature.  # noqa: E501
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
        if not isinstance(other, TransactionSignatureMultisigSubsignature):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionSignatureMultisigSubsignature):
            return True

        return self.dictify() != other.dictify()
