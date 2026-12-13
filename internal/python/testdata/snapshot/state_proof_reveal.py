# coding: utf-8


import pprint


class StateProofReveal(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "participant": "StateProofParticipant",
        "position": "int",
        "sig_slot": "StateProofSigSlot",
    }

    attribute_map = {
        "participant": "participant",
        "position": "position",
        "sig_slot": "sig-slot",
    }

    def __init__(
        self, *, participant=None, position=None, sig_slot=None
    ):  # noqa: E501
        """StateProofReveal - a model defined in OpenAPI"""  # noqa: E501

        self._participant = None
        self._position = None
        self._sig_slot = None

        if participant is not None:
            self.participant = participant
        if position is not None:
            self.position = position
        if sig_slot is not None:
            self.sig_slot = sig_slot

    @property
    def participant(self):
        """Gets the participant of this StateProofReveal.  # noqa: E501

        \\[p\\]  # noqa: E501

        :return: The participant of this StateProofReveal.  # noqa: E501
        :rtype: StateProofParticipant
        """
        return self._participant

    @participant.setter
    def participant(self, participant):
        """Sets the participant of this StateProofReveal.

        \\[p\\]  # noqa: E501

        :param participant: The participant of this StateProofReveal.  # noqa: E501
        :type participant: StateProofParticipant
        """

        self._participant = participant

    @property
    def position(self):
        """Gets the position of this StateProofReveal.  # noqa: E501

        The position in the signature and participants arrays corresponding to this entry.  # noqa: E501

        :return: The position of this StateProofReveal.  # noqa: E501
        :rtype: int
        """
        return self._position

    @position.setter
    def position(self, position):
        """Sets the position of this StateProofReveal.

        The position in the signature and participants arrays corresponding to this entry.  # noqa: E501

        :param position: The position of this StateProofReveal.  # noqa: E501
        :type position: int
        """

        self._position = position

    @property
    def sig_slot(self):
        """Gets the sig_slot of this StateProofReveal.  # noqa: E501

        \\[s\\]  # noqa: E501

        :return: The sig_slot of this StateProofReveal.  # noqa: E501
        :rtype: StateProofSigSlot
        """
        return self._sig_slot

    @sig_slot.setter
    def sig_slot(self, sig_slot):
        """Sets the sig_slot of this StateProofReveal.

        \\[s\\]  # noqa: E501

        :param sig_slot: The sig_slot of this StateProofReveal.  # noqa: E501
        :type sig_slot: StateProofSigSlot
        """

        self._sig_slot = sig_slot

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
        if not isinstance(other, StateProofReveal):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, StateProofReveal):
            return True

        return self.dictify() != other.dictify()
