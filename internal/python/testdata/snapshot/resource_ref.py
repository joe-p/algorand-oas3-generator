# coding: utf-8


import pprint


class ResourceRef(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "address": "str",
        "application_id": "int",
        "asset_id": "int",
        "box": "BoxReference",
        "holding": "HoldingRef",
        "local": "LocalsRef",
    }

    attribute_map = {
        "address": "address",
        "application_id": "application-id",
        "asset_id": "asset-id",
        "box": "box",
        "holding": "holding",
        "local": "local",
    }

    def __init__(
        self,
        *,
        address=None,
        application_id=None,
        asset_id=None,
        box=None,
        holding=None,
        local=None,
    ):  # noqa: E501
        """ResourceRef - a model defined in OpenAPI"""  # noqa: E501

        self._address = None
        self._application_id = None
        self._asset_id = None
        self._box = None
        self._holding = None
        self._local = None

        if address is not None:
            self.address = address
        if application_id is not None:
            self.application_id = application_id
        if asset_id is not None:
            self.asset_id = asset_id
        if box is not None:
            self.box = box
        if holding is not None:
            self.holding = holding
        if local is not None:
            self.local = local

    @property
    def address(self):
        """Gets the address of this ResourceRef.  # noqa: E501

        \\[d\\] Account whose balance record is accessible by the executing ApprovalProgram or ClearStateProgram.  # noqa: E501

        :return: The address of this ResourceRef.  # noqa: E501
        :rtype: str
        """
        return self._address

    @address.setter
    def address(self, address):
        """Sets the address of this ResourceRef.

        \\[d\\] Account whose balance record is accessible by the executing ApprovalProgram or ClearStateProgram.  # noqa: E501

        :param address: The address of this ResourceRef.  # noqa: E501
        :type address: str
        """

        self._address = address

    @property
    def application_id(self):
        """Gets the application_id of this ResourceRef.  # noqa: E501

        \\[p\\] Application id whose GlobalState may be read by the executing  ApprovalProgram or ClearStateProgram.  # noqa: E501

        :return: The application_id of this ResourceRef.  # noqa: E501
        :rtype: int
        """
        return self._application_id

    @application_id.setter
    def application_id(self, application_id):
        """Sets the application_id of this ResourceRef.

        \\[p\\] Application id whose GlobalState may be read by the executing  ApprovalProgram or ClearStateProgram.  # noqa: E501

        :param application_id: The application_id of this ResourceRef.  # noqa: E501
        :type application_id: int
        """

        self._application_id = application_id

    @property
    def asset_id(self):
        """Gets the asset_id of this ResourceRef.  # noqa: E501

        \\[s\\] Asset whose AssetParams may be read by the executing  ApprovalProgram or ClearStateProgram.  # noqa: E501

        :return: The asset_id of this ResourceRef.  # noqa: E501
        :rtype: int
        """
        return self._asset_id

    @asset_id.setter
    def asset_id(self, asset_id):
        """Sets the asset_id of this ResourceRef.

        \\[s\\] Asset whose AssetParams may be read by the executing  ApprovalProgram or ClearStateProgram.  # noqa: E501

        :param asset_id: The asset_id of this ResourceRef.  # noqa: E501
        :type asset_id: int
        """

        self._asset_id = asset_id

    @property
    def box(self):
        """Gets the box of this ResourceRef.  # noqa: E501

        BoxReference names a box by its name and the application ID it belongs to.  # noqa: E501

        :return: The box of this ResourceRef.  # noqa: E501
        :rtype: BoxReference
        """
        return self._box

    @box.setter
    def box(self, box):
        """Sets the box of this ResourceRef.

        BoxReference names a box by its name and the application ID it belongs to.  # noqa: E501

        :param box: The box of this ResourceRef.  # noqa: E501
        :type box: BoxReference
        """

        self._box = box

    @property
    def holding(self):
        """Gets the holding of this ResourceRef.  # noqa: E501

        HoldingRef names a holding by referring to an Address and Asset it belongs to.  # noqa: E501

        :return: The holding of this ResourceRef.  # noqa: E501
        :rtype: HoldingRef
        """
        return self._holding

    @holding.setter
    def holding(self, holding):
        """Sets the holding of this ResourceRef.

        HoldingRef names a holding by referring to an Address and Asset it belongs to.  # noqa: E501

        :param holding: The holding of this ResourceRef.  # noqa: E501
        :type holding: HoldingRef
        """

        self._holding = holding

    @property
    def local(self):
        """Gets the local of this ResourceRef.  # noqa: E501

        LocalsRef names a local state by referring to an Address and App it belongs to.  # noqa: E501

        :return: The local of this ResourceRef.  # noqa: E501
        :rtype: LocalsRef
        """
        return self._local

    @local.setter
    def local(self, local):
        """Sets the local of this ResourceRef.

        LocalsRef names a local state by referring to an Address and App it belongs to.  # noqa: E501

        :param local: The local of this ResourceRef.  # noqa: E501
        :type local: LocalsRef
        """

        self._local = local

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
        if not isinstance(other, ResourceRef):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ResourceRef):
            return True

        return self.dictify() != other.dictify()
