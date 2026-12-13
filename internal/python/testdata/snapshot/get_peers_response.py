# coding: utf-8


import pprint


class GetPeersResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"peers": "list[PeerStatus]"}

    attribute_map = {"peers": "Peers"}

    def __init__(self, *, peers=None):  # noqa: E501
        """GetPeersResponse - a model defined in OpenAPI"""  # noqa: E501

        self._peers = None

        self.peers = peers

    @property
    def peers(self):
        """Gets the peers of this GetPeersResponse.  # noqa: E501



        :return: The peers of this GetPeersResponse.  # noqa: E501
        :rtype: list[PeerStatus]
        """
        return self._peers

    @peers.setter
    def peers(self, peers):
        """Sets the peers of this GetPeersResponse.



        :param peers: The peers of this GetPeersResponse.  # noqa: E501
        :type peers: list[PeerStatus]
        """

        self._peers = peers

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
        if not isinstance(other, GetPeersResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, GetPeersResponse):
            return True

        return self.dictify() != other.dictify()
