# coding: utf-8


import pprint


class SimulationTransactionExecTrace(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "approval_program_hash": "str",
        "approval_program_trace": "list[SimulationOpcodeTraceUnit]",
        "clear_state_program_hash": "str",
        "clear_state_program_trace": "list[SimulationOpcodeTraceUnit]",
        "clear_state_rollback": "bool",
        "clear_state_rollback_error": "str",
        "inner_trace": "list[SimulationTransactionExecTrace]",
        "logic_sig_hash": "str",
        "logic_sig_trace": "list[SimulationOpcodeTraceUnit]",
    }

    attribute_map = {
        "approval_program_hash": "approval-program-hash",
        "approval_program_trace": "approval-program-trace",
        "clear_state_program_hash": "clear-state-program-hash",
        "clear_state_program_trace": "clear-state-program-trace",
        "clear_state_rollback": "clear-state-rollback",
        "clear_state_rollback_error": "clear-state-rollback-error",
        "inner_trace": "inner-trace",
        "logic_sig_hash": "logic-sig-hash",
        "logic_sig_trace": "logic-sig-trace",
    }

    def __init__(
        self,
        *,
        approval_program_hash=None,
        approval_program_trace=None,
        clear_state_program_hash=None,
        clear_state_program_trace=None,
        clear_state_rollback=None,
        clear_state_rollback_error=None,
        inner_trace=None,
        logic_sig_hash=None,
        logic_sig_trace=None,
    ):  # noqa: E501
        """SimulationTransactionExecTrace - a model defined in OpenAPI"""  # noqa: E501

        self._approval_program_hash = None
        self._approval_program_trace = None
        self._clear_state_program_hash = None
        self._clear_state_program_trace = None
        self._clear_state_rollback = None
        self._clear_state_rollback_error = None
        self._inner_trace = None
        self._logic_sig_hash = None
        self._logic_sig_trace = None

        if approval_program_hash is not None:
            self.approval_program_hash = approval_program_hash
        if approval_program_trace is not None:
            self.approval_program_trace = approval_program_trace
        if clear_state_program_hash is not None:
            self.clear_state_program_hash = clear_state_program_hash
        if clear_state_program_trace is not None:
            self.clear_state_program_trace = clear_state_program_trace
        if clear_state_rollback is not None:
            self.clear_state_rollback = clear_state_rollback
        if clear_state_rollback_error is not None:
            self.clear_state_rollback_error = clear_state_rollback_error
        if inner_trace is not None:
            self.inner_trace = inner_trace
        if logic_sig_hash is not None:
            self.logic_sig_hash = logic_sig_hash
        if logic_sig_trace is not None:
            self.logic_sig_trace = logic_sig_trace

    @property
    def approval_program_hash(self):
        """Gets the approval_program_hash of this SimulationTransactionExecTrace.  # noqa: E501

        SHA512_256 hash digest of the approval program executed in transaction.  # noqa: E501

        :return: The approval_program_hash of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: str
        """
        return self._approval_program_hash

    @approval_program_hash.setter
    def approval_program_hash(self, approval_program_hash):
        """Sets the approval_program_hash of this SimulationTransactionExecTrace.

        SHA512_256 hash digest of the approval program executed in transaction.  # noqa: E501

        :param approval_program_hash: The approval_program_hash of this SimulationTransactionExecTrace.  # noqa: E501
        :type approval_program_hash: str
        """

        self._approval_program_hash = approval_program_hash

    @property
    def approval_program_trace(self):
        """Gets the approval_program_trace of this SimulationTransactionExecTrace.  # noqa: E501

        Program trace that contains a trace of opcode effects in an approval program.  # noqa: E501

        :return: The approval_program_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: list[SimulationOpcodeTraceUnit]
        """
        return self._approval_program_trace

    @approval_program_trace.setter
    def approval_program_trace(self, approval_program_trace):
        """Sets the approval_program_trace of this SimulationTransactionExecTrace.

        Program trace that contains a trace of opcode effects in an approval program.  # noqa: E501

        :param approval_program_trace: The approval_program_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :type approval_program_trace: list[SimulationOpcodeTraceUnit]
        """

        self._approval_program_trace = approval_program_trace

    @property
    def clear_state_program_hash(self):
        """Gets the clear_state_program_hash of this SimulationTransactionExecTrace.  # noqa: E501

        SHA512_256 hash digest of the clear state program executed in transaction.  # noqa: E501

        :return: The clear_state_program_hash of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: str
        """
        return self._clear_state_program_hash

    @clear_state_program_hash.setter
    def clear_state_program_hash(self, clear_state_program_hash):
        """Sets the clear_state_program_hash of this SimulationTransactionExecTrace.

        SHA512_256 hash digest of the clear state program executed in transaction.  # noqa: E501

        :param clear_state_program_hash: The clear_state_program_hash of this SimulationTransactionExecTrace.  # noqa: E501
        :type clear_state_program_hash: str
        """

        self._clear_state_program_hash = clear_state_program_hash

    @property
    def clear_state_program_trace(self):
        """Gets the clear_state_program_trace of this SimulationTransactionExecTrace.  # noqa: E501

        Program trace that contains a trace of opcode effects in a clear state program.  # noqa: E501

        :return: The clear_state_program_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: list[SimulationOpcodeTraceUnit]
        """
        return self._clear_state_program_trace

    @clear_state_program_trace.setter
    def clear_state_program_trace(self, clear_state_program_trace):
        """Sets the clear_state_program_trace of this SimulationTransactionExecTrace.

        Program trace that contains a trace of opcode effects in a clear state program.  # noqa: E501

        :param clear_state_program_trace: The clear_state_program_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :type clear_state_program_trace: list[SimulationOpcodeTraceUnit]
        """

        self._clear_state_program_trace = clear_state_program_trace

    @property
    def clear_state_rollback(self):
        """Gets the clear_state_rollback of this SimulationTransactionExecTrace.  # noqa: E501

        If true, indicates that the clear state program failed and any persistent state changes it produced should be reverted once the program exits.  # noqa: E501

        :return: The clear_state_rollback of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: bool
        """
        return self._clear_state_rollback

    @clear_state_rollback.setter
    def clear_state_rollback(self, clear_state_rollback):
        """Sets the clear_state_rollback of this SimulationTransactionExecTrace.

        If true, indicates that the clear state program failed and any persistent state changes it produced should be reverted once the program exits.  # noqa: E501

        :param clear_state_rollback: The clear_state_rollback of this SimulationTransactionExecTrace.  # noqa: E501
        :type clear_state_rollback: bool
        """

        self._clear_state_rollback = clear_state_rollback

    @property
    def clear_state_rollback_error(self):
        """Gets the clear_state_rollback_error of this SimulationTransactionExecTrace.  # noqa: E501

        The error message explaining why the clear state program failed. This field will only be populated if clear-state-rollback is true and the failure was due to an execution error.  # noqa: E501

        :return: The clear_state_rollback_error of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: str
        """
        return self._clear_state_rollback_error

    @clear_state_rollback_error.setter
    def clear_state_rollback_error(self, clear_state_rollback_error):
        """Sets the clear_state_rollback_error of this SimulationTransactionExecTrace.

        The error message explaining why the clear state program failed. This field will only be populated if clear-state-rollback is true and the failure was due to an execution error.  # noqa: E501

        :param clear_state_rollback_error: The clear_state_rollback_error of this SimulationTransactionExecTrace.  # noqa: E501
        :type clear_state_rollback_error: str
        """

        self._clear_state_rollback_error = clear_state_rollback_error

    @property
    def inner_trace(self):
        """Gets the inner_trace of this SimulationTransactionExecTrace.  # noqa: E501

        An array of SimulationTransactionExecTrace representing the execution trace of any inner transactions executed.  # noqa: E501

        :return: The inner_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: list[SimulationTransactionExecTrace]
        """
        return self._inner_trace

    @inner_trace.setter
    def inner_trace(self, inner_trace):
        """Sets the inner_trace of this SimulationTransactionExecTrace.

        An array of SimulationTransactionExecTrace representing the execution trace of any inner transactions executed.  # noqa: E501

        :param inner_trace: The inner_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :type inner_trace: list[SimulationTransactionExecTrace]
        """

        self._inner_trace = inner_trace

    @property
    def logic_sig_hash(self):
        """Gets the logic_sig_hash of this SimulationTransactionExecTrace.  # noqa: E501

        SHA512_256 hash digest of the logic sig executed in transaction.  # noqa: E501

        :return: The logic_sig_hash of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: str
        """
        return self._logic_sig_hash

    @logic_sig_hash.setter
    def logic_sig_hash(self, logic_sig_hash):
        """Sets the logic_sig_hash of this SimulationTransactionExecTrace.

        SHA512_256 hash digest of the logic sig executed in transaction.  # noqa: E501

        :param logic_sig_hash: The logic_sig_hash of this SimulationTransactionExecTrace.  # noqa: E501
        :type logic_sig_hash: str
        """

        self._logic_sig_hash = logic_sig_hash

    @property
    def logic_sig_trace(self):
        """Gets the logic_sig_trace of this SimulationTransactionExecTrace.  # noqa: E501

        Program trace that contains a trace of opcode effects in a logic sig.  # noqa: E501

        :return: The logic_sig_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :rtype: list[SimulationOpcodeTraceUnit]
        """
        return self._logic_sig_trace

    @logic_sig_trace.setter
    def logic_sig_trace(self, logic_sig_trace):
        """Sets the logic_sig_trace of this SimulationTransactionExecTrace.

        Program trace that contains a trace of opcode effects in a logic sig.  # noqa: E501

        :param logic_sig_trace: The logic_sig_trace of this SimulationTransactionExecTrace.  # noqa: E501
        :type logic_sig_trace: list[SimulationOpcodeTraceUnit]
        """

        self._logic_sig_trace = logic_sig_trace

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
        if not isinstance(other, SimulationTransactionExecTrace):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulationTransactionExecTrace):
            return True

        return self.dictify() != other.dictify()
