# coding: utf-8


import pprint


class BlockHeadersResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "blocks": "list[Block]",
        "current_round": "int",
        "next_token": "str",
    }

    attribute_map = {
        "blocks": "blocks",
        "current_round": "current-round",
        "next_token": "next-token",
    }

    def __init__(
        self, *, blocks=None, current_round=None, next_token=None
    ):  # noqa: E501
        """BlockHeadersResponse - a model defined in OpenAPI"""  # noqa: E501

        self._blocks = None
        self._current_round = None
        self._next_token = None

        self.blocks = blocks
        self.current_round = current_round
        if next_token is not None:
            self.next_token = next_token

    @property
    def blocks(self):
        """Gets the blocks of this BlockHeadersResponse.  # noqa: E501



        :return: The blocks of this BlockHeadersResponse.  # noqa: E501
        :rtype: list[Block]
        """
        return self._blocks

    @blocks.setter
    def blocks(self, blocks):
        """Sets the blocks of this BlockHeadersResponse.



        :param blocks: The blocks of this BlockHeadersResponse.  # noqa: E501
        :type blocks: list[Block]
        """

        self._blocks = blocks

    @property
    def current_round(self):
        """Gets the current_round of this BlockHeadersResponse.  # noqa: E501

        Round at which the results were computed.  # noqa: E501

        :return: The current_round of this BlockHeadersResponse.  # noqa: E501
        :rtype: int
        """
        return self._current_round

    @current_round.setter
    def current_round(self, current_round):
        """Sets the current_round of this BlockHeadersResponse.

        Round at which the results were computed.  # noqa: E501

        :param current_round: The current_round of this BlockHeadersResponse.  # noqa: E501
        :type current_round: int
        """

        self._current_round = current_round

    @property
    def next_token(self):
        """Gets the next_token of this BlockHeadersResponse.  # noqa: E501

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :return: The next_token of this BlockHeadersResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_token

    @next_token.setter
    def next_token(self, next_token):
        """Sets the next_token of this BlockHeadersResponse.

        Used for pagination, when making another request provide this token with the next parameter.  # noqa: E501

        :param next_token: The next_token of this BlockHeadersResponse.  # noqa: E501
        :type next_token: str
        """

        self._next_token = next_token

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
        if not isinstance(other, BlockHeadersResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BlockHeadersResponse):
            return True

        return self.dictify() != other.dictify()
