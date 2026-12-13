# coding: utf-8


import pprint


class SimulateInitialStates(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {"app_initial_states": "list[ApplicationInitialStates]"}

    attribute_map = {"app_initial_states": "app-initial-states"}

    def __init__(self, *, app_initial_states=None):  # noqa: E501
        """SimulateInitialStates - a model defined in OpenAPI"""  # noqa: E501

        self._app_initial_states = None

        if app_initial_states is not None:
            self.app_initial_states = app_initial_states

    @property
    def app_initial_states(self):
        """Gets the app_initial_states of this SimulateInitialStates.  # noqa: E501

        The initial states of accessed application before simulation. The order of this array is arbitrary.  # noqa: E501

        :return: The app_initial_states of this SimulateInitialStates.  # noqa: E501
        :rtype: list[ApplicationInitialStates]
        """
        return self._app_initial_states

    @app_initial_states.setter
    def app_initial_states(self, app_initial_states):
        """Sets the app_initial_states of this SimulateInitialStates.

        The initial states of accessed application before simulation. The order of this array is arbitrary.  # noqa: E501

        :param app_initial_states: The app_initial_states of this SimulateInitialStates.  # noqa: E501
        :type app_initial_states: list[ApplicationInitialStates]
        """

        self._app_initial_states = app_initial_states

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
        if not isinstance(other, SimulateInitialStates):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulateInitialStates):
            return True

        return self.dictify() != other.dictify()
