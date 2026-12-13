# coding: utf-8


import pprint


class TransactionHeartbeat(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "hb_address": "str",
        "hb_challenge_discount": "bool",
        "hb_key_dilution": "int",
        "hb_proof": "HbProofFields",
        "hb_seed": "str",
        "hb_vote_id": "str",
    }

    attribute_map = {
        "hb_address": "hb-address",
        "hb_challenge_discount": "hb-challenge-discount",
        "hb_key_dilution": "hb-key-dilution",
        "hb_proof": "hb-proof",
        "hb_seed": "hb-seed",
        "hb_vote_id": "hb-vote-id",
    }

    def __init__(
        self,
        *,
        hb_address=None,
        hb_challenge_discount=None,
        hb_key_dilution=None,
        hb_proof=None,
        hb_seed=None,
        hb_vote_id=None,
    ):  # noqa: E501
        """TransactionHeartbeat - a model defined in OpenAPI"""  # noqa: E501

        self._hb_address = None
        self._hb_challenge_discount = None
        self._hb_key_dilution = None
        self._hb_proof = None
        self._hb_seed = None
        self._hb_vote_id = None

        self.hb_address = hb_address
        if hb_challenge_discount is not None:
            self.hb_challenge_discount = hb_challenge_discount
        self.hb_key_dilution = hb_key_dilution
        self.hb_proof = hb_proof
        self.hb_seed = hb_seed
        self.hb_vote_id = hb_vote_id

    @property
    def hb_address(self):
        """Gets the hb_address of this TransactionHeartbeat.  # noqa: E501

        \\[hbad\\] HbAddress is the account this txn is proving onlineness for.  # noqa: E501

        :return: The hb_address of this TransactionHeartbeat.  # noqa: E501
        :rtype: str
        """
        return self._hb_address

    @hb_address.setter
    def hb_address(self, hb_address):
        """Sets the hb_address of this TransactionHeartbeat.

        \\[hbad\\] HbAddress is the account this txn is proving onlineness for.  # noqa: E501

        :param hb_address: The hb_address of this TransactionHeartbeat.  # noqa: E501
        :type hb_address: str
        """

        self._hb_address = hb_address

    @property
    def hb_challenge_discount(self):
        """Gets the hb_challenge_discount of this TransactionHeartbeat.  # noqa: E501

        \\[hbc\\] HbChallengeDiscount requests the challenge fee discount, reducing the required fee by one min fee. It is a request, not an assertion: it is granted only if HbAddress is actually under challenge.  # noqa: E501

        :return: The hb_challenge_discount of this TransactionHeartbeat.  # noqa: E501
        :rtype: bool
        """
        return self._hb_challenge_discount

    @hb_challenge_discount.setter
    def hb_challenge_discount(self, hb_challenge_discount):
        """Sets the hb_challenge_discount of this TransactionHeartbeat.

        \\[hbc\\] HbChallengeDiscount requests the challenge fee discount, reducing the required fee by one min fee. It is a request, not an assertion: it is granted only if HbAddress is actually under challenge.  # noqa: E501

        :param hb_challenge_discount: The hb_challenge_discount of this TransactionHeartbeat.  # noqa: E501
        :type hb_challenge_discount: bool
        """

        self._hb_challenge_discount = hb_challenge_discount

    @property
    def hb_key_dilution(self):
        """Gets the hb_key_dilution of this TransactionHeartbeat.  # noqa: E501

        \\[hbkd\\] HbKeyDilution must match HbAddress account's current KeyDilution.  # noqa: E501

        :return: The hb_key_dilution of this TransactionHeartbeat.  # noqa: E501
        :rtype: int
        """
        return self._hb_key_dilution

    @hb_key_dilution.setter
    def hb_key_dilution(self, hb_key_dilution):
        """Sets the hb_key_dilution of this TransactionHeartbeat.

        \\[hbkd\\] HbKeyDilution must match HbAddress account's current KeyDilution.  # noqa: E501

        :param hb_key_dilution: The hb_key_dilution of this TransactionHeartbeat.  # noqa: E501
        :type hb_key_dilution: int
        """

        self._hb_key_dilution = hb_key_dilution

    @property
    def hb_proof(self):
        """Gets the hb_proof of this TransactionHeartbeat.  # noqa: E501

        \\[hbprf\\] HbProof is a signature using HeartbeatAddress's partkey, thereby showing it is online.  # noqa: E501

        :return: The hb_proof of this TransactionHeartbeat.  # noqa: E501
        :rtype: HbProofFields
        """
        return self._hb_proof

    @hb_proof.setter
    def hb_proof(self, hb_proof):
        """Sets the hb_proof of this TransactionHeartbeat.

        \\[hbprf\\] HbProof is a signature using HeartbeatAddress's partkey, thereby showing it is online.  # noqa: E501

        :param hb_proof: The hb_proof of this TransactionHeartbeat.  # noqa: E501
        :type hb_proof: HbProofFields
        """

        self._hb_proof = hb_proof

    @property
    def hb_seed(self):
        """Gets the hb_seed of this TransactionHeartbeat.  # noqa: E501

        \\[hbsd\\] HbSeed must be the block seed for the this transaction's firstValid block.  # noqa: E501

        :return: The hb_seed of this TransactionHeartbeat.  # noqa: E501
        :rtype: str
        """
        return self._hb_seed

    @hb_seed.setter
    def hb_seed(self, hb_seed):
        """Sets the hb_seed of this TransactionHeartbeat.

        \\[hbsd\\] HbSeed must be the block seed for the this transaction's firstValid block.  # noqa: E501

        :param hb_seed: The hb_seed of this TransactionHeartbeat.  # noqa: E501
        :type hb_seed: str
        """

        self._hb_seed = hb_seed

    @property
    def hb_vote_id(self):
        """Gets the hb_vote_id of this TransactionHeartbeat.  # noqa: E501

        \\[hbvid\\] HbVoteID must match the HbAddress account's current VoteID.  # noqa: E501

        :return: The hb_vote_id of this TransactionHeartbeat.  # noqa: E501
        :rtype: str
        """
        return self._hb_vote_id

    @hb_vote_id.setter
    def hb_vote_id(self, hb_vote_id):
        """Sets the hb_vote_id of this TransactionHeartbeat.

        \\[hbvid\\] HbVoteID must match the HbAddress account's current VoteID.  # noqa: E501

        :param hb_vote_id: The hb_vote_id of this TransactionHeartbeat.  # noqa: E501
        :type hb_vote_id: str
        """

        self._hb_vote_id = hb_vote_id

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
        if not isinstance(other, TransactionHeartbeat):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionHeartbeat):
            return True

        return self.dictify() != other.dictify()
