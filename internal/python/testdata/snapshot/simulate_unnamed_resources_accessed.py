# coding: utf-8


import pprint


class SimulateUnnamedResourcesAccessed(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "accounts": "list[str]",
        "app_locals": "list[ApplicationLocalReference]",
        "apps": "list[int]",
        "asset_holdings": "list[AssetHoldingReference]",
        "assets": "list[int]",
        "boxes": "list[BoxReference]",
        "extra_box_refs": "int",
    }

    attribute_map = {
        "accounts": "accounts",
        "app_locals": "app-locals",
        "apps": "apps",
        "asset_holdings": "asset-holdings",
        "assets": "assets",
        "boxes": "boxes",
        "extra_box_refs": "extra-box-refs",
    }

    def __init__(
        self,
        *,
        accounts=None,
        app_locals=None,
        apps=None,
        asset_holdings=None,
        assets=None,
        boxes=None,
        extra_box_refs=None,
    ):  # noqa: E501
        """SimulateUnnamedResourcesAccessed - a model defined in OpenAPI"""  # noqa: E501

        self._accounts = None
        self._app_locals = None
        self._apps = None
        self._asset_holdings = None
        self._assets = None
        self._boxes = None
        self._extra_box_refs = None

        if accounts is not None:
            self.accounts = accounts
        if app_locals is not None:
            self.app_locals = app_locals
        if apps is not None:
            self.apps = apps
        if asset_holdings is not None:
            self.asset_holdings = asset_holdings
        if assets is not None:
            self.assets = assets
        if boxes is not None:
            self.boxes = boxes
        if extra_box_refs is not None:
            self.extra_box_refs = extra_box_refs

    @property
    def accounts(self):
        """Gets the accounts of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The unnamed accounts that were referenced. The order of this array is arbitrary.  # noqa: E501

        :return: The accounts of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: list[str]
        """
        return self._accounts

    @accounts.setter
    def accounts(self, accounts):
        """Sets the accounts of this SimulateUnnamedResourcesAccessed.

        The unnamed accounts that were referenced. The order of this array is arbitrary.  # noqa: E501

        :param accounts: The accounts of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type accounts: list[str]
        """

        self._accounts = accounts

    @property
    def app_locals(self):
        """Gets the app_locals of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The unnamed application local states that were referenced. The order of this array is arbitrary.  # noqa: E501

        :return: The app_locals of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: list[ApplicationLocalReference]
        """
        return self._app_locals

    @app_locals.setter
    def app_locals(self, app_locals):
        """Sets the app_locals of this SimulateUnnamedResourcesAccessed.

        The unnamed application local states that were referenced. The order of this array is arbitrary.  # noqa: E501

        :param app_locals: The app_locals of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type app_locals: list[ApplicationLocalReference]
        """

        self._app_locals = app_locals

    @property
    def apps(self):
        """Gets the apps of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The unnamed applications that were referenced. The order of this array is arbitrary.  # noqa: E501

        :return: The apps of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: list[int]
        """
        return self._apps

    @apps.setter
    def apps(self, apps):
        """Sets the apps of this SimulateUnnamedResourcesAccessed.

        The unnamed applications that were referenced. The order of this array is arbitrary.  # noqa: E501

        :param apps: The apps of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type apps: list[int]
        """

        self._apps = apps

    @property
    def asset_holdings(self):
        """Gets the asset_holdings of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The unnamed asset holdings that were referenced. The order of this array is arbitrary.  # noqa: E501

        :return: The asset_holdings of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: list[AssetHoldingReference]
        """
        return self._asset_holdings

    @asset_holdings.setter
    def asset_holdings(self, asset_holdings):
        """Sets the asset_holdings of this SimulateUnnamedResourcesAccessed.

        The unnamed asset holdings that were referenced. The order of this array is arbitrary.  # noqa: E501

        :param asset_holdings: The asset_holdings of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type asset_holdings: list[AssetHoldingReference]
        """

        self._asset_holdings = asset_holdings

    @property
    def assets(self):
        """Gets the assets of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The unnamed assets that were referenced. The order of this array is arbitrary.  # noqa: E501

        :return: The assets of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: list[int]
        """
        return self._assets

    @assets.setter
    def assets(self, assets):
        """Sets the assets of this SimulateUnnamedResourcesAccessed.

        The unnamed assets that were referenced. The order of this array is arbitrary.  # noqa: E501

        :param assets: The assets of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type assets: list[int]
        """

        self._assets = assets

    @property
    def boxes(self):
        """Gets the boxes of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The unnamed boxes that were referenced. The order of this array is arbitrary.  # noqa: E501

        :return: The boxes of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: list[BoxReference]
        """
        return self._boxes

    @boxes.setter
    def boxes(self, boxes):
        """Sets the boxes of this SimulateUnnamedResourcesAccessed.

        The unnamed boxes that were referenced. The order of this array is arbitrary.  # noqa: E501

        :param boxes: The boxes of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type boxes: list[BoxReference]
        """

        self._boxes = boxes

    @property
    def extra_box_refs(self):
        """Gets the extra_box_refs of this SimulateUnnamedResourcesAccessed.  # noqa: E501

        The number of extra box references used to increase the IO budget. This is in addition to the references defined in the input transaction group and any referenced to unnamed boxes.  # noqa: E501

        :return: The extra_box_refs of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :rtype: int
        """
        return self._extra_box_refs

    @extra_box_refs.setter
    def extra_box_refs(self, extra_box_refs):
        """Sets the extra_box_refs of this SimulateUnnamedResourcesAccessed.

        The number of extra box references used to increase the IO budget. This is in addition to the references defined in the input transaction group and any referenced to unnamed boxes.  # noqa: E501

        :param extra_box_refs: The extra_box_refs of this SimulateUnnamedResourcesAccessed.  # noqa: E501
        :type extra_box_refs: int
        """

        self._extra_box_refs = extra_box_refs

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
        if not isinstance(other, SimulateUnnamedResourcesAccessed):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulateUnnamedResourcesAccessed):
            return True

        return self.dictify() != other.dictify()
