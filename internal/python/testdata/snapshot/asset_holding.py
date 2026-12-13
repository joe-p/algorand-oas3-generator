# coding: utf-8


import pprint


class AssetHolding(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "amount": "int",
        "asset_id": "int",
        "creator": "str",
        "is_frozen": "bool",
        "deleted": "bool",
        "opted_in_at_round": "int",
        "opted_out_at_round": "int",
    }

    attribute_map = {
        "amount": "amount",
        "asset_id": "asset-id",
        "creator": "creator",
        "is_frozen": "is-frozen",
        "deleted": "deleted",
        "opted_in_at_round": "opted-in-at-round",
        "opted_out_at_round": "opted-out-at-round",
    }

    def __init__(
        self,
        amount=None,
        asset_id=None,
        creator=None,
        is_frozen=None,
        *,
        deleted=None,
        opted_in_at_round=None,
        opted_out_at_round=None,
    ):  # noqa: E501
        """AssetHolding - a model defined in OpenAPI"""  # noqa: E501

        self._amount = None
        self._asset_id = None
        self._creator = None
        self._is_frozen = None
        self._deleted = None
        self._opted_in_at_round = None
        self._opted_out_at_round = None

        self.amount = amount
        self.asset_id = asset_id
        if creator is not None:
            self.creator = creator
        self.is_frozen = is_frozen
        if deleted is not None:
            self.deleted = deleted
        if opted_in_at_round is not None:
            self.opted_in_at_round = opted_in_at_round
        if opted_out_at_round is not None:
            self.opted_out_at_round = opted_out_at_round

    @property
    def amount(self):
        """Gets the amount of this AssetHolding.  # noqa: E501

        \\[a\\] number of units held.  # noqa: E501

        :return: The amount of this AssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._amount

    @amount.setter
    def amount(self, amount):
        """Sets the amount of this AssetHolding.

        \\[a\\] number of units held.  # noqa: E501

        :param amount: The amount of this AssetHolding.  # noqa: E501
        :type amount: int
        """

        self._amount = amount

    @property
    def asset_id(self):
        """Gets the asset_id of this AssetHolding.  # noqa: E501

        Asset ID of the holding.  # noqa: E501

        :return: The asset_id of this AssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._asset_id

    @asset_id.setter
    def asset_id(self, asset_id):
        """Sets the asset_id of this AssetHolding.

        Asset ID of the holding.  # noqa: E501

        :param asset_id: The asset_id of this AssetHolding.  # noqa: E501
        :type asset_id: int
        """

        self._asset_id = asset_id

    @property
    def creator(self):
        """Gets the creator of this AssetHolding.  # noqa: E501

        Address that created this asset. This is the address where the parameters for this asset can be found, and also the address where unwanted asset units can be sent in the worst case.  # noqa: E501

        :return: The creator of this AssetHolding.  # noqa: E501
        :rtype: str
        """
        return self._creator

    @creator.setter
    def creator(self, creator):
        """Sets the creator of this AssetHolding.

        Address that created this asset. This is the address where the parameters for this asset can be found, and also the address where unwanted asset units can be sent in the worst case.  # noqa: E501

        :param creator: The creator of this AssetHolding.  # noqa: E501
        :type creator: str
        """

        self._creator = creator

    @property
    def is_frozen(self):
        """Gets the is_frozen of this AssetHolding.  # noqa: E501

        \\[f\\] whether or not the holding is frozen.  # noqa: E501

        :return: The is_frozen of this AssetHolding.  # noqa: E501
        :rtype: bool
        """
        return self._is_frozen

    @is_frozen.setter
    def is_frozen(self, is_frozen):
        """Sets the is_frozen of this AssetHolding.

        \\[f\\] whether or not the holding is frozen.  # noqa: E501

        :param is_frozen: The is_frozen of this AssetHolding.  # noqa: E501
        :type is_frozen: bool
        """

        self._is_frozen = is_frozen

    @property
    def deleted(self):
        """Gets the deleted of this AssetHolding.  # noqa: E501

        Whether or not the asset holding is currently deleted from its account.  # noqa: E501

        :return: The deleted of this AssetHolding.  # noqa: E501
        :rtype: bool
        """
        return self._deleted

    @deleted.setter
    def deleted(self, deleted):
        """Sets the deleted of this AssetHolding.

        Whether or not the asset holding is currently deleted from its account.  # noqa: E501

        :param deleted: The deleted of this AssetHolding.  # noqa: E501
        :type deleted: bool
        """

        self._deleted = deleted

    @property
    def opted_in_at_round(self):
        """Gets the opted_in_at_round of this AssetHolding.  # noqa: E501

        Round during which the account opted into this asset holding.  # noqa: E501

        :return: The opted_in_at_round of this AssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._opted_in_at_round

    @opted_in_at_round.setter
    def opted_in_at_round(self, opted_in_at_round):
        """Sets the opted_in_at_round of this AssetHolding.

        Round during which the account opted into this asset holding.  # noqa: E501

        :param opted_in_at_round: The opted_in_at_round of this AssetHolding.  # noqa: E501
        :type opted_in_at_round: int
        """

        self._opted_in_at_round = opted_in_at_round

    @property
    def opted_out_at_round(self):
        """Gets the opted_out_at_round of this AssetHolding.  # noqa: E501

        Round during which the account opted out of this asset holding.  # noqa: E501

        :return: The opted_out_at_round of this AssetHolding.  # noqa: E501
        :rtype: int
        """
        return self._opted_out_at_round

    @opted_out_at_round.setter
    def opted_out_at_round(self, opted_out_at_round):
        """Sets the opted_out_at_round of this AssetHolding.

        Round during which the account opted out of this asset holding.  # noqa: E501

        :param opted_out_at_round: The opted_out_at_round of this AssetHolding.  # noqa: E501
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
        if not isinstance(other, AssetHolding):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, AssetHolding):
            return True

        return self.dictify() != other.dictify()
