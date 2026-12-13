# coding: utf-8


import pprint


class Genesis(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "alloc": "list[GenesisAllocation]",
        "comment": "str",
        "devmode": "bool",
        "fees": "str",
        "id": "str",
        "network": "str",
        "proto": "str",
        "rwd": "str",
        "timestamp": "int",
    }

    attribute_map = {
        "alloc": "alloc",
        "comment": "comment",
        "devmode": "devmode",
        "fees": "fees",
        "id": "id",
        "network": "network",
        "proto": "proto",
        "rwd": "rwd",
        "timestamp": "timestamp",
    }

    def __init__(
        self,
        *,
        alloc=None,
        comment=None,
        devmode=None,
        fees=None,
        id=None,
        network=None,
        proto=None,
        rwd=None,
        timestamp=None,
    ):  # noqa: E501
        """Genesis - a model defined in OpenAPI"""  # noqa: E501

        self._alloc = None
        self._comment = None
        self._devmode = None
        self._fees = None
        self._id = None
        self._network = None
        self._proto = None
        self._rwd = None
        self._timestamp = None

        self.alloc = alloc
        if comment is not None:
            self.comment = comment
        if devmode is not None:
            self.devmode = devmode
        self.fees = fees
        self.id = id
        self.network = network
        self.proto = proto
        self.rwd = rwd
        self.timestamp = timestamp

    @property
    def alloc(self):
        """Gets the alloc of this Genesis.  # noqa: E501



        :return: The alloc of this Genesis.  # noqa: E501
        :rtype: list[GenesisAllocation]
        """
        return self._alloc

    @alloc.setter
    def alloc(self, alloc):
        """Sets the alloc of this Genesis.



        :param alloc: The alloc of this Genesis.  # noqa: E501
        :type alloc: list[GenesisAllocation]
        """

        self._alloc = alloc

    @property
    def comment(self):
        """Gets the comment of this Genesis.  # noqa: E501



        :return: The comment of this Genesis.  # noqa: E501
        :rtype: str
        """
        return self._comment

    @comment.setter
    def comment(self, comment):
        """Sets the comment of this Genesis.



        :param comment: The comment of this Genesis.  # noqa: E501
        :type comment: str
        """

        self._comment = comment

    @property
    def devmode(self):
        """Gets the devmode of this Genesis.  # noqa: E501



        :return: The devmode of this Genesis.  # noqa: E501
        :rtype: bool
        """
        return self._devmode

    @devmode.setter
    def devmode(self, devmode):
        """Sets the devmode of this Genesis.



        :param devmode: The devmode of this Genesis.  # noqa: E501
        :type devmode: bool
        """

        self._devmode = devmode

    @property
    def fees(self):
        """Gets the fees of this Genesis.  # noqa: E501



        :return: The fees of this Genesis.  # noqa: E501
        :rtype: str
        """
        return self._fees

    @fees.setter
    def fees(self, fees):
        """Sets the fees of this Genesis.



        :param fees: The fees of this Genesis.  # noqa: E501
        :type fees: str
        """

        self._fees = fees

    @property
    def id(self):
        """Gets the id of this Genesis.  # noqa: E501



        :return: The id of this Genesis.  # noqa: E501
        :rtype: str
        """
        return self._id

    @id.setter
    def id(self, id):
        """Sets the id of this Genesis.



        :param id: The id of this Genesis.  # noqa: E501
        :type id: str
        """

        self._id = id

    @property
    def network(self):
        """Gets the network of this Genesis.  # noqa: E501



        :return: The network of this Genesis.  # noqa: E501
        :rtype: str
        """
        return self._network

    @network.setter
    def network(self, network):
        """Sets the network of this Genesis.



        :param network: The network of this Genesis.  # noqa: E501
        :type network: str
        """

        self._network = network

    @property
    def proto(self):
        """Gets the proto of this Genesis.  # noqa: E501



        :return: The proto of this Genesis.  # noqa: E501
        :rtype: str
        """
        return self._proto

    @proto.setter
    def proto(self, proto):
        """Sets the proto of this Genesis.



        :param proto: The proto of this Genesis.  # noqa: E501
        :type proto: str
        """

        self._proto = proto

    @property
    def rwd(self):
        """Gets the rwd of this Genesis.  # noqa: E501



        :return: The rwd of this Genesis.  # noqa: E501
        :rtype: str
        """
        return self._rwd

    @rwd.setter
    def rwd(self, rwd):
        """Sets the rwd of this Genesis.



        :param rwd: The rwd of this Genesis.  # noqa: E501
        :type rwd: str
        """

        self._rwd = rwd

    @property
    def timestamp(self):
        """Gets the timestamp of this Genesis.  # noqa: E501



        :return: The timestamp of this Genesis.  # noqa: E501
        :rtype: int
        """
        return self._timestamp

    @timestamp.setter
    def timestamp(self, timestamp):
        """Sets the timestamp of this Genesis.



        :param timestamp: The timestamp of this Genesis.  # noqa: E501
        :type timestamp: int
        """

        self._timestamp = timestamp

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
        if not isinstance(other, Genesis):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Genesis):
            return True

        return self.dictify() != other.dictify()
