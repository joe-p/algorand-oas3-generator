# coding: utf-8


import pprint


class BoxesResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "application_id": "int",
        "boxes": "list[BoxDescriptor]",
        "next_token": "str",
        "round": "int",
    }

    attribute_map = {
        "application_id": "application-id",
        "boxes": "boxes",
        "next_token": "next-token",
        "round": "round",
    }

    def __init__(
        self, *, application_id=None, boxes=None, next_token=None, round=None
    ):  # noqa: E501
        """BoxesResponse - a model defined in OpenAPI"""  # noqa: E501

        self._application_id = None
        self._boxes = None
        self._next_token = None
        self._round = None

        self.application_id = application_id
        self.boxes = boxes
        if next_token is not None:
            self.next_token = next_token
        if round is not None:
            self.round = round

    @property
    def application_id(self):
        """Gets the application_id of this BoxesResponse.  # noqa: E501

        \\[appidx\\] application index.  # noqa: E501

        :return: The application_id of this BoxesResponse.  # noqa: E501
        :rtype: int
        """
        return self._application_id

    @application_id.setter
    def application_id(self, application_id):
        """Sets the application_id of this BoxesResponse.

        \\[appidx\\] application index.  # noqa: E501

        :param application_id: The application_id of this BoxesResponse.  # noqa: E501
        :type application_id: int
        """

        self._application_id = application_id

    @property
    def boxes(self):
        """Gets the boxes of this BoxesResponse.  # noqa: E501



        :return: The boxes of this BoxesResponse.  # noqa: E501
        :rtype: list[BoxDescriptor]
        """
        return self._boxes

    @boxes.setter
    def boxes(self, boxes):
        """Sets the boxes of this BoxesResponse.



        :param boxes: The boxes of this BoxesResponse.  # noqa: E501
        :type boxes: list[BoxDescriptor]
        """

        self._boxes = boxes

    @property
    def next_token(self):
        """Gets the next_token of this BoxesResponse.  # noqa: E501

        Used for pagination, when making another request provide this token with the next parameter. The next token is the box name to use as the pagination cursor, encoded in the goal app call arg form.  # noqa: E501

        :return: The next_token of this BoxesResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_token

    @next_token.setter
    def next_token(self, next_token):
        """Sets the next_token of this BoxesResponse.

        Used for pagination, when making another request provide this token with the next parameter. The next token is the box name to use as the pagination cursor, encoded in the goal app call arg form.  # noqa: E501

        :param next_token: The next_token of this BoxesResponse.  # noqa: E501
        :type next_token: str
        """

        self._next_token = next_token

    @property
    def round(self):
        """Gets the round of this BoxesResponse.  # noqa: E501

        The round for which this information is relevant.  # noqa: E501

        :return: The round of this BoxesResponse.  # noqa: E501
        :rtype: int
        """
        return self._round

    @round.setter
    def round(self, round):
        """Sets the round of this BoxesResponse.

        The round for which this information is relevant.  # noqa: E501

        :param round: The round of this BoxesResponse.  # noqa: E501
        :type round: int
        """

        self._round = round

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
        if not isinstance(other, BoxesResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, BoxesResponse):
            return True

        return self.dictify() != other.dictify()
