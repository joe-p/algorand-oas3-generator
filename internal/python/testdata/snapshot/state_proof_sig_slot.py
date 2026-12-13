# coding: utf-8


import pprint


class StateProofSigSlot(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "lower_sig_weight": "int",
        "signature": "StateProofSignature",
    }

    attribute_map = {
        "lower_sig_weight": "lower-sig-weight",
        "signature": "signature",
    }

    def __init__(self, *, lower_sig_weight=None, signature=None):  # noqa: E501
        """StateProofSigSlot - a model defined in OpenAPI"""  # noqa: E501

        self._lower_sig_weight = None
        self._signature = None

        if lower_sig_weight is not None:
            self.lower_sig_weight = lower_sig_weight
        if signature is not None:
            self.signature = signature

    @property
    def lower_sig_weight(self):
        """Gets the lower_sig_weight of this StateProofSigSlot.  # noqa: E501

        \\[l\\] The total weight of signatures in the lower-numbered slots.  # noqa: E501

        :return: The lower_sig_weight of this StateProofSigSlot.  # noqa: E501
        :rtype: int
        """
        return self._lower_sig_weight

    @lower_sig_weight.setter
    def lower_sig_weight(self, lower_sig_weight):
        """Sets the lower_sig_weight of this StateProofSigSlot.

        \\[l\\] The total weight of signatures in the lower-numbered slots.  # noqa: E501

        :param lower_sig_weight: The lower_sig_weight of this StateProofSigSlot.  # noqa: E501
        :type lower_sig_weight: int
        """

        self._lower_sig_weight = lower_sig_weight

    @property
    def signature(self):
        """Gets the signature of this StateProofSigSlot.  # noqa: E501



        :return: The signature of this StateProofSigSlot.  # noqa: E501
        :rtype: StateProofSignature
        """
        return self._signature

    @signature.setter
    def signature(self, signature):
        """Sets the signature of this StateProofSigSlot.



        :param signature: The signature of this StateProofSigSlot.  # noqa: E501
        :type signature: StateProofSignature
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
        if not isinstance(other, StateProofSigSlot):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofSigSlot):
            return True

        return self.dictify() != other.dictify()
