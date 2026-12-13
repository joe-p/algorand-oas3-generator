# coding: utf-8


import pprint


class TransactionApplication(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "access": "list[ResourceRef]",
        "accounts": "list[str]",
        "application_args": "list[str]",
        "application_id": "int",
        "approval_program": "str",
        "box_references": "list[BoxReference]",
        "clear_state_program": "str",
        "extra_program_pages": "int",
        "foreign_apps": "list[int]",
        "foreign_assets": "list[int]",
        "global_state_schema": "StateSchema",
        "local_state_schema": "StateSchema",
        "on_completion": "str",
        "reject_version": "int",
    }

    attribute_map = {
        "access": "access",
        "accounts": "accounts",
        "application_args": "application-args",
        "application_id": "application-id",
        "approval_program": "approval-program",
        "box_references": "box-references",
        "clear_state_program": "clear-state-program",
        "extra_program_pages": "extra-program-pages",
        "foreign_apps": "foreign-apps",
        "foreign_assets": "foreign-assets",
        "global_state_schema": "global-state-schema",
        "local_state_schema": "local-state-schema",
        "on_completion": "on-completion",
        "reject_version": "reject-version",
    }

    def __init__(
        self,
        *,
        access=None,
        accounts=None,
        application_args=None,
        application_id=None,
        approval_program=None,
        box_references=None,
        clear_state_program=None,
        extra_program_pages=None,
        foreign_apps=None,
        foreign_assets=None,
        global_state_schema=None,
        local_state_schema=None,
        on_completion=None,
        reject_version=None,
    ):  # noqa: E501
        """TransactionApplication - a model defined in OpenAPI"""  # noqa: E501

        self._access = None
        self._accounts = None
        self._application_args = None
        self._application_id = None
        self._approval_program = None
        self._box_references = None
        self._clear_state_program = None
        self._extra_program_pages = None
        self._foreign_apps = None
        self._foreign_assets = None
        self._global_state_schema = None
        self._local_state_schema = None
        self._on_completion = None
        self._reject_version = None

        if access is not None:
            self.access = access
        if accounts is not None:
            self.accounts = accounts
        if application_args is not None:
            self.application_args = application_args
        self.application_id = application_id
        if approval_program is not None:
            self.approval_program = approval_program
        if box_references is not None:
            self.box_references = box_references
        if clear_state_program is not None:
            self.clear_state_program = clear_state_program
        if extra_program_pages is not None:
            self.extra_program_pages = extra_program_pages
        if foreign_apps is not None:
            self.foreign_apps = foreign_apps
        if foreign_assets is not None:
            self.foreign_assets = foreign_assets
        if global_state_schema is not None:
            self.global_state_schema = global_state_schema
        if local_state_schema is not None:
            self.local_state_schema = local_state_schema
        if on_completion is not None:
            self.on_completion = on_completion
        if reject_version is not None:
            self.reject_version = reject_version

    @property
    def access(self):
        """Gets the access of this TransactionApplication.  # noqa: E501

        \\[al\\] Access unifies `accounts`, `foreign-apps`, `foreign-assets`, and `box-references` under a single list. If access is non-empty, these lists must be empty. If access is empty, those lists may be non-empty.  # noqa: E501

        :return: The access of this TransactionApplication.  # noqa: E501
        :rtype: list[ResourceRef]
        """
        return self._access

    @access.setter
    def access(self, access):
        """Sets the access of this TransactionApplication.

        \\[al\\] Access unifies `accounts`, `foreign-apps`, `foreign-assets`, and `box-references` under a single list. If access is non-empty, these lists must be empty. If access is empty, those lists may be non-empty.  # noqa: E501

        :param access: The access of this TransactionApplication.  # noqa: E501
        :type access: list[ResourceRef]
        """

        self._access = access

    @property
    def accounts(self):
        """Gets the accounts of this TransactionApplication.  # noqa: E501

        \\[apat\\] List of accounts in addition to the sender that may be accessed from the application's approval-program and clear-state-program.  # noqa: E501

        :return: The accounts of this TransactionApplication.  # noqa: E501
        :rtype: list[str]
        """
        return self._accounts

    @accounts.setter
    def accounts(self, accounts):
        """Sets the accounts of this TransactionApplication.

        \\[apat\\] List of accounts in addition to the sender that may be accessed from the application's approval-program and clear-state-program.  # noqa: E501

        :param accounts: The accounts of this TransactionApplication.  # noqa: E501
        :type accounts: list[str]
        """

        self._accounts = accounts

    @property
    def application_args(self):
        """Gets the application_args of this TransactionApplication.  # noqa: E501

        \\[apaa\\] transaction specific arguments accessed from the application's approval-program and clear-state-program.  # noqa: E501

        :return: The application_args of this TransactionApplication.  # noqa: E501
        :rtype: list[str]
        """
        return self._application_args

    @application_args.setter
    def application_args(self, application_args):
        """Sets the application_args of this TransactionApplication.

        \\[apaa\\] transaction specific arguments accessed from the application's approval-program and clear-state-program.  # noqa: E501

        :param application_args: The application_args of this TransactionApplication.  # noqa: E501
        :type application_args: list[str]
        """

        self._application_args = application_args

    @property
    def application_id(self):
        """Gets the application_id of this TransactionApplication.  # noqa: E501

        \\[apid\\] ID of the application being configured or empty if creating.  # noqa: E501

        :return: The application_id of this TransactionApplication.  # noqa: E501
        :rtype: int
        """
        return self._application_id

    @application_id.setter
    def application_id(self, application_id):
        """Sets the application_id of this TransactionApplication.

        \\[apid\\] ID of the application being configured or empty if creating.  # noqa: E501

        :param application_id: The application_id of this TransactionApplication.  # noqa: E501
        :type application_id: int
        """

        self._application_id = application_id

    @property
    def approval_program(self):
        """Gets the approval_program of this TransactionApplication.  # noqa: E501

        \\[apap\\] Logic executed for every application transaction, except when on-completion is set to "clear". It can read and write global state for the application, as well as account-specific local state. Approval programs may reject the transaction.  # noqa: E501

        :return: The approval_program of this TransactionApplication.  # noqa: E501
        :rtype: str
        """
        return self._approval_program

    @approval_program.setter
    def approval_program(self, approval_program):
        """Sets the approval_program of this TransactionApplication.

        \\[apap\\] Logic executed for every application transaction, except when on-completion is set to "clear". It can read and write global state for the application, as well as account-specific local state. Approval programs may reject the transaction.  # noqa: E501

        :param approval_program: The approval_program of this TransactionApplication.  # noqa: E501
        :type approval_program: str
        """

        self._approval_program = approval_program

    @property
    def box_references(self):
        """Gets the box_references of this TransactionApplication.  # noqa: E501

        \\[apbx\\] the boxes that can be accessed by this transaction (and others in the same group).  # noqa: E501

        :return: The box_references of this TransactionApplication.  # noqa: E501
        :rtype: list[BoxReference]
        """
        return self._box_references

    @box_references.setter
    def box_references(self, box_references):
        """Sets the box_references of this TransactionApplication.

        \\[apbx\\] the boxes that can be accessed by this transaction (and others in the same group).  # noqa: E501

        :param box_references: The box_references of this TransactionApplication.  # noqa: E501
        :type box_references: list[BoxReference]
        """

        self._box_references = box_references

    @property
    def clear_state_program(self):
        """Gets the clear_state_program of this TransactionApplication.  # noqa: E501

        \\[apsu\\] Logic executed for application transactions with on-completion set to "clear". It can read and write global state for the application, as well as account-specific local state. Clear state programs cannot reject the transaction.  # noqa: E501

        :return: The clear_state_program of this TransactionApplication.  # noqa: E501
        :rtype: str
        """
        return self._clear_state_program

    @clear_state_program.setter
    def clear_state_program(self, clear_state_program):
        """Sets the clear_state_program of this TransactionApplication.

        \\[apsu\\] Logic executed for application transactions with on-completion set to "clear". It can read and write global state for the application, as well as account-specific local state. Clear state programs cannot reject the transaction.  # noqa: E501

        :param clear_state_program: The clear_state_program of this TransactionApplication.  # noqa: E501
        :type clear_state_program: str
        """

        self._clear_state_program = clear_state_program

    @property
    def extra_program_pages(self):
        """Gets the extra_program_pages of this TransactionApplication.  # noqa: E501

        \\[epp\\] specifies the additional app program len requested in pages.  # noqa: E501

        :return: The extra_program_pages of this TransactionApplication.  # noqa: E501
        :rtype: int
        """
        return self._extra_program_pages

    @extra_program_pages.setter
    def extra_program_pages(self, extra_program_pages):
        """Sets the extra_program_pages of this TransactionApplication.

        \\[epp\\] specifies the additional app program len requested in pages.  # noqa: E501

        :param extra_program_pages: The extra_program_pages of this TransactionApplication.  # noqa: E501
        :type extra_program_pages: int
        """

        self._extra_program_pages = extra_program_pages

    @property
    def foreign_apps(self):
        """Gets the foreign_apps of this TransactionApplication.  # noqa: E501

        \\[apfa\\] Lists the applications in addition to the application-id whose global states may be accessed by this application's approval-program and clear-state-program. The access is read-only.  # noqa: E501

        :return: The foreign_apps of this TransactionApplication.  # noqa: E501
        :rtype: list[int]
        """
        return self._foreign_apps

    @foreign_apps.setter
    def foreign_apps(self, foreign_apps):
        """Sets the foreign_apps of this TransactionApplication.

        \\[apfa\\] Lists the applications in addition to the application-id whose global states may be accessed by this application's approval-program and clear-state-program. The access is read-only.  # noqa: E501

        :param foreign_apps: The foreign_apps of this TransactionApplication.  # noqa: E501
        :type foreign_apps: list[int]
        """

        self._foreign_apps = foreign_apps

    @property
    def foreign_assets(self):
        """Gets the foreign_assets of this TransactionApplication.  # noqa: E501

        \\[apas\\] lists the assets whose parameters may be accessed by this application's ApprovalProgram and ClearStateProgram. The access is read-only.  # noqa: E501

        :return: The foreign_assets of this TransactionApplication.  # noqa: E501
        :rtype: list[int]
        """
        return self._foreign_assets

    @foreign_assets.setter
    def foreign_assets(self, foreign_assets):
        """Sets the foreign_assets of this TransactionApplication.

        \\[apas\\] lists the assets whose parameters may be accessed by this application's ApprovalProgram and ClearStateProgram. The access is read-only.  # noqa: E501

        :param foreign_assets: The foreign_assets of this TransactionApplication.  # noqa: E501
        :type foreign_assets: list[int]
        """

        self._foreign_assets = foreign_assets

    @property
    def global_state_schema(self):
        """Gets the global_state_schema of this TransactionApplication.  # noqa: E501

        Represents a \\[apls\\] local-state or \\[apgs\\] global-state schema. These schemas determine how much storage may be used in a local-state or global-state for an application. The more space used, the larger minimum balance must be maintained in the account holding the data.  # noqa: E501

        :return: The global_state_schema of this TransactionApplication.  # noqa: E501
        :rtype: StateSchema
        """
        return self._global_state_schema

    @global_state_schema.setter
    def global_state_schema(self, global_state_schema):
        """Sets the global_state_schema of this TransactionApplication.

        Represents a \\[apls\\] local-state or \\[apgs\\] global-state schema. These schemas determine how much storage may be used in a local-state or global-state for an application. The more space used, the larger minimum balance must be maintained in the account holding the data.  # noqa: E501

        :param global_state_schema: The global_state_schema of this TransactionApplication.  # noqa: E501
        :type global_state_schema: StateSchema
        """

        self._global_state_schema = global_state_schema

    @property
    def local_state_schema(self):
        """Gets the local_state_schema of this TransactionApplication.  # noqa: E501

        Represents a \\[apls\\] local-state or \\[apgs\\] global-state schema. These schemas determine how much storage may be used in a local-state or global-state for an application. The more space used, the larger minimum balance must be maintained in the account holding the data.  # noqa: E501

        :return: The local_state_schema of this TransactionApplication.  # noqa: E501
        :rtype: StateSchema
        """
        return self._local_state_schema

    @local_state_schema.setter
    def local_state_schema(self, local_state_schema):
        """Sets the local_state_schema of this TransactionApplication.

        Represents a \\[apls\\] local-state or \\[apgs\\] global-state schema. These schemas determine how much storage may be used in a local-state or global-state for an application. The more space used, the larger minimum balance must be maintained in the account holding the data.  # noqa: E501

        :param local_state_schema: The local_state_schema of this TransactionApplication.  # noqa: E501
        :type local_state_schema: StateSchema
        """

        self._local_state_schema = local_state_schema

    @property
    def on_completion(self):
        """Gets the on_completion of this TransactionApplication.  # noqa: E501

        \\[apan\\] defines the what additional actions occur with the transaction.  Valid types: * noop * optin * closeout * clear * update * update * delete  # noqa: E501

        :return: The on_completion of this TransactionApplication.  # noqa: E501
        :rtype: str
        """
        return self._on_completion

    @on_completion.setter
    def on_completion(self, on_completion):
        """Sets the on_completion of this TransactionApplication.

        \\[apan\\] defines the what additional actions occur with the transaction.  Valid types: * noop * optin * closeout * clear * update * update * delete  # noqa: E501

        :param on_completion: The on_completion of this TransactionApplication.  # noqa: E501
        :type on_completion: str
        """
        allowed_values = [
            "noop",
            "optin",
            "closeout",
            "clear",
            "update",
            "delete",
        ]  # noqa: E501
        if on_completion not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `on_completion` ({0}), must be one of {1}".format(  # noqa: E501
                    on_completion, allowed_values
                )
            )

        self._on_completion = on_completion

    @property
    def reject_version(self):
        """Gets the reject_version of this TransactionApplication.  # noqa: E501

        \\[aprv\\] the lowest application version for which this transaction should immediately fail. 0 indicates that no version check should be performed.  # noqa: E501

        :return: The reject_version of this TransactionApplication.  # noqa: E501
        :rtype: int
        """
        return self._reject_version

    @reject_version.setter
    def reject_version(self, reject_version):
        """Sets the reject_version of this TransactionApplication.

        \\[aprv\\] the lowest application version for which this transaction should immediately fail. 0 indicates that no version check should be performed.  # noqa: E501

        :param reject_version: The reject_version of this TransactionApplication.  # noqa: E501
        :type reject_version: int
        """

        self._reject_version = reject_version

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
        if not isinstance(other, TransactionApplication):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, TransactionApplication):
            return True

        return self.dictify() != other.dictify()
