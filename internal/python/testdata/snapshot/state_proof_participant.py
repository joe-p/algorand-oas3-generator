# coding: utf-8


import pprint


class StateProofParticipant(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"verifier": "StateProofVerifier", "weight": "int"}

    attribute_map = {"verifier": "verifier", "weight": "weight"}

    def __init__(self, *, verifier=None, weight=None):  # noqa: E501
        """StateProofParticipant - a model defined in OpenAPI"""  # noqa: E501

        self._verifier = None
        self._weight = None

        if verifier is not None:
            self.verifier = verifier
        if weight is not None:
            self.weight = weight

    @property
    def verifier(self):
        """Gets the verifier of this StateProofParticipant.  # noqa: E501

        \\[p\\]  # noqa: E501

        :return: The verifier of this StateProofParticipant.  # noqa: E501
        :rtype: StateProofVerifier
        """
        return self._verifier

    @verifier.setter
    def verifier(self, verifier):
        """Sets the verifier of this StateProofParticipant.

        \\[p\\]  # noqa: E501

        :param verifier: The verifier of this StateProofParticipant.  # noqa: E501
        :type verifier: StateProofVerifier
        """

        self._verifier = verifier

    @property
    def weight(self):
        """Gets the weight of this StateProofParticipant.  # noqa: E501

        \\[w\\]  # noqa: E501

        :return: The weight of this StateProofParticipant.  # noqa: E501
        :rtype: int
        """
        return self._weight

    @weight.setter
    def weight(self, weight):
        """Sets the weight of this StateProofParticipant.

        \\[w\\]  # noqa: E501

        :param weight: The weight of this StateProofParticipant.  # noqa: E501
        :type weight: int
        """

        self._weight = weight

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
        if not isinstance(other, StateProofParticipant):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofParticipant):
            return True

        return self.dictify() != other.dictify()
