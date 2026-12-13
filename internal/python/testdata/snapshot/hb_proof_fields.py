# coding: utf-8


import pprint


class HbProofFields(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "hb_pk": "str",
        "hb_pk1sig": "str",
        "hb_pk2": "str",
        "hb_pk2sig": "str",
        "hb_sig": "str",
    }

    attribute_map = {
        "hb_pk": "hb-pk",
        "hb_pk1sig": "hb-pk1sig",
        "hb_pk2": "hb-pk2",
        "hb_pk2sig": "hb-pk2sig",
        "hb_sig": "hb-sig",
    }

    def __init__(
        self,
        *,
        hb_pk=None,
        hb_pk1sig=None,
        hb_pk2=None,
        hb_pk2sig=None,
        hb_sig=None,
    ):  # noqa: E501
        """HbProofFields - a model defined in OpenAPI"""  # noqa: E501

        self._hb_pk = None
        self._hb_pk1sig = None
        self._hb_pk2 = None
        self._hb_pk2sig = None
        self._hb_sig = None

        if hb_pk is not None:
            self.hb_pk = hb_pk
        if hb_pk1sig is not None:
            self.hb_pk1sig = hb_pk1sig
        if hb_pk2 is not None:
            self.hb_pk2 = hb_pk2
        if hb_pk2sig is not None:
            self.hb_pk2sig = hb_pk2sig
        if hb_sig is not None:
            self.hb_sig = hb_sig

    @property
    def hb_pk(self):
        """Gets the hb_pk of this HbProofFields.  # noqa: E501

        \\[p\\] Public key of the heartbeat message.  # noqa: E501

        :return: The hb_pk of this HbProofFields.  # noqa: E501
        :rtype: str
        """
        return self._hb_pk

    @hb_pk.setter
    def hb_pk(self, hb_pk):
        """Sets the hb_pk of this HbProofFields.

        \\[p\\] Public key of the heartbeat message.  # noqa: E501

        :param hb_pk: The hb_pk of this HbProofFields.  # noqa: E501
        :type hb_pk: str
        """

        self._hb_pk = hb_pk

    @property
    def hb_pk1sig(self):
        """Gets the hb_pk1sig of this HbProofFields.  # noqa: E501

        \\[p1s\\] Signature of OneTimeSignatureSubkeyOffsetID(PK, Batch, Offset) under the key PK2.  # noqa: E501

        :return: The hb_pk1sig of this HbProofFields.  # noqa: E501
        :rtype: str
        """
        return self._hb_pk1sig

    @hb_pk1sig.setter
    def hb_pk1sig(self, hb_pk1sig):
        """Sets the hb_pk1sig of this HbProofFields.

        \\[p1s\\] Signature of OneTimeSignatureSubkeyOffsetID(PK, Batch, Offset) under the key PK2.  # noqa: E501

        :param hb_pk1sig: The hb_pk1sig of this HbProofFields.  # noqa: E501
        :type hb_pk1sig: str
        """

        self._hb_pk1sig = hb_pk1sig

    @property
    def hb_pk2(self):
        """Gets the hb_pk2 of this HbProofFields.  # noqa: E501

        \\[p2\\] Key for new-style two-level ephemeral signature.  # noqa: E501

        :return: The hb_pk2 of this HbProofFields.  # noqa: E501
        :rtype: str
        """
        return self._hb_pk2

    @hb_pk2.setter
    def hb_pk2(self, hb_pk2):
        """Sets the hb_pk2 of this HbProofFields.

        \\[p2\\] Key for new-style two-level ephemeral signature.  # noqa: E501

        :param hb_pk2: The hb_pk2 of this HbProofFields.  # noqa: E501
        :type hb_pk2: str
        """

        self._hb_pk2 = hb_pk2

    @property
    def hb_pk2sig(self):
        """Gets the hb_pk2sig of this HbProofFields.  # noqa: E501

        \\[p2s\\] Signature of OneTimeSignatureSubkeyBatchID(PK2, Batch) under the master key (OneTimeSignatureVerifier).  # noqa: E501

        :return: The hb_pk2sig of this HbProofFields.  # noqa: E501
        :rtype: str
        """
        return self._hb_pk2sig

    @hb_pk2sig.setter
    def hb_pk2sig(self, hb_pk2sig):
        """Sets the hb_pk2sig of this HbProofFields.

        \\[p2s\\] Signature of OneTimeSignatureSubkeyBatchID(PK2, Batch) under the master key (OneTimeSignatureVerifier).  # noqa: E501

        :param hb_pk2sig: The hb_pk2sig of this HbProofFields.  # noqa: E501
        :type hb_pk2sig: str
        """

        self._hb_pk2sig = hb_pk2sig

    @property
    def hb_sig(self):
        """Gets the hb_sig of this HbProofFields.  # noqa: E501

        \\[s\\] Signature of the heartbeat message.  # noqa: E501

        :return: The hb_sig of this HbProofFields.  # noqa: E501
        :rtype: str
        """
        return self._hb_sig

    @hb_sig.setter
    def hb_sig(self, hb_sig):
        """Sets the hb_sig of this HbProofFields.

        \\[s\\] Signature of the heartbeat message.  # noqa: E501

        :param hb_sig: The hb_sig of this HbProofFields.  # noqa: E501
        :type hb_sig: str
        """

        self._hb_sig = hb_sig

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
        if not isinstance(other, HbProofFields):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, HbProofFields):
            return True

        return self.dictify() != other.dictify()
