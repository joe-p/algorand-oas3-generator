# coding: utf-8


import pprint


class SimulateTransactionResult(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "app_budget_consumed": "int",
        "exec_trace": "SimulationTransactionExecTrace",
        "fees_paid": "int",
        "fixed_signer": "str",
        "logic_sig_budget_consumed": "int",
        "txn_result": "PendingTransactionResponse",
        "unnamed_resources_accessed": "SimulateUnnamedResourcesAccessed",
    }

    attribute_map = {
        "app_budget_consumed": "app-budget-consumed",
        "exec_trace": "exec-trace",
        "fees_paid": "fees-paid",
        "fixed_signer": "fixed-signer",
        "logic_sig_budget_consumed": "logic-sig-budget-consumed",
        "txn_result": "txn-result",
        "unnamed_resources_accessed": "unnamed-resources-accessed",
    }

    def __init__(
        self,
        *,
        app_budget_consumed=None,
        exec_trace=None,
        fees_paid=None,
        fixed_signer=None,
        logic_sig_budget_consumed=None,
        txn_result=None,
        unnamed_resources_accessed=None,
    ):  # noqa: E501
        """SimulateTransactionResult - a model defined in OpenAPI"""  # noqa: E501

        self._app_budget_consumed = None
        self._exec_trace = None
        self._fees_paid = None
        self._fixed_signer = None
        self._logic_sig_budget_consumed = None
        self._txn_result = None
        self._unnamed_resources_accessed = None

        if app_budget_consumed is not None:
            self.app_budget_consumed = app_budget_consumed
        if exec_trace is not None:
            self.exec_trace = exec_trace
        if fees_paid is not None:
            self.fees_paid = fees_paid
        if fixed_signer is not None:
            self.fixed_signer = fixed_signer
        if logic_sig_budget_consumed is not None:
            self.logic_sig_budget_consumed = logic_sig_budget_consumed
        self.txn_result = txn_result
        if unnamed_resources_accessed is not None:
            self.unnamed_resources_accessed = unnamed_resources_accessed

    @property
    def app_budget_consumed(self):
        """Gets the app_budget_consumed of this SimulateTransactionResult.  # noqa: E501

        Budget used during execution of an app call transaction. This value includes budged used by inner app calls spawned by this transaction.  # noqa: E501

        :return: The app_budget_consumed of this SimulateTransactionResult.  # noqa: E501
        :rtype: int
        """
        return self._app_budget_consumed

    @app_budget_consumed.setter
    def app_budget_consumed(self, app_budget_consumed):
        """Sets the app_budget_consumed of this SimulateTransactionResult.

        Budget used during execution of an app call transaction. This value includes budged used by inner app calls spawned by this transaction.  # noqa: E501

        :param app_budget_consumed: The app_budget_consumed of this SimulateTransactionResult.  # noqa: E501
        :type app_budget_consumed: int
        """

        self._app_budget_consumed = app_budget_consumed

    @property
    def exec_trace(self):
        """Gets the exec_trace of this SimulateTransactionResult.  # noqa: E501

        The execution trace of calling an app or a logic sig, containing the inner app call trace in a recursive way.  # noqa: E501

        :return: The exec_trace of this SimulateTransactionResult.  # noqa: E501
        :rtype: SimulationTransactionExecTrace
        """
        return self._exec_trace

    @exec_trace.setter
    def exec_trace(self, exec_trace):
        """Sets the exec_trace of this SimulateTransactionResult.

        The execution trace of calling an app or a logic sig, containing the inner app call trace in a recursive way.  # noqa: E501

        :param exec_trace: The exec_trace of this SimulateTransactionResult.  # noqa: E501
        :type exec_trace: SimulationTransactionExecTrace
        """

        self._exec_trace = exec_trace

    @property
    def fees_paid(self):
        """Gets the fees_paid of this SimulateTransactionResult.  # noqa: E501

        Total fees paid by this transaction and all of its descendant inner transactions.  # noqa: E501

        :return: The fees_paid of this SimulateTransactionResult.  # noqa: E501
        :rtype: int
        """
        return self._fees_paid

    @fees_paid.setter
    def fees_paid(self, fees_paid):
        """Sets the fees_paid of this SimulateTransactionResult.

        Total fees paid by this transaction and all of its descendant inner transactions.  # noqa: E501

        :param fees_paid: The fees_paid of this SimulateTransactionResult.  # noqa: E501
        :type fees_paid: int
        """

        self._fees_paid = fees_paid

    @property
    def fixed_signer(self):
        """Gets the fixed_signer of this SimulateTransactionResult.  # noqa: E501

        The account that needed to sign this transaction when no signature was provided and the provided signer was incorrect.  # noqa: E501

        :return: The fixed_signer of this SimulateTransactionResult.  # noqa: E501
        :rtype: str
        """
        return self._fixed_signer

    @fixed_signer.setter
    def fixed_signer(self, fixed_signer):
        """Sets the fixed_signer of this SimulateTransactionResult.

        The account that needed to sign this transaction when no signature was provided and the provided signer was incorrect.  # noqa: E501

        :param fixed_signer: The fixed_signer of this SimulateTransactionResult.  # noqa: E501
        :type fixed_signer: str
        """

        self._fixed_signer = fixed_signer

    @property
    def logic_sig_budget_consumed(self):
        """Gets the logic_sig_budget_consumed of this SimulateTransactionResult.  # noqa: E501

        Budget used during execution of a logic sig transaction.  # noqa: E501

        :return: The logic_sig_budget_consumed of this SimulateTransactionResult.  # noqa: E501
        :rtype: int
        """
        return self._logic_sig_budget_consumed

    @logic_sig_budget_consumed.setter
    def logic_sig_budget_consumed(self, logic_sig_budget_consumed):
        """Sets the logic_sig_budget_consumed of this SimulateTransactionResult.

        Budget used during execution of a logic sig transaction.  # noqa: E501

        :param logic_sig_budget_consumed: The logic_sig_budget_consumed of this SimulateTransactionResult.  # noqa: E501
        :type logic_sig_budget_consumed: int
        """

        self._logic_sig_budget_consumed = logic_sig_budget_consumed

    @property
    def txn_result(self):
        """Gets the txn_result of this SimulateTransactionResult.  # noqa: E501

        Details about a pending transaction. If the transaction was recently confirmed, includes confirmation details like the round and reward details.  # noqa: E501

        :return: The txn_result of this SimulateTransactionResult.  # noqa: E501
        :rtype: PendingTransactionResponse
        """
        return self._txn_result

    @txn_result.setter
    def txn_result(self, txn_result):
        """Sets the txn_result of this SimulateTransactionResult.

        Details about a pending transaction. If the transaction was recently confirmed, includes confirmation details like the round and reward details.  # noqa: E501

        :param txn_result: The txn_result of this SimulateTransactionResult.  # noqa: E501
        :type txn_result: PendingTransactionResponse
        """

        self._txn_result = txn_result

    @property
    def unnamed_resources_accessed(self):
        """Gets the unnamed_resources_accessed of this SimulateTransactionResult.  # noqa: E501

        These are resources that were accessed by this group that would normally have caused failure, but were allowed in simulation. Depending on where this object is in the response, the unnamed resources it contains may or may not qualify for group resource sharing. If this is a field in SimulateTransactionGroupResult, the resources do qualify, but if this is a field in SimulateTransactionResult, they do not qualify. In order to make this group valid for actual submission, resources that qualify for group sharing can be made available by any transaction of the group; otherwise, resources must be placed in the same transaction which accessed them.  # noqa: E501

        :return: The unnamed_resources_accessed of this SimulateTransactionResult.  # noqa: E501
        :rtype: SimulateUnnamedResourcesAccessed
        """
        return self._unnamed_resources_accessed

    @unnamed_resources_accessed.setter
    def unnamed_resources_accessed(self, unnamed_resources_accessed):
        """Sets the unnamed_resources_accessed of this SimulateTransactionResult.

        These are resources that were accessed by this group that would normally have caused failure, but were allowed in simulation. Depending on where this object is in the response, the unnamed resources it contains may or may not qualify for group resource sharing. If this is a field in SimulateTransactionGroupResult, the resources do qualify, but if this is a field in SimulateTransactionResult, they do not qualify. In order to make this group valid for actual submission, resources that qualify for group sharing can be made available by any transaction of the group; otherwise, resources must be placed in the same transaction which accessed them.  # noqa: E501

        :param unnamed_resources_accessed: The unnamed_resources_accessed of this SimulateTransactionResult.  # noqa: E501
        :type unnamed_resources_accessed: SimulateUnnamedResourcesAccessed
        """

        self._unnamed_resources_accessed = unnamed_resources_accessed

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
        if not isinstance(other, SimulateTransactionResult):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulateTransactionResult):
            return True

        return self.dictify() != other.dictify()
