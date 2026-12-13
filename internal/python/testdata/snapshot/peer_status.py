# coding: utf-8


import pprint


class PeerStatus(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "connection_type": "str",
        "network_address": "str",
        "network_type": "str",
    }

    attribute_map = {
        "connection_type": "connection-type",
        "network_address": "network-address",
        "network_type": "network-type",
    }

    def __init__(
        self, *, connection_type=None, network_address=None, network_type=None
    ):  # noqa: E501
        """PeerStatus - a model defined in OpenAPI"""  # noqa: E501

        self._connection_type = None
        self._network_address = None
        self._network_type = None

        if connection_type is not None:
            self.connection_type = connection_type
        self.network_address = network_address
        if network_type is not None:
            self.network_type = network_type

    @property
    def connection_type(self):
        """Gets the connection_type of this PeerStatus.  # noqa: E501

        Connection type  # noqa: E501

        :return: The connection_type of this PeerStatus.  # noqa: E501
        :rtype: str
        """
        return self._connection_type

    @connection_type.setter
    def connection_type(self, connection_type):
        """Sets the connection_type of this PeerStatus.

        Connection type  # noqa: E501

        :param connection_type: The connection_type of this PeerStatus.  # noqa: E501
        :type connection_type: str
        """
        allowed_values = ["inbound", "outbound"]  # noqa: E501
        if connection_type not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `connection_type` ({0}), must be one of {1}".format(  # noqa: E501
                    connection_type, allowed_values
                )
            )

        self._connection_type = connection_type

    @property
    def network_address(self):
        """Gets the network_address of this PeerStatus.  # noqa: E501

        Network address of the peer  # noqa: E501

        :return: The network_address of this PeerStatus.  # noqa: E501
        :rtype: str
        """
        return self._network_address

    @network_address.setter
    def network_address(self, network_address):
        """Sets the network_address of this PeerStatus.

        Network address of the peer  # noqa: E501

        :param network_address: The network_address of this PeerStatus.  # noqa: E501
        :type network_address: str
        """

        self._network_address = network_address

    @property
    def network_type(self):
        """Gets the network_type of this PeerStatus.  # noqa: E501

        Network type  # noqa: E501

        :return: The network_type of this PeerStatus.  # noqa: E501
        :rtype: str
        """
        return self._network_type

    @network_type.setter
    def network_type(self, network_type):
        """Sets the network_type of this PeerStatus.

        Network type  # noqa: E501

        :param network_type: The network_type of this PeerStatus.  # noqa: E501
        :type network_type: str
        """
        allowed_values = ["p2p", "ws"]  # noqa: E501
        if network_type not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `network_type` ({0}), must be one of {1}".format(  # noqa: E501
                    network_type, allowed_values
                )
            )

        self._network_type = network_type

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
        if not isinstance(other, PeerStatus):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, PeerStatus):
            return True

        return self.dictify() != other.dictify()
