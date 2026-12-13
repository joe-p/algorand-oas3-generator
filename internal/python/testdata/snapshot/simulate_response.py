# coding: utf-8


import pprint


class SimulateResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "eval_overrides": "SimulationEvalOverrides",
        "exec_trace_config": "SimulateTraceConfig",
        "initial_states": "SimulateInitialStates",
        "last_round": "int",
        "txn_groups": "list[SimulateTransactionGroupResult]",
        "version": "int",
    }

    attribute_map = {
        "eval_overrides": "eval-overrides",
        "exec_trace_config": "exec-trace-config",
        "initial_states": "initial-states",
        "last_round": "last-round",
        "txn_groups": "txn-groups",
        "version": "version",
    }

    def __init__(
        self,
        *,
        eval_overrides=None,
        exec_trace_config=None,
        initial_states=None,
        last_round=None,
        txn_groups=None,
        version=None,
    ):  # noqa: E501
        """SimulateResponse - a model defined in OpenAPI"""  # noqa: E501

        self._eval_overrides = None
        self._exec_trace_config = None
        self._initial_states = None
        self._last_round = None
        self._txn_groups = None
        self._version = None

        if eval_overrides is not None:
            self.eval_overrides = eval_overrides
        if exec_trace_config is not None:
            self.exec_trace_config = exec_trace_config
        if initial_states is not None:
            self.initial_states = initial_states
        self.last_round = last_round
        self.txn_groups = txn_groups
        self.version = version

    @property
    def eval_overrides(self):
        """Gets the eval_overrides of this SimulateResponse.  # noqa: E501

        The set of parameters and limits override during simulation. If this set of parameters is present, then evaluation parameters may differ from standard evaluation in certain ways.  # noqa: E501

        :return: The eval_overrides of this SimulateResponse.  # noqa: E501
        :rtype: SimulationEvalOverrides
        """
        return self._eval_overrides

    @eval_overrides.setter
    def eval_overrides(self, eval_overrides):
        """Sets the eval_overrides of this SimulateResponse.

        The set of parameters and limits override during simulation. If this set of parameters is present, then evaluation parameters may differ from standard evaluation in certain ways.  # noqa: E501

        :param eval_overrides: The eval_overrides of this SimulateResponse.  # noqa: E501
        :type eval_overrides: SimulationEvalOverrides
        """

        self._eval_overrides = eval_overrides

    @property
    def exec_trace_config(self):
        """Gets the exec_trace_config of this SimulateResponse.  # noqa: E501

        An object that configures simulation execution trace.  # noqa: E501

        :return: The exec_trace_config of this SimulateResponse.  # noqa: E501
        :rtype: SimulateTraceConfig
        """
        return self._exec_trace_config

    @exec_trace_config.setter
    def exec_trace_config(self, exec_trace_config):
        """Sets the exec_trace_config of this SimulateResponse.

        An object that configures simulation execution trace.  # noqa: E501

        :param exec_trace_config: The exec_trace_config of this SimulateResponse.  # noqa: E501
        :type exec_trace_config: SimulateTraceConfig
        """

        self._exec_trace_config = exec_trace_config

    @property
    def initial_states(self):
        """Gets the initial_states of this SimulateResponse.  # noqa: E501

        Initial states of resources that were accessed during simulation.  # noqa: E501

        :return: The initial_states of this SimulateResponse.  # noqa: E501
        :rtype: SimulateInitialStates
        """
        return self._initial_states

    @initial_states.setter
    def initial_states(self, initial_states):
        """Sets the initial_states of this SimulateResponse.

        Initial states of resources that were accessed during simulation.  # noqa: E501

        :param initial_states: The initial_states of this SimulateResponse.  # noqa: E501
        :type initial_states: SimulateInitialStates
        """

        self._initial_states = initial_states

    @property
    def last_round(self):
        """Gets the last_round of this SimulateResponse.  # noqa: E501

        The round immediately preceding this simulation. State changes through this round were used to run this simulation.  # noqa: E501

        :return: The last_round of this SimulateResponse.  # noqa: E501
        :rtype: int
        """
        return self._last_round

    @last_round.setter
    def last_round(self, last_round):
        """Sets the last_round of this SimulateResponse.

        The round immediately preceding this simulation. State changes through this round were used to run this simulation.  # noqa: E501

        :param last_round: The last_round of this SimulateResponse.  # noqa: E501
        :type last_round: int
        """

        self._last_round = last_round

    @property
    def txn_groups(self):
        """Gets the txn_groups of this SimulateResponse.  # noqa: E501

        A result object for each transaction group that was simulated.  # noqa: E501

        :return: The txn_groups of this SimulateResponse.  # noqa: E501
        :rtype: list[SimulateTransactionGroupResult]
        """
        return self._txn_groups

    @txn_groups.setter
    def txn_groups(self, txn_groups):
        """Sets the txn_groups of this SimulateResponse.

        A result object for each transaction group that was simulated.  # noqa: E501

        :param txn_groups: The txn_groups of this SimulateResponse.  # noqa: E501
        :type txn_groups: list[SimulateTransactionGroupResult]
        """

        self._txn_groups = txn_groups

    @property
    def version(self):
        """Gets the version of this SimulateResponse.  # noqa: E501

        The version of this response object.  # noqa: E501

        :return: The version of this SimulateResponse.  # noqa: E501
        :rtype: int
        """
        return self._version

    @version.setter
    def version(self, version):
        """Sets the version of this SimulateResponse.

        The version of this response object.  # noqa: E501

        :param version: The version of this SimulateResponse.  # noqa: E501
        :type version: int
        """

        self._version = version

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
        if not isinstance(other, SimulateResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulateResponse):
            return True

        return self.dictify() != other.dictify()
