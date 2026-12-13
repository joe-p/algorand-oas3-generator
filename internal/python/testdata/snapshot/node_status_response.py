# coding: utf-8


import pprint


class NodeStatusResponse(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "catchpoint": "str",
        "catchpoint_acquired_blocks": "int",
        "catchpoint_processed_accounts": "int",
        "catchpoint_processed_kvs": "int",
        "catchpoint_total_accounts": "int",
        "catchpoint_total_blocks": "int",
        "catchpoint_total_kvs": "int",
        "catchpoint_verified_accounts": "int",
        "catchpoint_verified_kvs": "int",
        "catchup_time": "int",
        "last_catchpoint": "str",
        "last_round": "int",
        "last_version": "str",
        "next_version": "str",
        "next_version_round": "int",
        "next_version_supported": "bool",
        "stopped_at_unsupported_round": "bool",
        "time_since_last_round": "int",
        "upgrade_delay": "int",
        "upgrade_next_protocol_vote_before": "int",
        "upgrade_no_votes": "int",
        "upgrade_node_vote": "bool",
        "upgrade_vote_rounds": "int",
        "upgrade_votes": "int",
        "upgrade_votes_required": "int",
        "upgrade_yes_votes": "int",
    }

    attribute_map = {
        "catchpoint": "catchpoint",
        "catchpoint_acquired_blocks": "catchpoint-acquired-blocks",
        "catchpoint_processed_accounts": "catchpoint-processed-accounts",
        "catchpoint_processed_kvs": "catchpoint-processed-kvs",
        "catchpoint_total_accounts": "catchpoint-total-accounts",
        "catchpoint_total_blocks": "catchpoint-total-blocks",
        "catchpoint_total_kvs": "catchpoint-total-kvs",
        "catchpoint_verified_accounts": "catchpoint-verified-accounts",
        "catchpoint_verified_kvs": "catchpoint-verified-kvs",
        "catchup_time": "catchup-time",
        "last_catchpoint": "last-catchpoint",
        "last_round": "last-round",
        "last_version": "last-version",
        "next_version": "next-version",
        "next_version_round": "next-version-round",
        "next_version_supported": "next-version-supported",
        "stopped_at_unsupported_round": "stopped-at-unsupported-round",
        "time_since_last_round": "time-since-last-round",
        "upgrade_delay": "upgrade-delay",
        "upgrade_next_protocol_vote_before": "upgrade-next-protocol-vote-before",
        "upgrade_no_votes": "upgrade-no-votes",
        "upgrade_node_vote": "upgrade-node-vote",
        "upgrade_vote_rounds": "upgrade-vote-rounds",
        "upgrade_votes": "upgrade-votes",
        "upgrade_votes_required": "upgrade-votes-required",
        "upgrade_yes_votes": "upgrade-yes-votes",
    }

    def __init__(
        self,
        *,
        catchpoint=None,
        catchpoint_acquired_blocks=None,
        catchpoint_processed_accounts=None,
        catchpoint_processed_kvs=None,
        catchpoint_total_accounts=None,
        catchpoint_total_blocks=None,
        catchpoint_total_kvs=None,
        catchpoint_verified_accounts=None,
        catchpoint_verified_kvs=None,
        catchup_time=None,
        last_catchpoint=None,
        last_round=None,
        last_version=None,
        next_version=None,
        next_version_round=None,
        next_version_supported=None,
        stopped_at_unsupported_round=None,
        time_since_last_round=None,
        upgrade_delay=None,
        upgrade_next_protocol_vote_before=None,
        upgrade_no_votes=None,
        upgrade_node_vote=None,
        upgrade_vote_rounds=None,
        upgrade_votes=None,
        upgrade_votes_required=None,
        upgrade_yes_votes=None,
    ):  # noqa: E501
        """NodeStatusResponse - a model defined in OpenAPI"""  # noqa: E501

        self._catchpoint = None
        self._catchpoint_acquired_blocks = None
        self._catchpoint_processed_accounts = None
        self._catchpoint_processed_kvs = None
        self._catchpoint_total_accounts = None
        self._catchpoint_total_blocks = None
        self._catchpoint_total_kvs = None
        self._catchpoint_verified_accounts = None
        self._catchpoint_verified_kvs = None
        self._catchup_time = None
        self._last_catchpoint = None
        self._last_round = None
        self._last_version = None
        self._next_version = None
        self._next_version_round = None
        self._next_version_supported = None
        self._stopped_at_unsupported_round = None
        self._time_since_last_round = None
        self._upgrade_delay = None
        self._upgrade_next_protocol_vote_before = None
        self._upgrade_no_votes = None
        self._upgrade_node_vote = None
        self._upgrade_vote_rounds = None
        self._upgrade_votes = None
        self._upgrade_votes_required = None
        self._upgrade_yes_votes = None

        if catchpoint is not None:
            self.catchpoint = catchpoint
        if catchpoint_acquired_blocks is not None:
            self.catchpoint_acquired_blocks = catchpoint_acquired_blocks
        if catchpoint_processed_accounts is not None:
            self.catchpoint_processed_accounts = catchpoint_processed_accounts
        if catchpoint_processed_kvs is not None:
            self.catchpoint_processed_kvs = catchpoint_processed_kvs
        if catchpoint_total_accounts is not None:
            self.catchpoint_total_accounts = catchpoint_total_accounts
        if catchpoint_total_blocks is not None:
            self.catchpoint_total_blocks = catchpoint_total_blocks
        if catchpoint_total_kvs is not None:
            self.catchpoint_total_kvs = catchpoint_total_kvs
        if catchpoint_verified_accounts is not None:
            self.catchpoint_verified_accounts = catchpoint_verified_accounts
        if catchpoint_verified_kvs is not None:
            self.catchpoint_verified_kvs = catchpoint_verified_kvs
        self.catchup_time = catchup_time
        if last_catchpoint is not None:
            self.last_catchpoint = last_catchpoint
        self.last_round = last_round
        self.last_version = last_version
        self.next_version = next_version
        self.next_version_round = next_version_round
        self.next_version_supported = next_version_supported
        self.stopped_at_unsupported_round = stopped_at_unsupported_round
        self.time_since_last_round = time_since_last_round
        if upgrade_delay is not None:
            self.upgrade_delay = upgrade_delay
        if upgrade_next_protocol_vote_before is not None:
            self.upgrade_next_protocol_vote_before = (
                upgrade_next_protocol_vote_before
            )
        if upgrade_no_votes is not None:
            self.upgrade_no_votes = upgrade_no_votes
        if upgrade_node_vote is not None:
            self.upgrade_node_vote = upgrade_node_vote
        if upgrade_vote_rounds is not None:
            self.upgrade_vote_rounds = upgrade_vote_rounds
        if upgrade_votes is not None:
            self.upgrade_votes = upgrade_votes
        if upgrade_votes_required is not None:
            self.upgrade_votes_required = upgrade_votes_required
        if upgrade_yes_votes is not None:
            self.upgrade_yes_votes = upgrade_yes_votes

    @property
    def catchpoint(self):
        """Gets the catchpoint of this NodeStatusResponse.  # noqa: E501

        The current catchpoint that is being caught up to  # noqa: E501

        :return: The catchpoint of this NodeStatusResponse.  # noqa: E501
        :rtype: str
        """
        return self._catchpoint

    @catchpoint.setter
    def catchpoint(self, catchpoint):
        """Sets the catchpoint of this NodeStatusResponse.

        The current catchpoint that is being caught up to  # noqa: E501

        :param catchpoint: The catchpoint of this NodeStatusResponse.  # noqa: E501
        :type catchpoint: str
        """

        self._catchpoint = catchpoint

    @property
    def catchpoint_acquired_blocks(self):
        """Gets the catchpoint_acquired_blocks of this NodeStatusResponse.  # noqa: E501

        The number of blocks that have already been obtained by the node as part of the catchup  # noqa: E501

        :return: The catchpoint_acquired_blocks of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_acquired_blocks

    @catchpoint_acquired_blocks.setter
    def catchpoint_acquired_blocks(self, catchpoint_acquired_blocks):
        """Sets the catchpoint_acquired_blocks of this NodeStatusResponse.

        The number of blocks that have already been obtained by the node as part of the catchup  # noqa: E501

        :param catchpoint_acquired_blocks: The catchpoint_acquired_blocks of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_acquired_blocks: int
        """

        self._catchpoint_acquired_blocks = catchpoint_acquired_blocks

    @property
    def catchpoint_processed_accounts(self):
        """Gets the catchpoint_processed_accounts of this NodeStatusResponse.  # noqa: E501

        The number of accounts from the current catchpoint that have been processed so far as part of the catchup  # noqa: E501

        :return: The catchpoint_processed_accounts of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_processed_accounts

    @catchpoint_processed_accounts.setter
    def catchpoint_processed_accounts(self, catchpoint_processed_accounts):
        """Sets the catchpoint_processed_accounts of this NodeStatusResponse.

        The number of accounts from the current catchpoint that have been processed so far as part of the catchup  # noqa: E501

        :param catchpoint_processed_accounts: The catchpoint_processed_accounts of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_processed_accounts: int
        """

        self._catchpoint_processed_accounts = catchpoint_processed_accounts

    @property
    def catchpoint_processed_kvs(self):
        """Gets the catchpoint_processed_kvs of this NodeStatusResponse.  # noqa: E501

        The number of key-values (KVs) from the current catchpoint that have been processed so far as part of the catchup  # noqa: E501

        :return: The catchpoint_processed_kvs of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_processed_kvs

    @catchpoint_processed_kvs.setter
    def catchpoint_processed_kvs(self, catchpoint_processed_kvs):
        """Sets the catchpoint_processed_kvs of this NodeStatusResponse.

        The number of key-values (KVs) from the current catchpoint that have been processed so far as part of the catchup  # noqa: E501

        :param catchpoint_processed_kvs: The catchpoint_processed_kvs of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_processed_kvs: int
        """

        self._catchpoint_processed_kvs = catchpoint_processed_kvs

    @property
    def catchpoint_total_accounts(self):
        """Gets the catchpoint_total_accounts of this NodeStatusResponse.  # noqa: E501

        The total number of accounts included in the current catchpoint  # noqa: E501

        :return: The catchpoint_total_accounts of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_total_accounts

    @catchpoint_total_accounts.setter
    def catchpoint_total_accounts(self, catchpoint_total_accounts):
        """Sets the catchpoint_total_accounts of this NodeStatusResponse.

        The total number of accounts included in the current catchpoint  # noqa: E501

        :param catchpoint_total_accounts: The catchpoint_total_accounts of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_total_accounts: int
        """

        self._catchpoint_total_accounts = catchpoint_total_accounts

    @property
    def catchpoint_total_blocks(self):
        """Gets the catchpoint_total_blocks of this NodeStatusResponse.  # noqa: E501

        The total number of blocks that are required to complete the current catchpoint catchup  # noqa: E501

        :return: The catchpoint_total_blocks of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_total_blocks

    @catchpoint_total_blocks.setter
    def catchpoint_total_blocks(self, catchpoint_total_blocks):
        """Sets the catchpoint_total_blocks of this NodeStatusResponse.

        The total number of blocks that are required to complete the current catchpoint catchup  # noqa: E501

        :param catchpoint_total_blocks: The catchpoint_total_blocks of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_total_blocks: int
        """

        self._catchpoint_total_blocks = catchpoint_total_blocks

    @property
    def catchpoint_total_kvs(self):
        """Gets the catchpoint_total_kvs of this NodeStatusResponse.  # noqa: E501

        The total number of key-values (KVs) included in the current catchpoint  # noqa: E501

        :return: The catchpoint_total_kvs of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_total_kvs

    @catchpoint_total_kvs.setter
    def catchpoint_total_kvs(self, catchpoint_total_kvs):
        """Sets the catchpoint_total_kvs of this NodeStatusResponse.

        The total number of key-values (KVs) included in the current catchpoint  # noqa: E501

        :param catchpoint_total_kvs: The catchpoint_total_kvs of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_total_kvs: int
        """

        self._catchpoint_total_kvs = catchpoint_total_kvs

    @property
    def catchpoint_verified_accounts(self):
        """Gets the catchpoint_verified_accounts of this NodeStatusResponse.  # noqa: E501

        The number of accounts from the current catchpoint that have been verified so far as part of the catchup  # noqa: E501

        :return: The catchpoint_verified_accounts of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_verified_accounts

    @catchpoint_verified_accounts.setter
    def catchpoint_verified_accounts(self, catchpoint_verified_accounts):
        """Sets the catchpoint_verified_accounts of this NodeStatusResponse.

        The number of accounts from the current catchpoint that have been verified so far as part of the catchup  # noqa: E501

        :param catchpoint_verified_accounts: The catchpoint_verified_accounts of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_verified_accounts: int
        """

        self._catchpoint_verified_accounts = catchpoint_verified_accounts

    @property
    def catchpoint_verified_kvs(self):
        """Gets the catchpoint_verified_kvs of this NodeStatusResponse.  # noqa: E501

        The number of key-values (KVs) from the current catchpoint that have been verified so far as part of the catchup  # noqa: E501

        :return: The catchpoint_verified_kvs of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchpoint_verified_kvs

    @catchpoint_verified_kvs.setter
    def catchpoint_verified_kvs(self, catchpoint_verified_kvs):
        """Sets the catchpoint_verified_kvs of this NodeStatusResponse.

        The number of key-values (KVs) from the current catchpoint that have been verified so far as part of the catchup  # noqa: E501

        :param catchpoint_verified_kvs: The catchpoint_verified_kvs of this NodeStatusResponse.  # noqa: E501
        :type catchpoint_verified_kvs: int
        """

        self._catchpoint_verified_kvs = catchpoint_verified_kvs

    @property
    def catchup_time(self):
        """Gets the catchup_time of this NodeStatusResponse.  # noqa: E501

        CatchupTime in nanoseconds  # noqa: E501

        :return: The catchup_time of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._catchup_time

    @catchup_time.setter
    def catchup_time(self, catchup_time):
        """Sets the catchup_time of this NodeStatusResponse.

        CatchupTime in nanoseconds  # noqa: E501

        :param catchup_time: The catchup_time of this NodeStatusResponse.  # noqa: E501
        :type catchup_time: int
        """

        self._catchup_time = catchup_time

    @property
    def last_catchpoint(self):
        """Gets the last_catchpoint of this NodeStatusResponse.  # noqa: E501

        The last catchpoint seen by the node  # noqa: E501

        :return: The last_catchpoint of this NodeStatusResponse.  # noqa: E501
        :rtype: str
        """
        return self._last_catchpoint

    @last_catchpoint.setter
    def last_catchpoint(self, last_catchpoint):
        """Sets the last_catchpoint of this NodeStatusResponse.

        The last catchpoint seen by the node  # noqa: E501

        :param last_catchpoint: The last_catchpoint of this NodeStatusResponse.  # noqa: E501
        :type last_catchpoint: str
        """

        self._last_catchpoint = last_catchpoint

    @property
    def last_round(self):
        """Gets the last_round of this NodeStatusResponse.  # noqa: E501

        LastRound indicates the last round seen  # noqa: E501

        :return: The last_round of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._last_round

    @last_round.setter
    def last_round(self, last_round):
        """Sets the last_round of this NodeStatusResponse.

        LastRound indicates the last round seen  # noqa: E501

        :param last_round: The last_round of this NodeStatusResponse.  # noqa: E501
        :type last_round: int
        """

        self._last_round = last_round

    @property
    def last_version(self):
        """Gets the last_version of this NodeStatusResponse.  # noqa: E501

        LastVersion indicates the last consensus version supported  # noqa: E501

        :return: The last_version of this NodeStatusResponse.  # noqa: E501
        :rtype: str
        """
        return self._last_version

    @last_version.setter
    def last_version(self, last_version):
        """Sets the last_version of this NodeStatusResponse.

        LastVersion indicates the last consensus version supported  # noqa: E501

        :param last_version: The last_version of this NodeStatusResponse.  # noqa: E501
        :type last_version: str
        """

        self._last_version = last_version

    @property
    def next_version(self):
        """Gets the next_version of this NodeStatusResponse.  # noqa: E501

        NextVersion of consensus protocol to use  # noqa: E501

        :return: The next_version of this NodeStatusResponse.  # noqa: E501
        :rtype: str
        """
        return self._next_version

    @next_version.setter
    def next_version(self, next_version):
        """Sets the next_version of this NodeStatusResponse.

        NextVersion of consensus protocol to use  # noqa: E501

        :param next_version: The next_version of this NodeStatusResponse.  # noqa: E501
        :type next_version: str
        """

        self._next_version = next_version

    @property
    def next_version_round(self):
        """Gets the next_version_round of this NodeStatusResponse.  # noqa: E501

        NextVersionRound is the round at which the next consensus version will apply  # noqa: E501

        :return: The next_version_round of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._next_version_round

    @next_version_round.setter
    def next_version_round(self, next_version_round):
        """Sets the next_version_round of this NodeStatusResponse.

        NextVersionRound is the round at which the next consensus version will apply  # noqa: E501

        :param next_version_round: The next_version_round of this NodeStatusResponse.  # noqa: E501
        :type next_version_round: int
        """

        self._next_version_round = next_version_round

    @property
    def next_version_supported(self):
        """Gets the next_version_supported of this NodeStatusResponse.  # noqa: E501

        NextVersionSupported indicates whether the next consensus version is supported by this node  # noqa: E501

        :return: The next_version_supported of this NodeStatusResponse.  # noqa: E501
        :rtype: bool
        """
        return self._next_version_supported

    @next_version_supported.setter
    def next_version_supported(self, next_version_supported):
        """Sets the next_version_supported of this NodeStatusResponse.

        NextVersionSupported indicates whether the next consensus version is supported by this node  # noqa: E501

        :param next_version_supported: The next_version_supported of this NodeStatusResponse.  # noqa: E501
        :type next_version_supported: bool
        """

        self._next_version_supported = next_version_supported

    @property
    def stopped_at_unsupported_round(self):
        """Gets the stopped_at_unsupported_round of this NodeStatusResponse.  # noqa: E501

        StoppedAtUnsupportedRound indicates that the node does not support the new rounds and has stopped making progress  # noqa: E501

        :return: The stopped_at_unsupported_round of this NodeStatusResponse.  # noqa: E501
        :rtype: bool
        """
        return self._stopped_at_unsupported_round

    @stopped_at_unsupported_round.setter
    def stopped_at_unsupported_round(self, stopped_at_unsupported_round):
        """Sets the stopped_at_unsupported_round of this NodeStatusResponse.

        StoppedAtUnsupportedRound indicates that the node does not support the new rounds and has stopped making progress  # noqa: E501

        :param stopped_at_unsupported_round: The stopped_at_unsupported_round of this NodeStatusResponse.  # noqa: E501
        :type stopped_at_unsupported_round: bool
        """

        self._stopped_at_unsupported_round = stopped_at_unsupported_round

    @property
    def time_since_last_round(self):
        """Gets the time_since_last_round of this NodeStatusResponse.  # noqa: E501

        TimeSinceLastRound in nanoseconds  # noqa: E501

        :return: The time_since_last_round of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._time_since_last_round

    @time_since_last_round.setter
    def time_since_last_round(self, time_since_last_round):
        """Sets the time_since_last_round of this NodeStatusResponse.

        TimeSinceLastRound in nanoseconds  # noqa: E501

        :param time_since_last_round: The time_since_last_round of this NodeStatusResponse.  # noqa: E501
        :type time_since_last_round: int
        """

        self._time_since_last_round = time_since_last_round

    @property
    def upgrade_delay(self):
        """Gets the upgrade_delay of this NodeStatusResponse.  # noqa: E501

        Upgrade delay  # noqa: E501

        :return: The upgrade_delay of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_delay

    @upgrade_delay.setter
    def upgrade_delay(self, upgrade_delay):
        """Sets the upgrade_delay of this NodeStatusResponse.

        Upgrade delay  # noqa: E501

        :param upgrade_delay: The upgrade_delay of this NodeStatusResponse.  # noqa: E501
        :type upgrade_delay: int
        """

        self._upgrade_delay = upgrade_delay

    @property
    def upgrade_next_protocol_vote_before(self):
        """Gets the upgrade_next_protocol_vote_before of this NodeStatusResponse.  # noqa: E501

        Next protocol round  # noqa: E501

        :return: The upgrade_next_protocol_vote_before of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_next_protocol_vote_before

    @upgrade_next_protocol_vote_before.setter
    def upgrade_next_protocol_vote_before(
        self, upgrade_next_protocol_vote_before
    ):
        """Sets the upgrade_next_protocol_vote_before of this NodeStatusResponse.

        Next protocol round  # noqa: E501

        :param upgrade_next_protocol_vote_before: The upgrade_next_protocol_vote_before of this NodeStatusResponse.  # noqa: E501
        :type upgrade_next_protocol_vote_before: int
        """

        self._upgrade_next_protocol_vote_before = (
            upgrade_next_protocol_vote_before
        )

    @property
    def upgrade_no_votes(self):
        """Gets the upgrade_no_votes of this NodeStatusResponse.  # noqa: E501

        No votes cast for consensus upgrade  # noqa: E501

        :return: The upgrade_no_votes of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_no_votes

    @upgrade_no_votes.setter
    def upgrade_no_votes(self, upgrade_no_votes):
        """Sets the upgrade_no_votes of this NodeStatusResponse.

        No votes cast for consensus upgrade  # noqa: E501

        :param upgrade_no_votes: The upgrade_no_votes of this NodeStatusResponse.  # noqa: E501
        :type upgrade_no_votes: int
        """

        self._upgrade_no_votes = upgrade_no_votes

    @property
    def upgrade_node_vote(self):
        """Gets the upgrade_node_vote of this NodeStatusResponse.  # noqa: E501

        This node's upgrade vote  # noqa: E501

        :return: The upgrade_node_vote of this NodeStatusResponse.  # noqa: E501
        :rtype: bool
        """
        return self._upgrade_node_vote

    @upgrade_node_vote.setter
    def upgrade_node_vote(self, upgrade_node_vote):
        """Sets the upgrade_node_vote of this NodeStatusResponse.

        This node's upgrade vote  # noqa: E501

        :param upgrade_node_vote: The upgrade_node_vote of this NodeStatusResponse.  # noqa: E501
        :type upgrade_node_vote: bool
        """

        self._upgrade_node_vote = upgrade_node_vote

    @property
    def upgrade_vote_rounds(self):
        """Gets the upgrade_vote_rounds of this NodeStatusResponse.  # noqa: E501

        Total voting rounds for current upgrade  # noqa: E501

        :return: The upgrade_vote_rounds of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_vote_rounds

    @upgrade_vote_rounds.setter
    def upgrade_vote_rounds(self, upgrade_vote_rounds):
        """Sets the upgrade_vote_rounds of this NodeStatusResponse.

        Total voting rounds for current upgrade  # noqa: E501

        :param upgrade_vote_rounds: The upgrade_vote_rounds of this NodeStatusResponse.  # noqa: E501
        :type upgrade_vote_rounds: int
        """

        self._upgrade_vote_rounds = upgrade_vote_rounds

    @property
    def upgrade_votes(self):
        """Gets the upgrade_votes of this NodeStatusResponse.  # noqa: E501

        Total votes cast for consensus upgrade  # noqa: E501

        :return: The upgrade_votes of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_votes

    @upgrade_votes.setter
    def upgrade_votes(self, upgrade_votes):
        """Sets the upgrade_votes of this NodeStatusResponse.

        Total votes cast for consensus upgrade  # noqa: E501

        :param upgrade_votes: The upgrade_votes of this NodeStatusResponse.  # noqa: E501
        :type upgrade_votes: int
        """

        self._upgrade_votes = upgrade_votes

    @property
    def upgrade_votes_required(self):
        """Gets the upgrade_votes_required of this NodeStatusResponse.  # noqa: E501

        Yes votes required for consensus upgrade  # noqa: E501

        :return: The upgrade_votes_required of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_votes_required

    @upgrade_votes_required.setter
    def upgrade_votes_required(self, upgrade_votes_required):
        """Sets the upgrade_votes_required of this NodeStatusResponse.

        Yes votes required for consensus upgrade  # noqa: E501

        :param upgrade_votes_required: The upgrade_votes_required of this NodeStatusResponse.  # noqa: E501
        :type upgrade_votes_required: int
        """

        self._upgrade_votes_required = upgrade_votes_required

    @property
    def upgrade_yes_votes(self):
        """Gets the upgrade_yes_votes of this NodeStatusResponse.  # noqa: E501

        Yes votes cast for consensus upgrade  # noqa: E501

        :return: The upgrade_yes_votes of this NodeStatusResponse.  # noqa: E501
        :rtype: int
        """
        return self._upgrade_yes_votes

    @upgrade_yes_votes.setter
    def upgrade_yes_votes(self, upgrade_yes_votes):
        """Sets the upgrade_yes_votes of this NodeStatusResponse.

        Yes votes cast for consensus upgrade  # noqa: E501

        :param upgrade_yes_votes: The upgrade_yes_votes of this NodeStatusResponse.  # noqa: E501
        :type upgrade_yes_votes: int
        """

        self._upgrade_yes_votes = upgrade_yes_votes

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
        if not isinstance(other, NodeStatusResponse):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, NodeStatusResponse):
            return True

        return self.dictify() != other.dictify()
