# coding: utf-8


import pprint


class SimulateTransactionGroupResult(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "app_budget_added": "int",
        "app_budget_consumed": "int",
        "failed_at": "list[int]",
        "failure_message": "str",
        "group_fees_paid": "int",
        "group_usage": "int",
        "txn_results": "list[SimulateTransactionResult]",
        "unnamed_resources_accessed": "SimulateUnnamedResourcesAccessed",
    }

    attribute_map = {
        "app_budget_added": "app-budget-added",
        "app_budget_consumed": "app-budget-consumed",
        "failed_at": "failed-at",
        "failure_message": "failure-message",
        "group_fees_paid": "group-fees-paid",
        "group_usage": "group-usage",
        "txn_results": "txn-results",
        "unnamed_resources_accessed": "unnamed-resources-accessed",
    }

    def __init__(
        self,
        *,
        app_budget_added=None,
        app_budget_consumed=None,
        failed_at=None,
        failure_message=None,
        group_fees_paid=None,
        group_usage=None,
        txn_results=None,
        unnamed_resources_accessed=None,
    ):  # noqa: E501
        """SimulateTransactionGroupResult - a model defined in OpenAPI"""  # noqa: E501

        self._app_budget_added = None
        self._app_budget_consumed = None
        self._failed_at = None
        self._failure_message = None
        self._group_fees_paid = None
        self._group_usage = None
        self._txn_results = None
        self._unnamed_resources_accessed = None

        if app_budget_added is not None:
            self.app_budget_added = app_budget_added
        if app_budget_consumed is not None:
            self.app_budget_consumed = app_budget_consumed
        if failed_at is not None:
            self.failed_at = failed_at
        if failure_message is not None:
            self.failure_message = failure_message
        if group_fees_paid is not None:
            self.group_fees_paid = group_fees_paid
        if group_usage is not None:
            self.group_usage = group_usage
        self.txn_results = txn_results
        if unnamed_resources_accessed is not None:
            self.unnamed_resources_accessed = unnamed_resources_accessed

    @property
    def app_budget_added(self):
        """Gets the app_budget_added of this SimulateTransactionGroupResult.  # noqa: E501

        Total budget added during execution of app calls in the transaction group.  # noqa: E501

        :return: The app_budget_added of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: int
        """
        return self._app_budget_added

    @app_budget_added.setter
    def app_budget_added(self, app_budget_added):
        """Sets the app_budget_added of this SimulateTransactionGroupResult.

        Total budget added during execution of app calls in the transaction group.  # noqa: E501

        :param app_budget_added: The app_budget_added of this SimulateTransactionGroupResult.  # noqa: E501
        :type app_budget_added: int
        """

        self._app_budget_added = app_budget_added

    @property
    def app_budget_consumed(self):
        """Gets the app_budget_consumed of this SimulateTransactionGroupResult.  # noqa: E501

        Total budget consumed during execution of app calls in the transaction group.  # noqa: E501

        :return: The app_budget_consumed of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: int
        """
        return self._app_budget_consumed

    @app_budget_consumed.setter
    def app_budget_consumed(self, app_budget_consumed):
        """Sets the app_budget_consumed of this SimulateTransactionGroupResult.

        Total budget consumed during execution of app calls in the transaction group.  # noqa: E501

        :param app_budget_consumed: The app_budget_consumed of this SimulateTransactionGroupResult.  # noqa: E501
        :type app_budget_consumed: int
        """

        self._app_budget_consumed = app_budget_consumed

    @property
    def failed_at(self):
        """Gets the failed_at of this SimulateTransactionGroupResult.  # noqa: E501

        If present, indicates which transaction in this group caused the failure. This array represents the path to the failing transaction. Indexes are zero based, the first element indicates the top-level transaction, and successive elements indicate deeper inner transactions.  # noqa: E501

        :return: The failed_at of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: list[int]
        """
        return self._failed_at

    @failed_at.setter
    def failed_at(self, failed_at):
        """Sets the failed_at of this SimulateTransactionGroupResult.

        If present, indicates which transaction in this group caused the failure. This array represents the path to the failing transaction. Indexes are zero based, the first element indicates the top-level transaction, and successive elements indicate deeper inner transactions.  # noqa: E501

        :param failed_at: The failed_at of this SimulateTransactionGroupResult.  # noqa: E501
        :type failed_at: list[int]
        """

        self._failed_at = failed_at

    @property
    def failure_message(self):
        """Gets the failure_message of this SimulateTransactionGroupResult.  # noqa: E501

        If present, indicates that the transaction group failed and specifies why that happened  # noqa: E501

        :return: The failure_message of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: str
        """
        return self._failure_message

    @failure_message.setter
    def failure_message(self, failure_message):
        """Sets the failure_message of this SimulateTransactionGroupResult.

        If present, indicates that the transaction group failed and specifies why that happened  # noqa: E501

        :param failure_message: The failure_message of this SimulateTransactionGroupResult.  # noqa: E501
        :type failure_message: str
        """

        self._failure_message = failure_message

    @property
    def group_fees_paid(self):
        """Gets the group_fees_paid of this SimulateTransactionGroupResult.  # noqa: E501

        Total fees paid by the transaction group and all of its descendant inner transaction groups.  # noqa: E501

        :return: The group_fees_paid of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: int
        """
        return self._group_fees_paid

    @group_fees_paid.setter
    def group_fees_paid(self, group_fees_paid):
        """Sets the group_fees_paid of this SimulateTransactionGroupResult.

        Total fees paid by the transaction group and all of its descendant inner transaction groups.  # noqa: E501

        :param group_fees_paid: The group_fees_paid of this SimulateTransactionGroupResult.  # noqa: E501
        :type group_fees_paid: int
        """

        self._group_fees_paid = group_fees_paid

    @property
    def group_usage(self):
        """Gets the group_usage of this SimulateTransactionGroupResult.  # noqa: E501

        Fee usage for the transaction group, including all descendant inner transactions, in millionths of a basic transaction fee unit.  # noqa: E501

        :return: The group_usage of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: int
        """
        return self._group_usage

    @group_usage.setter
    def group_usage(self, group_usage):
        """Sets the group_usage of this SimulateTransactionGroupResult.

        Fee usage for the transaction group, including all descendant inner transactions, in millionths of a basic transaction fee unit.  # noqa: E501

        :param group_usage: The group_usage of this SimulateTransactionGroupResult.  # noqa: E501
        :type group_usage: int
        """

        self._group_usage = group_usage

    @property
    def txn_results(self):
        """Gets the txn_results of this SimulateTransactionGroupResult.  # noqa: E501

        Simulation result for individual transactions  # noqa: E501

        :return: The txn_results of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: list[SimulateTransactionResult]
        """
        return self._txn_results

    @txn_results.setter
    def txn_results(self, txn_results):
        """Sets the txn_results of this SimulateTransactionGroupResult.

        Simulation result for individual transactions  # noqa: E501

        :param txn_results: The txn_results of this SimulateTransactionGroupResult.  # noqa: E501
        :type txn_results: list[SimulateTransactionResult]
        """

        self._txn_results = txn_results

    @property
    def unnamed_resources_accessed(self):
        """Gets the unnamed_resources_accessed of this SimulateTransactionGroupResult.  # noqa: E501

        These are resources that were accessed by this group that would normally have caused failure, but were allowed in simulation. Depending on where this object is in the response, the unnamed resources it contains may or may not qualify for group resource sharing. If this is a field in SimulateTransactionGroupResult, the resources do qualify, but if this is a field in SimulateTransactionResult, they do not qualify. In order to make this group valid for actual submission, resources that qualify for group sharing can be made available by any transaction of the group; otherwise, resources must be placed in the same transaction which accessed them.  # noqa: E501

        :return: The unnamed_resources_accessed of this SimulateTransactionGroupResult.  # noqa: E501
        :rtype: SimulateUnnamedResourcesAccessed
        """
        return self._unnamed_resources_accessed

    @unnamed_resources_accessed.setter
    def unnamed_resources_accessed(self, unnamed_resources_accessed):
        """Sets the unnamed_resources_accessed of this SimulateTransactionGroupResult.

        These are resources that were accessed by this group that would normally have caused failure, but were allowed in simulation. Depending on where this object is in the response, the unnamed resources it contains may or may not qualify for group resource sharing. If this is a field in SimulateTransactionGroupResult, the resources do qualify, but if this is a field in SimulateTransactionResult, they do not qualify. In order to make this group valid for actual submission, resources that qualify for group sharing can be made available by any transaction of the group; otherwise, resources must be placed in the same transaction which accessed them.  # noqa: E501

        :param unnamed_resources_accessed: The unnamed_resources_accessed of this SimulateTransactionGroupResult.  # noqa: E501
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
        if not isinstance(other, SimulateTransactionGroupResult):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, SimulateTransactionGroupResult):
            return True

        return self.dictify() != other.dictify()
