# coding: utf-8


import pprint


class MiniAssetHolding(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "address": "str",
        "amount": "int",
        "deleted": "bool",
        "is_frozen": "bool",
        "opted_in_at_round": "int",
        "opted_out_at_round": "int",
    }

    attribute_map = {
        "address": "address",
        "amount": "amount",
        "deleted": "deleted",
        "is_frozen": "is-frozen",
        "opted_in_at_round": "opted-in-at-round",
        "opted_out_at_round": "opted-out-at-round",
    }

    def __init__(
        self,
        *,
        address=None,
        amount=None,
        deleted=None,
        is_frozen=None,
        opted_in_at_round=None,
        opted_out_at_round=None,
    ):  # noqa: E501
        """MiniAssetHolding - a model defined in OpenAPI"""  # noqa: E501

        self._address = None
        self._amount = None
        self._deleted = None
        self._is_frozen = None
        self._opted_in_at_round = None
        self._opted_out_at_round = None

        self.address = address
        self.amount = amount
        if deleted is not None:
            self.deleted = deleted
        self.is_frozen = is_frozen
        if opted_in_at_round is not None:
            self.opted_in_at_round = opted_in_at_round
        if opted_out_at_round is not None:
            self.opted_out_at_round = opted_out_at_round

    @property
    def address(self):
        """Gets the address of this MiniAssetHolding.  # noqa: E501



        :return: The address of this MiniAssetHolding.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this MiniAssetHolding.



        :param address: The address of this MiniAssetHolding.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def amount(self):
        """Gets the amount of this MiniAssetHolding.  # noqa: E501



        :return: The amount of this MiniAssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._amount

    @amount.setter
    def amount(self, amount):
        """Sets the amount of this MiniAssetHolding.



        :param amount: The amount of this MiniAssetHolding.  # noqa: E501
        :type amount: int
        """

        self._amount = amount

    @property
    def deleted(self):
        """Gets the deleted of this MiniAssetHolding.  # noqa: E501

        Whether or not this asset holding is currently deleted from its account.  # noqa: E501

        :return: The deleted of this MiniAssetHolding.  # noqa: E501
        :rtype: bool
        """
        return self._deleted

    @deleted.setter
    def deleted(self, deleted):
        """Sets the deleted of this MiniAssetHolding.

        Whether or not this asset holding is currently deleted from its account.  # noqa: E501

        :param deleted: The deleted of this MiniAssetHolding.  # noqa: E501
        :type deleted: bool
        """

        self._deleted = deleted

    @property
    def is_frozen(self):
        """Gets the is_frozen of this MiniAssetHolding.  # noqa: E501



        :return: The is_frozen of this MiniAssetHolding.  # noqa: E501
        :rtype: bool
        """
        return self._is_frozen

    @is_frozen.setter
    def is_frozen(self, is_frozen):
        """Sets the is_frozen of this MiniAssetHolding.



        :param is_frozen: The is_frozen of this MiniAssetHolding.  # noqa: E501
        :type is_frozen: bool
        """

        self._is_frozen = is_frozen

    @property
    def opted_in_at_round(self):
        """Gets the opted_in_at_round of this MiniAssetHolding.  # noqa: E501

        Round during which the account opted into the asset.  # noqa: E501

        :return: The opted_in_at_round of this MiniAssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._opted_in_at_round

    @opted_in_at_round.setter
    def opted_in_at_round(self, opted_in_at_round):
        """Sets the opted_in_at_round of this MiniAssetHolding.

        Round during which the account opted into the asset.  # noqa: E501

        :param opted_in_at_round: The opted_in_at_round of this MiniAssetHolding.  # noqa: E501
        :type opted_in_at_round: int
        """

        self._opted_in_at_round = opted_in_at_round

    @property
    def opted_out_at_round(self):
        """Gets the opted_out_at_round of this MiniAssetHolding.  # noqa: E501

        Round during which the account opted out of the asset.  # noqa: E501

        :return: The opted_out_at_round of this MiniAssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._opted_out_at_round

    @opted_out_at_round.setter
    def opted_out_at_round(self, opted_out_at_round):
        """Sets the opted_out_at_round of this MiniAssetHolding.

        Round during which the account opted out of the asset.  # noqa: E501

        :param opted_out_at_round: The opted_out_at_round of this MiniAssetHolding.  # noqa: E501
        :type opted_out_at_round: int
        """

        self._opted_out_at_round = opted_out_at_round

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
        if not isinstance(other, MiniAssetHolding):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, MiniAssetHolding):
            return True

        return self.dictify() != other.dictify()
