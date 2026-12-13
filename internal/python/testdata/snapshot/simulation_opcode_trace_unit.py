# coding: utf-8


import pprint


class SimulationOpcodeTraceUnit(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "pc": "int",
        "scratch_changes": "list[ScratchChange]",
        "spawned_inners": "list[int]",
        "stack_additions": "list[AvmValue]",
        "stack_pop_count": "int",
        "state_changes": "list[ApplicationStateOperation]",
    }

    attribute_map = {
        "pc": "pc",
        "scratch_changes": "scratch-changes",
        "spawned_inners": "spawned-inners",
        "stack_additions": "stack-additions",
        "stack_pop_count": "stack-pop-count",
        "state_changes": "state-changes",
    }

    def __init__(
        self,
        *,
        pc=None,
        scratch_changes=None,
        spawned_inners=None,
        stack_additions=None,
        stack_pop_count=None,
        state_changes=None,
    ):  # noqa: E501
        """SimulationOpcodeTraceUnit - a model defined in OpenAPI"""  # noqa: E501

        self._pc = None
        self._scratch_changes = None
        self._spawned_inners = None
        self._stack_additions = None
        self._stack_pop_count = None
        self._state_changes = None

        self.pc = pc
        if scratch_changes is not None:
            self.scratch_changes = scratch_changes
        if spawned_inners is not None:
            self.spawned_inners = spawned_inners
        if stack_additions is not None:
            self.stack_additions = stack_additions
        if stack_pop_count is not None:
            self.stack_pop_count = stack_pop_count
        if state_changes is not None:
            self.state_changes = state_changes

    @property
    def pc(self):
        """Gets the pc of this SimulationOpcodeTraceUnit.  # noqa: E501

        The program counter of the current opcode being evaluated.  # noqa: E501

        :return: The pc of this SimulationOpcodeTraceUnit.  # noqa: E501
        :rtype: int
        """
        return self._pc

    @pc.setter
    def pc(self, pc):
        """Sets the pc of this SimulationOpcodeTraceUnit.

        The program counter of the current opcode being evaluated.  # noqa: E501

        :param pc: The pc of this SimulationOpcodeTraceUnit.  # noqa: E501
        :type pc: int
        """

        self._pc = pc

    @property
    def scratch_changes(self):
        """Gets the scratch_changes of this SimulationOpcodeTraceUnit.  # noqa: E501

        The writes into scratch slots.  # noqa: E501

        :return: The scratch_changes of this SimulationOpcodeTraceUnit.  # noqa: E501
        :rtype: list[ScratchChange]
        """
        return self._scratch_changes

    @scratch_changes.setter
    def scratch_changes(self, scratch_changes):
        """Sets the scratch_changes of this SimulationOpcodeTraceUnit.

        The writes into scratch slots.  # noqa: E501

        :param scratch_changes: The scratch_changes of this SimulationOpcodeTraceUnit.  # noqa: E501
        :type scratch_changes: list[ScratchChange]
        """

        self._scratch_changes = scratch_changes

    @property
    def spawned_inners(self):
        """Gets the spawned_inners of this SimulationOpcodeTraceUnit.  # noqa: E501

        The indexes of the traces for inner transactions spawned by this opcode, if any.  # noqa: E501

        :return: The spawned_inners of this SimulationOpcodeTraceUnit.  # noqa: E501
        :rtype: list[int]
        """
        return self._spawned_inners

    @spawned_inners.setter
    def spawned_inners(self, spawned_inners):
        """Sets the spawned_inners of this SimulationOpcodeTraceUnit.

        The indexes of the traces for inner transactions spawned by this opcode, if any.  # noqa: E501

        :param spawned_inners: The spawned_inners of this SimulationOpcodeTraceUnit.  # noqa: E501
        :type spawned_inners: list[int]
        """

        self._spawned_inners = spawned_inners

    @property
    def stack_additions(self):
        """Gets the stack_additions of this SimulationOpcodeTraceUnit.  # noqa: E501

        The values added by this opcode to the stack.  # noqa: E501

        :return: The stack_additions of this SimulationOpcodeTraceUnit.  # noqa: E501
        :rtype: list[AvmValue]
        """
        return self._stack_additions

    @stack_additions.setter
    def stack_additions(self, stack_additions):
        """Sets the stack_additions of this SimulationOpcodeTraceUnit.

        The values added by this opcode to the stack.  # noqa: E501

        :param stack_additions: The stack_additions of this SimulationOpcodeTraceUnit.  # noqa: E501
        :type stack_additions: list[AvmValue]
        """

        self._stack_additions = stack_additions

    @property
    def stack_pop_count(self):
        """Gets the stack_pop_count of this SimulationOpcodeTraceUnit.  # noqa: E501

        The number of deleted stack values by this opcode.  # noqa: E501

        :return: The stack_pop_count of this SimulationOpcodeTraceUnit.  # noqa: E501
        :rtype: int
        """
        return self._stack_pop_count

    @stack_pop_count.setter
    def stack_pop_count(self, stack_pop_count):
        """Sets the stack_pop_count of this SimulationOpcodeTraceUnit.

        The number of deleted stack values by this opcode.  # noqa: E501

        :param stack_pop_count: The stack_pop_count of this SimulationOpcodeTraceUnit.  # noqa: E501
        :type stack_pop_count: int
        """

        self._stack_pop_count = stack_pop_count

    @property
    def state_changes(self):
        """Gets the state_changes of this SimulationOpcodeTraceUnit.  # noqa: E501

        The operations against the current application's states.  # noqa: E501

        :return: The state_changes of this SimulationOpcodeTraceUnit.  # noqa: E501
        :rtype: list[ApplicationStateOperation]
        """
        return self._state_changes

    @state_changes.setter
    def state_changes(self, state_changes):
        """Sets the state_changes of this SimulationOpcodeTraceUnit.

        The operations against the current application's states.  # noqa: E501

        :param state_changes: The state_changes of this SimulationOpcodeTraceUnit.  # noqa: E501
        :type state_changes: list[ApplicationStateOperation]
        """

        self._state_changes = state_changes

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
        if not isinstance(other, SimulationOpcodeTraceUnit):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulationOpcodeTraceUnit):
            return True

        return self.dictify() != other.dictify()
