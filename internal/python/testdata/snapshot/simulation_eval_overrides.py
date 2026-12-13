# coding: utf-8


import pprint


class SimulationEvalOverrides(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "allow_empty_signatures": "bool",
        "allow_unnamed_resources": "bool",
        "extra_opcode_budget": "int",
        "fix_signers": "bool",
        "max_log_calls": "int",
        "max_log_size": "int",
    }

    attribute_map = {
        "allow_empty_signatures": "allow-empty-signatures",
        "allow_unnamed_resources": "allow-unnamed-resources",
        "extra_opcode_budget": "extra-opcode-budget",
        "fix_signers": "fix-signers",
        "max_log_calls": "max-log-calls",
        "max_log_size": "max-log-size",
    }

    def __init__(
        self,
        *,
        allow_empty_signatures=None,
        allow_unnamed_resources=None,
        extra_opcode_budget=None,
        fix_signers=None,
        max_log_calls=None,
        max_log_size=None,
    ):  # noqa: E501
        """SimulationEvalOverrides - a model defined in OpenAPI"""  # noqa: E501

        self._allow_empty_signatures = None
        self._allow_unnamed_resources = None
        self._extra_opcode_budget = None
        self._fix_signers = None
        self._max_log_calls = None
        self._max_log_size = None

        if allow_empty_signatures is not None:
            self.allow_empty_signatures = allow_empty_signatures
        if allow_unnamed_resources is not None:
            self.allow_unnamed_resources = allow_unnamed_resources
        if extra_opcode_budget is not None:
            self.extra_opcode_budget = extra_opcode_budget
        if fix_signers is not None:
            self.fix_signers = fix_signers
        if max_log_calls is not None:
            self.max_log_calls = max_log_calls
        if max_log_size is not None:
            self.max_log_size = max_log_size

    @property
    def allow_empty_signatures(self):
        """Gets the allow_empty_signatures of this SimulationEvalOverrides.  # noqa: E501

        If true, transactions without signatures are allowed and simulated as if they were properly signed.  # noqa: E501

        :return: The allow_empty_signatures of this SimulationEvalOverrides.  # noqa: E501
        :rtype: bool
        """
        return self._allow_empty_signatures

    @allow_empty_signatures.setter
    def allow_empty_signatures(self, allow_empty_signatures):
        """Sets the allow_empty_signatures of this SimulationEvalOverrides.

        If true, transactions without signatures are allowed and simulated as if they were properly signed.  # noqa: E501

        :param allow_empty_signatures: The allow_empty_signatures of this SimulationEvalOverrides.  # noqa: E501
        :type allow_empty_signatures: bool
        """

        self._allow_empty_signatures = allow_empty_signatures

    @property
    def allow_unnamed_resources(self):
        """Gets the allow_unnamed_resources of this SimulationEvalOverrides.  # noqa: E501

        If true, allows access to unnamed resources during simulation.  # noqa: E501

        :return: The allow_unnamed_resources of this SimulationEvalOverrides.  # noqa: E501
        :rtype: bool
        """
        return self._allow_unnamed_resources

    @allow_unnamed_resources.setter
    def allow_unnamed_resources(self, allow_unnamed_resources):
        """Sets the allow_unnamed_resources of this SimulationEvalOverrides.

        If true, allows access to unnamed resources during simulation.  # noqa: E501

        :param allow_unnamed_resources: The allow_unnamed_resources of this SimulationEvalOverrides.  # noqa: E501
        :type allow_unnamed_resources: bool
        """

        self._allow_unnamed_resources = allow_unnamed_resources

    @property
    def extra_opcode_budget(self):
        """Gets the extra_opcode_budget of this SimulationEvalOverrides.  # noqa: E501

        The extra opcode budget added to each transaction group during simulation  # noqa: E501

        :return: The extra_opcode_budget of this SimulationEvalOverrides.  # noqa: E501
        :rtype: int
        """
        return self._extra_opcode_budget

    @extra_opcode_budget.setter
    def extra_opcode_budget(self, extra_opcode_budget):
        """Sets the extra_opcode_budget of this SimulationEvalOverrides.

        The extra opcode budget added to each transaction group during simulation  # noqa: E501

        :param extra_opcode_budget: The extra_opcode_budget of this SimulationEvalOverrides.  # noqa: E501
        :type extra_opcode_budget: int
        """

        self._extra_opcode_budget = extra_opcode_budget

    @property
    def fix_signers(self):
        """Gets the fix_signers of this SimulationEvalOverrides.  # noqa: E501

        If true, signers for transactions that are missing signatures will be fixed during evaluation.  # noqa: E501

        :return: The fix_signers of this SimulationEvalOverrides.  # noqa: E501
        :rtype: bool
        """
        return self._fix_signers

    @fix_signers.setter
    def fix_signers(self, fix_signers):
        """Sets the fix_signers of this SimulationEvalOverrides.

        If true, signers for transactions that are missing signatures will be fixed during evaluation.  # noqa: E501

        :param fix_signers: The fix_signers of this SimulationEvalOverrides.  # noqa: E501
        :type fix_signers: bool
        """

        self._fix_signers = fix_signers

    @property
    def max_log_calls(self):
        """Gets the max_log_calls of this SimulationEvalOverrides.  # noqa: E501

        The maximum log calls one can make during simulation  # noqa: E501

        :return: The max_log_calls of this SimulationEvalOverrides.  # noqa: E501
        :rtype: int
        """
        return self._max_log_calls

    @max_log_calls.setter
    def max_log_calls(self, max_log_calls):
        """Sets the max_log_calls of this SimulationEvalOverrides.

        The maximum log calls one can make during simulation  # noqa: E501

        :param max_log_calls: The max_log_calls of this SimulationEvalOverrides.  # noqa: E501
        :type max_log_calls: int
        """

        self._max_log_calls = max_log_calls

    @property
    def max_log_size(self):
        """Gets the max_log_size of this SimulationEvalOverrides.  # noqa: E501

        The maximum byte number to log during simulation  # noqa: E501

        :return: The max_log_size of this SimulationEvalOverrides.  # noqa: E501
        :rtype: int
        """
        return self._max_log_size

    @max_log_size.setter
    def max_log_size(self, max_log_size):
        """Sets the max_log_size of this SimulationEvalOverrides.

        The maximum byte number to log during simulation  # noqa: E501

        :param max_log_size: The max_log_size of this SimulationEvalOverrides.  # noqa: E501
        :type max_log_size: int
        """

        self._max_log_size = max_log_size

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
        if not isinstance(other, SimulationEvalOverrides):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulationEvalOverrides):
            return True

        return self.dictify() != other.dictify()
