# coding: utf-8


import pprint


class TransactionAssetTransfer(object):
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
        "close_amount": "int",
        "close_to": "str",
        "receiver": "str",
        "sender": "str",
    }

    attribute_map = {
        "amount": "amount",
        "asset_id": "asset-id",
        "close_amount": "close-amount",
        "close_to": "close-to",
        "receiver": "receiver",
        "sender": "sender",
    }

    def __init__(
        self,
        *,
        amount=None,
        asset_id=None,
        close_amount=None,
        close_to=None,
        receiver=None,
        sender=None,
    ):  # noqa: E501
        """TransactionAssetTransfer - a model defined in OpenAPI"""  # noqa: E501

        self._amount = None
        self._asset_id = None
        self._close_amount = None
        self._close_to = None
        self._receiver = None
        self._sender = None

        self.amount = amount
        self.asset_id = asset_id
        if close_amount is not None:
            self.close_amount = close_amount
        if close_to is not None:
            self.close_to = close_to
        self.receiver = receiver
        if sender is not None:
            self.sender = sender

    @property
    def amount(self):
        """Gets the amount of this TransactionAssetTransfer.  # noqa: E501

        \\[aamt\\] Amount of asset to transfer. A zero amount transferred to self allocates that asset in the account's Assets map.  # noqa: E501

        :return: The amount of this TransactionAssetTransfer.  # noqa: E501
        :rtype: int
        """
        return self._amount

    @amount.setter
    def amount(self, amount):
        """Sets the amount of this TransactionAssetTransfer.

        \\[aamt\\] Amount of asset to transfer. A zero amount transferred to self allocates that asset in the account's Assets map.  # noqa: E501

        :param amount: The amount of this TransactionAssetTransfer.  # noqa: E501
        :type amount: int
        """

        self._amount = amount

    @property
    def asset_id(self):
        """Gets the asset_id of this TransactionAssetTransfer.  # noqa: E501

        \\[xaid\\] ID of the asset being transferred.  # noqa: E501

        :return: The asset_id of this TransactionAssetTransfer.  # noqa: E501
        :rtype: int
        """
        return self._asset_id

    @asset_id.setter
    def asset_id(self, asset_id):
        """Sets the asset_id of this TransactionAssetTransfer.

        \\[xaid\\] ID of the asset being transferred.  # noqa: E501

        :param asset_id: The asset_id of this TransactionAssetTransfer.  # noqa: E501
        :type asset_id: int
        """

        self._asset_id = asset_id

    @property
    def close_amount(self):
        """Gets the close_amount of this TransactionAssetTransfer.  # noqa: E501

        Number of assets transferred to the close-to account as part of the transaction.  # noqa: E501

        :return: The close_amount of this TransactionAssetTransfer.  # noqa: E501
        :rtype: int
        """
        return self._close_amount

    @close_amount.setter
    def close_amount(self, close_amount):
        """Sets the close_amount of this TransactionAssetTransfer.

        Number of assets transferred to the close-to account as part of the transaction.  # noqa: E501

        :param close_amount: The close_amount of this TransactionAssetTransfer.  # noqa: E501
        :type close_amount: int
        """

        self._close_amount = close_amount

    @property
    def close_to(self):
        """Gets the close_to of this TransactionAssetTransfer.  # noqa: E501

        \\[aclose\\] Indicates that the asset should be removed from the account's Assets map, and specifies where the remaining asset holdings should be transferred.  It's always valid to transfer remaining asset holdings to the creator account.  # noqa: E501

        :return: The close_to of this TransactionAssetTransfer.  # noqa: E501
        :rtype: str
        """
        return self._close_to

    @close_to.setter
    def close_to(self, close_to):
        """Sets the close_to of this TransactionAssetTransfer.

        \\[aclose\\] Indicates that the asset should be removed from the account's Assets map, and specifies where the remaining asset holdings should be transferred.  It's always valid to transfer remaining asset holdings to the creator account.  # noqa: E501

        :param close_to: The close_to of this TransactionAssetTransfer.  # noqa: E501
        :type close_to: str
        """

        self._close_to = close_to

    @property
    def receiver(self):
        """Gets the receiver of this TransactionAssetTransfer.  # noqa: E501

        \\[arcv\\] Recipient address of the transfer.  # noqa: E501

        :return: The receiver of this TransactionAssetTransfer.  # noqa: E501
        :rtype: str
        """
        return self._receiver

    @receiver.setter
    def receiver(self, receiver):
        """Sets the receiver of this TransactionAssetTransfer.

        \\[arcv\\] Recipient address of the transfer.  # noqa: E501

        :param receiver: The receiver of this TransactionAssetTransfer.  # noqa: E501
        :type receiver: str
        """

        self._receiver = receiver

    @property
    def sender(self):
        """Gets the sender of this TransactionAssetTransfer.  # noqa: E501

        \\[asnd\\] The effective sender during a clawback transactions. If this is not a zero value, the real transaction sender must be the Clawback address from the AssetParams.  # noqa: E501

        :return: The sender of this TransactionAssetTransfer.  # noqa: E501
        :rtype: str
        """
        return self._sender

    @sender.setter
    def sender(self, sender):
        """Sets the sender of this TransactionAssetTransfer.

        \\[asnd\\] The effective sender during a clawback transactions. If this is not a zero value, the real transaction sender must be the Clawback address from the AssetParams.  # noqa: E501

        :param sender: The sender of this TransactionAssetTransfer.  # noqa: E501
        :type sender: str
        """

        self._sender = sender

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
        if not isinstance(other, TransactionAssetTransfer):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionAssetTransfer):
            return True

        return self.dictify() != other.dictify()
