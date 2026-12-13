# coding: utf-8


import pprint


class TransactionAssetFreeze(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "address": "str",
        "asset_id": "int",
        "new_freeze_status": "bool",
    }

    attribute_map = {
        "address": "address",
        "asset_id": "asset-id",
        "new_freeze_status": "new-freeze-status",
    }

    def __init__(
        self, *, address=None, asset_id=None, new_freeze_status=None
    ):  # noqa: E501
        """TransactionAssetFreeze - a model defined in OpenAPI"""  # noqa: E501

        self._address = None
        self._asset_id = None
        self._new_freeze_status = None

        self.address = address
        self.asset_id = asset_id
        self.new_freeze_status = new_freeze_status

    @property
    def address(self):
        """Gets the address of this TransactionAssetFreeze.  # noqa: E501

        \\[fadd\\] Address of the account whose asset is being frozen or thawed.  # noqa: E501

        :return: The address of this TransactionAssetFreeze.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this TransactionAssetFreeze.

        \\[fadd\\] Address of the account whose asset is being frozen or thawed.  # noqa: E501

        :param address: The address of this TransactionAssetFreeze.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def asset_id(self):
        """Gets the asset_id of this TransactionAssetFreeze.  # noqa: E501

        \\[faid\\] ID of the asset being frozen or thawed.  # noqa: E501

        :return: The asset_id of this TransactionAssetFreeze.  # noqa: E501
        :rtype: int
        """
        return self._asset_id

    @asset_id.setter
    def asset_id(self, asset_id):
        """Sets the asset_id of this TransactionAssetFreeze.

        \\[faid\\] ID of the asset being frozen or thawed.  # noqa: E501

        :param asset_id: The asset_id of this TransactionAssetFreeze.  # noqa: E501
        :type asset_id: int
        """

        self._asset_id = asset_id

    @property
    def new_freeze_status(self):
        """Gets the new_freeze_status of this TransactionAssetFreeze.  # noqa: E501

        \\[afrz\\] The new freeze status.  # noqa: E501

        :return: The new_freeze_status of this TransactionAssetFreeze.  # noqa: E501
        :rtype: bool
        """
        return self._new_freeze_status

    @new_freeze_status.setter
    def new_freeze_status(self, new_freeze_status):
        """Sets the new_freeze_status of this TransactionAssetFreeze.

        \\[afrz\\] The new freeze status.  # noqa: E501

        :param new_freeze_status: The new_freeze_status of this TransactionAssetFreeze.  # noqa: E501
        :type new_freeze_status: bool
        """

        self._new_freeze_status = new_freeze_status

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
        if not isinstance(other, TransactionAssetFreeze):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionAssetFreeze):
            return True

        return self.dictify() != other.dictify()
