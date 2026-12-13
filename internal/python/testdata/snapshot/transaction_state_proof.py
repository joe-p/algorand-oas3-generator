# coding: utf-8


import pprint


class TransactionStateProof(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "message": "IndexerStateProofMessage",
        "state_proof": "StateProofFields",
        "state_proof_type": "int",
    }

    attribute_map = {
        "message": "message",
        "state_proof": "state-proof",
        "state_proof_type": "state-proof-type",
    }

    def __init__(
        self, *, message=None, state_proof=None, state_proof_type=None
    ):  # noqa: E501
        """TransactionStateProof - a model defined in OpenAPI"""  # noqa: E501

        self._message = None
        self._state_proof = None
        self._state_proof_type = None

        if message is not None:
            self.message = message
        if state_proof is not None:
            self.state_proof = state_proof
        if state_proof_type is not None:
            self.state_proof_type = state_proof_type

    @property
    def message(self):
        """Gets the message of this TransactionStateProof.  # noqa: E501

        \\[spmsg\\]  # noqa: E501

        :return: The message of this TransactionStateProof.  # noqa: E501
        :rtype: IndexerStateProofMessage
        """
        return self._message

    @message.setter
    def message(self, message):
        """Sets the message of this TransactionStateProof.

        \\[spmsg\\]  # noqa: E501

        :param message: The message of this TransactionStateProof.  # noqa: E501
        :type message: IndexerStateProofMessage
        """

        self._message = message

    @property
    def state_proof(self):
        """Gets the state_proof of this TransactionStateProof.  # noqa: E501

        \\[sp\\] represents a state proof.  Definition: crypto/stateproof/structs.go : StateProof  # noqa: E501

        :return: The state_proof of this TransactionStateProof.  # noqa: E501
        :rtype: StateProofFields
        """
        return self._state_proof

    @state_proof.setter
    def state_proof(self, state_proof):
        """Sets the state_proof of this TransactionStateProof.

        \\[sp\\] represents a state proof.  Definition: crypto/stateproof/structs.go : StateProof  # noqa: E501

        :param state_proof: The state_proof of this TransactionStateProof.  # noqa: E501
        :type state_proof: StateProofFields
        """

        self._state_proof = state_proof

    @property
    def state_proof_type(self):
        """Gets the state_proof_type of this TransactionStateProof.  # noqa: E501

        \\[sptype\\] Type of the state proof. Integer representing an entry defined in protocol/stateproof.go  # noqa: E501

        :return: The state_proof_type of this TransactionStateProof.  # noqa: E501
        :rtype: int
        """
        return self._state_proof_type

    @state_proof_type.setter
    def state_proof_type(self, state_proof_type):
        """Sets the state_proof_type of this TransactionStateProof.

        \\[sptype\\] Type of the state proof. Integer representing an entry defined in protocol/stateproof.go  # noqa: E501

        :param state_proof_type: The state_proof_type of this TransactionStateProof.  # noqa: E501
        :type state_proof_type: int
        """

        self._state_proof_type = state_proof_type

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
        if not isinstance(other, TransactionStateProof):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionStateProof):
            return True

        return self.dictify() != other.dictify()
