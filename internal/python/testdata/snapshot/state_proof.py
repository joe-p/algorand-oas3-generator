# coding: utf-8


import pprint


class StateProof(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"message": "StateProofMessage", "state_proof": "str"}

    attribute_map = {"message": "Message", "state_proof": "StateProof"}

    def __init__(self, *, message=None, state_proof=None):  # noqa: E501
        """StateProof - a model defined in OpenAPI"""  # noqa: E501

        self._message = None
        self._state_proof = None

        self.message = message
        self.state_proof = state_proof

    @property
    def message(self):
        """Gets the message of this StateProof.  # noqa: E501

        Represents the message that the state proofs are attesting to.  # noqa: E501

        :return: The message of this StateProof.  # noqa: E501
        :rtype: StateProofMessage
        """
        return self._message

    @message.setter
    def message(self, message):
        """Sets the message of this StateProof.

        Represents the message that the state proofs are attesting to.  # noqa: E501

        :param message: The message of this StateProof.  # noqa: E501
        :type message: StateProofMessage
        """

        self._message = message

    @property
    def state_proof(self):
        """Gets the state_proof of this StateProof.  # noqa: E501

        The encoded StateProof for the message.  # noqa: E501

        :return: The state_proof of this StateProof.  # noqa: E501
        :rtype: str
        """
        return self._state_proof

    @state_proof.setter
    def state_proof(self, state_proof):
        """Sets the state_proof of this StateProof.

        The encoded StateProof for the message.  # noqa: E501

        :param state_proof: The state_proof of this StateProof.  # noqa: E501
        :type state_proof: str
        """

        self._state_proof = state_proof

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
        if not isinstance(other, StateProof):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProof):
            return True

        return self.dictify() != other.dictify()
