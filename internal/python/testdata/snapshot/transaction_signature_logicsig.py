# coding: utf-8


import pprint


class TransactionSignatureLogicsig(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "args": "list[str]",
        "logic": "str",
        "logic_multisig_signature": "TransactionSignatureMultisig",
        "multisig_signature": "TransactionSignatureMultisig",
        "pqsig": "TransactionSignaturePQsig",
        "signature": "str",
    }

    attribute_map = {
        "args": "args",
        "logic": "logic",
        "logic_multisig_signature": "logic-multisig-signature",
        "multisig_signature": "multisig-signature",
        "pqsig": "pqsig",
        "signature": "signature",
    }

    def __init__(
        self,
        *,
        args=None,
        logic=None,
        logic_multisig_signature=None,
        multisig_signature=None,
        pqsig=None,
        signature=None,
    ):  # noqa: E501
        """TransactionSignatureLogicsig - a model defined in OpenAPI"""  # noqa: E501

        self._args = None
        self._logic = None
        self._logic_multisig_signature = None
        self._multisig_signature = None
        self._pqsig = None
        self._signature = None

        if args is not None:
            self.args = args
        self.logic = logic
        if logic_multisig_signature is not None:
            self.logic_multisig_signature = logic_multisig_signature
        if multisig_signature is not None:
            self.multisig_signature = multisig_signature
        if pqsig is not None:
            self.pqsig = pqsig
        if signature is not None:
            self.signature = signature

    @property
    def args(self):
        """Gets the args of this TransactionSignatureLogicsig.  # noqa: E501

        \\[arg\\] Logic arguments, base64 encoded.  # noqa: E501

        :return: The args of this TransactionSignatureLogicsig.  # noqa: E501
        :rtype: list[str]
        """
        return self._args

    @args.setter
    def args(self, args):
        """Sets the args of this TransactionSignatureLogicsig.

        \\[arg\\] Logic arguments, base64 encoded.  # noqa: E501

        :param args: The args of this TransactionSignatureLogicsig.  # noqa: E501
        :type args: list[str]
        """

        self._args = args

    @property
    def logic(self):
        """Gets the logic of this TransactionSignatureLogicsig.  # noqa: E501

        \\[l\\] Program signed by a signature or multi signature, or hashed to be the address of ana ccount. Base64 encoded TEAL program.  # noqa: E501

        :return: The logic of this TransactionSignatureLogicsig.  # noqa: E501
        :rtype: str
        """
        return self._logic

    @logic.setter
    def logic(self, logic):
        """Sets the logic of this TransactionSignatureLogicsig.

        \\[l\\] Program signed by a signature or multi signature, or hashed to be the address of ana ccount. Base64 encoded TEAL program.  # noqa: E501

        :param logic: The logic of this TransactionSignatureLogicsig.  # noqa: E501
        :type logic: str
        """

        self._logic = logic

    @property
    def logic_multisig_signature(self):
        """Gets the logic_multisig_signature of this TransactionSignatureLogicsig.  # noqa: E501

        structure holding multiple subsignatures.  Definition: crypto/multisig.go : MultisigSig  # noqa: E501

        :return: The logic_multisig_signature of this TransactionSignatureLogicsig.  # noqa: E501
        :rtype: TransactionSignatureMultisig
        """
        return self._logic_multisig_signature

    @logic_multisig_signature.setter
    def logic_multisig_signature(self, logic_multisig_signature):
        """Sets the logic_multisig_signature of this TransactionSignatureLogicsig.

        structure holding multiple subsignatures.  Definition: crypto/multisig.go : MultisigSig  # noqa: E501

        :param logic_multisig_signature: The logic_multisig_signature of this TransactionSignatureLogicsig.  # noqa: E501
        :type logic_multisig_signature: TransactionSignatureMultisig
        """

        self._logic_multisig_signature = logic_multisig_signature

    @property
    def multisig_signature(self):
        """Gets the multisig_signature of this TransactionSignatureLogicsig.  # noqa: E501

        structure holding multiple subsignatures.  Definition: crypto/multisig.go : MultisigSig  # noqa: E501

        :return: The multisig_signature of this TransactionSignatureLogicsig.  # noqa: E501
        :rtype: TransactionSignatureMultisig
        """
        return self._multisig_signature

    @multisig_signature.setter
    def multisig_signature(self, multisig_signature):
        """Sets the multisig_signature of this TransactionSignatureLogicsig.

        structure holding multiple subsignatures.  Definition: crypto/multisig.go : MultisigSig  # noqa: E501

        :param multisig_signature: The multisig_signature of this TransactionSignatureLogicsig.  # noqa: E501
        :type multisig_signature: TransactionSignatureMultisig
        """

        self._multisig_signature = multisig_signature

    @property
    def pqsig(self):
        """Gets the pqsig of this TransactionSignatureLogicsig.  # noqa: E501

        structure holding a post-quantum signature.  Definition: data/transactions/pqsig.go : PQSig  # noqa: E501

        :return: The pqsig of this TransactionSignatureLogicsig.  # noqa: E501
        :rtype: TransactionSignaturePQsig
        """
        return self._pqsig

    @pqsig.setter
    def pqsig(self, pqsig):
        """Sets the pqsig of this TransactionSignatureLogicsig.

        structure holding a post-quantum signature.  Definition: data/transactions/pqsig.go : PQSig  # noqa: E501

        :param pqsig: The pqsig of this TransactionSignatureLogicsig.  # noqa: E501
        :type pqsig: TransactionSignaturePQsig
        """

        self._pqsig = pqsig

    @property
    def signature(self):
        """Gets the signature of this TransactionSignatureLogicsig.  # noqa: E501

        \\[sig\\] ed25519 signature.  # noqa: E501

        :return: The signature of this TransactionSignatureLogicsig.  # noqa: E501
        :rtype: str
        """
        return self._signature

    @signature.setter
    def signature(self, signature):
        """Sets the signature of this TransactionSignatureLogicsig.

        \\[sig\\] ed25519 signature.  # noqa: E501

        :param signature: The signature of this TransactionSignatureLogicsig.  # noqa: E501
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
        if not isinstance(other, TransactionSignatureLogicsig):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionSignatureLogicsig):
            return True

        return self.dictify() != other.dictify()
