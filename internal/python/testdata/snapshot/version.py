# coding: utf-8


import pprint


class Version(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "build": "BuildVersion",
        "genesis_hash_b64": "str",
        "genesis_id": "str",
        "versions": "list[str]",
    }

    attribute_map = {
        "build": "build",
        "genesis_hash_b64": "genesis_hash_b64",
        "genesis_id": "genesis_id",
        "versions": "versions",
    }

    def __init__(
        self,
        *,
        build=None,
        genesis_hash_b64=None,
        genesis_id=None,
        versions=None,
    ):  # noqa: E501
        """Version - a model defined in OpenAPI"""  # noqa: E501

        self._build = None
        self._genesis_hash_b64 = None
        self._genesis_id = None
        self._versions = None

        self.build = build
        self.genesis_hash_b64 = genesis_hash_b64
        self.genesis_id = genesis_id
        self.versions = versions

    @property
    def build(self):
        """Gets the build of this Version.  # noqa: E501



        :return: The build of this Version.  # noqa: E501
        :rtype: BuildVersion
        """
        return self._build

    @build.setter
    def build(self, build):
        """Sets the build of this Version.



        :param build: The build of this Version.  # noqa: E501
        :type build: BuildVersion
        """

        self._build = build

    @property
    def genesis_hash_b64(self):
        """Gets the genesis_hash_b64 of this Version.  # noqa: E501



        :return: The genesis_hash_b64 of this Version.  # noqa: E501
        :rtype: str
        """
        return self._genesis_hash_b64

    @genesis_hash_b64.setter
    def genesis_hash_b64(self, genesis_hash_b64):
        """Sets the genesis_hash_b64 of this Version.



        :param genesis_hash_b64: The genesis_hash_b64 of this Version.  # noqa: E501
        :type genesis_hash_b64: str
        """

        self._genesis_hash_b64 = genesis_hash_b64

    @property
    def genesis_id(self):
        """Gets the genesis_id of this Version.  # noqa: E501



        :return: The genesis_id of this Version.  # noqa: E501
        :rtype: str
        """
        return self._genesis_id

    @genesis_id.setter
    def genesis_id(self, genesis_id):
        """Sets the genesis_id of this Version.



        :param genesis_id: The genesis_id of this Version.  # noqa: E501
        :type genesis_id: str
        """

        self._genesis_id = genesis_id

    @property
    def versions(self):
        """Gets the versions of this Version.  # noqa: E501



        :return: The versions of this Version.  # noqa: E501
        :rtype: list[str]
        """
        return self._versions

    @versions.setter
    def versions(self, versions):
        """Sets the versions of this Version.



        :param versions: The versions of this Version.  # noqa: E501
        :type versions: list[str]
        """

        self._versions = versions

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
        if not isinstance(other, Version):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, Version):
            return True

        return self.dictify() != other.dictify()
