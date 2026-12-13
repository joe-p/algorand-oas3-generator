# coding: utf-8


import pprint


class TransactionSignatureMultisig(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "subsignature": "list[TransactionSignatureMultisigSubsignature]",
        "threshold": "int",
        "version": "int",
    }

    attribute_map = {
        "subsignature": "subsignature",
        "threshold": "threshold",
        "version": "version",
    }

    def __init__(
        self, *, subsignature=None, threshold=None, version=None
    ):  # noqa: E501
        """TransactionSignatureMultisig - a model defined in OpenAPI"""  # noqa: E501

        self._subsignature = None
        self._threshold = None
        self._version = None

        if subsignature is not None:
            self.subsignature = subsignature
        if threshold is not None:
            self.threshold = threshold
        if version is not None:
            self.version = version

    @property
    def subsignature(self):
        """Gets the subsignature of this TransactionSignatureMultisig.  # noqa: E501

        \\[subsig\\] holds pairs of public key and signatures.  # noqa: E501

        :return: The subsignature of this TransactionSignatureMultisig.  # noqa: E501
        :rtype: list[TransactionSignatureMultisigSubsignature]
        """
        return self._subsignature

    @subsignature.setter
    def subsignature(self, subsignature):
        """Sets the subsignature of this TransactionSignatureMultisig.

        \\[subsig\\] holds pairs of public key and signatures.  # noqa: E501

        :param subsignature: The subsignature of this TransactionSignatureMultisig.  # noqa: E501
        :type subsignature: list[TransactionSignatureMultisigSubsignature]
        """

        self._subsignature = subsignature

    @property
    def threshold(self):
        """Gets the threshold of this TransactionSignatureMultisig.  # noqa: E501

        \\[thr\\]  # noqa: E501

        :return: The threshold of this TransactionSignatureMultisig.  # noqa: E501
        :rtype: int
        """
        return self._threshold

    @threshold.setter
    def threshold(self, threshold):
        """Sets the threshold of this TransactionSignatureMultisig.

        \\[thr\\]  # noqa: E501

        :param threshold: The threshold of this TransactionSignatureMultisig.  # noqa: E501
        :type threshold: int
        """

        self._threshold = threshold

    @property
    def version(self):
        """Gets the version of this TransactionSignatureMultisig.  # noqa: E501

        \\[v\\]  # noqa: E501

        :return: The version of this TransactionSignatureMultisig.  # noqa: E501
        :rtype: int
        """
        return self._version

    @version.setter
    def version(self, version):
        """Sets the version of this TransactionSignatureMultisig.

        \\[v\\]  # noqa: E501

        :param version: The version of this TransactionSignatureMultisig.  # noqa: E501
        :type version: int
        """

        self._version = version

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
        if not isinstance(other, TransactionSignatureMultisig):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionSignatureMultisig):
            return True

        return self.dictify() != other.dictify()
