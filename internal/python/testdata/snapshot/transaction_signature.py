# coding: utf-8


import pprint


class TransactionSignature(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "logicsig": "TransactionSignatureLogicsig",
        "multisig": "TransactionSignatureMultisig",
        "pqsig": "TransactionSignaturePQsig",
        "sig": "str",
    }

    attribute_map = {
        "logicsig": "logicsig",
        "multisig": "multisig",
        "pqsig": "pqsig",
        "sig": "sig",
    }

    def __init__(
        self, *, logicsig=None, multisig=None, pqsig=None, sig=None
    ):  # noqa: E501
        """TransactionSignature - a model defined in OpenAPI"""  # noqa: E501

        self._logicsig = None
        self._multisig = None
        self._pqsig = None
        self._sig = None

        if logicsig is not None:
            self.logicsig = logicsig
        if multisig is not None:
            self.multisig = multisig
        if pqsig is not None:
            self.pqsig = pqsig
        if sig is not None:
            self.sig = sig

    @property
    def logicsig(self):
        """Gets the logicsig of this TransactionSignature.  # noqa: E501

        \\[lsig\\] Programatic transaction signature.  Definition: data/transactions/logicsig.go  # noqa: E501

        :return: The logicsig of this TransactionSignature.  # noqa: E501
        :rtype: TransactionSignatureLogicsig
        """
        return self._logicsig

    @logicsig.setter
    def logicsig(self, logicsig):
        """Sets the logicsig of this TransactionSignature.

        \\[lsig\\] Programatic transaction signature.  Definition: data/transactions/logicsig.go  # noqa: E501

        :param logicsig: The logicsig of this TransactionSignature.  # noqa: E501
        :type logicsig: TransactionSignatureLogicsig
        """

        self._logicsig = logicsig

    @property
    def multisig(self):
        """Gets the multisig of this TransactionSignature.  # noqa: E501

        structure holding multiple subsignatures.  Definition: crypto/multisig.go : MultisigSig  # noqa: E501

        :return: The multisig of this TransactionSignature.  # noqa: E501
        :rtype: TransactionSignatureMultisig
        """
        return self._multisig

    @multisig.setter
    def multisig(self, multisig):
        """Sets the multisig of this TransactionSignature.

        structure holding multiple subsignatures.  Definition: crypto/multisig.go : MultisigSig  # noqa: E501

        :param multisig: The multisig of this TransactionSignature.  # noqa: E501
        :type multisig: TransactionSignatureMultisig
        """

        self._multisig = multisig

    @property
    def pqsig(self):
        """Gets the pqsig of this TransactionSignature.  # noqa: E501

        structure holding a post-quantum signature.  Definition: data/transactions/pqsig.go : PQSig  # noqa: E501

        :return: The pqsig of this TransactionSignature.  # noqa: E501
        :rtype: TransactionSignaturePQsig
        """
        return self._pqsig

    @pqsig.setter
    def pqsig(self, pqsig):
        """Sets the pqsig of this TransactionSignature.

        structure holding a post-quantum signature.  Definition: data/transactions/pqsig.go : PQSig  # noqa: E501

        :param pqsig: The pqsig of this TransactionSignature.  # noqa: E501
        :type pqsig: TransactionSignaturePQsig
        """

        self._pqsig = pqsig

    @property
    def sig(self):
        """Gets the sig of this TransactionSignature.  # noqa: E501

        \\[sig\\] Standard ed25519 signature.  # noqa: E501

        :return: The sig of this TransactionSignature.  # noqa: E501
        :rtype: str
        """
        return self._sig

    @sig.setter
    def sig(self, sig):
        """Sets the sig of this TransactionSignature.

        \\[sig\\] Standard ed25519 signature.  # noqa: E501

        :param sig: The sig of this TransactionSignature.  # noqa: E501
        :type sig: str
        """

        self._sig = sig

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
        if not isinstance(other, TransactionSignature):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionSignature):
            return True

        return self.dictify() != other.dictify()
