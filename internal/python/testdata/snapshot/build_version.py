# coding: utf-8


import pprint


class BuildVersion(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "branch": "str",
        "build_number": "int",
        "channel": "str",
        "commit_hash": "str",
        "major": "int",
        "minor": "int",
    }

    attribute_map = {
        "branch": "branch",
        "build_number": "build_number",
        "channel": "channel",
        "commit_hash": "commit_hash",
        "major": "major",
        "minor": "minor",
    }

    def __init__(
        self,
        *,
        branch=None,
        build_number=None,
        channel=None,
        commit_hash=None,
        major=None,
        minor=None,
    ):  # noqa: E501
        """BuildVersion - a model defined in OpenAPI"""  # noqa: E501

        self._branch = None
        self._build_number = None
        self._channel = None
        self._commit_hash = None
        self._major = None
        self._minor = None

        self.branch = branch
        self.build_number = build_number
        self.channel = channel
        self.commit_hash = commit_hash
        self.major = major
        self.minor = minor

    @property
    def branch(self):
        """Gets the branch of this BuildVersion.  # noqa: E501



        :return: The branch of this BuildVersion.  # noqa: E501
        :rtype: str
        """
        return self._branch

    @branch.setter
    def branch(self, branch):
        """Sets the branch of this BuildVersion.



        :param branch: The branch of this BuildVersion.  # noqa: E501
        :type branch: str
        """

        self._branch = branch

    @property
    def build_number(self):
        """Gets the build_number of this BuildVersion.  # noqa: E501



        :return: The build_number of this BuildVersion.  # noqa: E501
        :rtype: int
        """
        return self._build_number

    @build_number.setter
    def build_number(self, build_number):
        """Sets the build_number of this BuildVersion.



        :param build_number: The build_number of this BuildVersion.  # noqa: E501
        :type build_number: int
        """

        self._build_number = build_number

    @property
    def channel(self):
        """Gets the channel of this BuildVersion.  # noqa: E501



        :return: The channel of this BuildVersion.  # noqa: E501
        :rtype: str
        """
        return self._channel

    @channel.setter
    def channel(self, channel):
        """Sets the channel of this BuildVersion.



        :param channel: The channel of this BuildVersion.  # noqa: E501
        :type channel: str
        """

        self._channel = channel

    @property
    def commit_hash(self):
        """Gets the commit_hash of this BuildVersion.  # noqa: E501



        :return: The commit_hash of this BuildVersion.  # noqa: E501
        :rtype: str
        """
        return self._commit_hash

    @commit_hash.setter
    def commit_hash(self, commit_hash):
        """Sets the commit_hash of this BuildVersion.



        :param commit_hash: The commit_hash of this BuildVersion.  # noqa: E501
        :type commit_hash: str
        """

        self._commit_hash = commit_hash

    @property
    def major(self):
        """Gets the major of this BuildVersion.  # noqa: E501



        :return: The major of this BuildVersion.  # noqa: E501
        :rtype: int
        """
        return self._major

    @major.setter
    def major(self, major):
        """Sets the major of this BuildVersion.



        :param major: The major of this BuildVersion.  # noqa: E501
        :type major: int
        """

        self._major = major

    @property
    def minor(self):
        """Gets the minor of this BuildVersion.  # noqa: E501



        :return: The minor of this BuildVersion.  # noqa: E501
        :rtype: int
        """
        return self._minor

    @minor.setter
    def minor(self, minor):
        """Sets the minor of this BuildVersion.



        :param minor: The minor of this BuildVersion.  # noqa: E501
        :type minor: int
        """

        self._minor = minor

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
        if not isinstance(other, BuildVersion):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BuildVersion):
            return True

        return self.dictify() != other.dictify()
