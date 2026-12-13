# coding: utf-8


import pprint


class Asset(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "index": "int",
        "params": "AssetParams",
        "created_at_round": "int",
        "deleted": "bool",
        "destroyed_at_round": "int",
    }

    attribute_map = {
        "index": "index",
        "params": "params",
        "created_at_round": "created-at-round",
        "deleted": "deleted",
        "destroyed_at_round": "destroyed-at-round",
    }

    def __init__(
        self,
        index=None,
        params=None,
        *,
        created_at_round=None,
        deleted=None,
        destroyed_at_round=None,
    ):  # noqa: E501
        """Asset - a model defined in OpenAPI"""  # noqa: E501

        self._index = None
        self._params = None
        self._created_at_round = None
        self._deleted = None
        self._destroyed_at_round = None

        self.index = index
        if params is not None:
            self.params = params
        if created_at_round is not None:
            self.created_at_round = created_at_round
        if deleted is not None:
            self.deleted = deleted
        if destroyed_at_round is not None:
            self.destroyed_at_round = destroyed_at_round

    @property
    def index(self):
        """Gets the index of this Asset.  # noqa: E501

        unique asset identifier  # noqa: E501

        :return: The index of this Asset.  # noqa: E501
        :rtype: int
        """
        return self._index

    @index.setter
    def index(self, index):
        """Sets the index of this Asset.

        unique asset identifier  # noqa: E501

        :param index: The index of this Asset.  # noqa: E501
        :type index: int
        """

        self._index = index

    @property
    def params(self):
        """Gets the params of this Asset.  # noqa: E501

        AssetParams specifies the parameters for an asset.  \\[apar\\] when part of an AssetConfig transaction.  Definition: data/transactions/asset.go : AssetParams  # noqa: E501

        :return: The params of this Asset.  # noqa: E501
        :rtype: AssetParams
        """
        return self._params

    @params.setter
    def params(self, params):
        """Sets the params of this Asset.

        AssetParams specifies the parameters for an asset.  \\[apar\\] when part of an AssetConfig transaction.  Definition: data/transactions/asset.go : AssetParams  # noqa: E501

        :param params: The params of this Asset.  # noqa: E501
        :type params: AssetParams
        """

        self._params = params

    @property
    def created_at_round(self):
        """Gets the created_at_round of this Asset.  # noqa: E501

        Round during which this asset was created.  # noqa: E501

        :return: The created_at_round of this Asset.  # noqa: E501
        :rtype: int
        """
        return self._created_at_round

    @created_at_round.setter
    def created_at_round(self, created_at_round):
        """Sets the created_at_round of this Asset.

        Round during which this asset was created.  # noqa: E501

        :param created_at_round: The created_at_round of this Asset.  # noqa: E501
        :type created_at_round: int
        """

        self._created_at_round = created_at_round

    @property
    def deleted(self):
        """Gets the deleted of this Asset.  # noqa: E501

        Whether or not this asset is currently deleted.  # noqa: E501

        :return: The deleted of this Asset.  # noqa: E501
        :rtype: bool
        """
        return self._deleted

    @deleted.setter
    def deleted(self, deleted):
        """Sets the deleted of this Asset.

        Whether or not this asset is currently deleted.  # noqa: E501

        :param deleted: The deleted of this Asset.  # noqa: E501
        :type deleted: bool
        """

        self._deleted = deleted

    @property
    def destroyed_at_round(self):
        """Gets the destroyed_at_round of this Asset.  # noqa: E501

        Round during which this asset was destroyed.  # noqa: E501

        :return: The destroyed_at_round of this Asset.  # noqa: E501
        :rtype: int
        """
        return self._destroyed_at_round

    @destroyed_at_round.setter
    def destroyed_at_round(self, destroyed_at_round):
        """Sets the destroyed_at_round of this Asset.

        Round during which this asset was destroyed.  # noqa: E501

        :param destroyed_at_round: The destroyed_at_round of this Asset.  # noqa: E501
        :type destroyed_at_round: int
        """

        self._destroyed_at_round = destroyed_at_round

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
        if not isinstance(other, Asset):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Asset):
            return True

        return self.dictify() != other.dictify()
