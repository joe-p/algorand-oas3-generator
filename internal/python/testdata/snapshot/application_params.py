# coding: utf-8


import pprint


class ApplicationParams(object):
    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

    openapi_types = {
        "creator": "str",
        "approval_program": "str",
        "clear_state_program": "str",
        "local_state_schema": "ApplicationStateSchema",
        "global_state_schema": "ApplicationStateSchema",
        "global_state": "list[TealKeyValue]",
        "version": "int",
        "extra_program_pages": "int",
        "family_box_access": "bool",
        "foreign_box_reads": "bool",
        "size_sponsor": "str",
    }

    attribute_map = {
        "creator": "creator",
        "approval_program": "approval-program",
        "clear_state_program": "clear-state-program",
        "local_state_schema": "local-state-schema",
        "global_state_schema": "global-state-schema",
        "global_state": "global-state",
        "version": "version",
        "extra_program_pages": "extra-program-pages",
        "family_box_access": "family-box-access",
        "foreign_box_reads": "foreign-box-reads",
        "size_sponsor": "size-sponsor",
    }

    def __init__(
        self,
        creator=None,
        approval_program=None,
        clear_state_program=None,
        local_state_schema=None,
        global_state_schema=None,
        global_state=None,
        version=None,
        *,
        extra_program_pages=None,
        family_box_access=None,
        foreign_box_reads=None,
        size_sponsor=None,
    ):  # noqa: E501
        """ApplicationParams - a model defined in OpenAPI"""  # noqa: E501

        self._creator = None
        self._approval_program = None
        self._clear_state_program = None
        self._local_state_schema = None
        self._global_state_schema = None
        self._global_state = None
        self._version = None
        self._extra_program_pages = None
        self._family_box_access = None
        self._foreign_box_reads = None
        self._size_sponsor = None

        self.creator = creator
        self.approval_program = approval_program
        self.clear_state_program = clear_state_program
        if local_state_schema is not None:
            self.local_state_schema = local_state_schema
        if global_state_schema is not None:
            self.global_state_schema = global_state_schema
        if global_state is not None:
            self.global_state = global_state
        if version is not None:
            self.version = version
        if extra_program_pages is not None:
            self.extra_program_pages = extra_program_pages
        if family_box_access is not None:
            self.family_box_access = family_box_access
        if foreign_box_reads is not None:
            self.foreign_box_reads = foreign_box_reads
        if size_sponsor is not None:
            self.size_sponsor = size_sponsor

    @property
    def creator(self):
        """Gets the creator of this ApplicationParams.  # noqa: E501

        The address that created this application. This is the address where the parameters and global state for this application can be found.  # noqa: E501

        :return: The creator of this ApplicationParams.  # noqa: E501
        :rtype: str
        """
        return self._creator

    @creator.setter
    def creator(self, creator):
        """Sets the creator of this ApplicationParams.

        The address that created this application. This is the address where the parameters and global state for this application can be found.  # noqa: E501

        :param creator: The creator of this ApplicationParams.  # noqa: E501
        :type creator: str
        """

        self._creator = creator

    @property
    def approval_program(self):
        """Gets the approval_program of this ApplicationParams.  # noqa: E501

        \\[approv\\] approval program.  # noqa: E501

        :return: The approval_program of this ApplicationParams.  # noqa: E501
        :rtype: str
        """
        return self._approval_program

    @approval_program.setter
    def approval_program(self, approval_program):
        """Sets the approval_program of this ApplicationParams.

        \\[approv\\] approval program.  # noqa: E501

        :param approval_program: The approval_program of this ApplicationParams.  # noqa: E501
        :type approval_program: str
        """

        self._approval_program = approval_program

    @property
    def clear_state_program(self):
        """Gets the clear_state_program of this ApplicationParams.  # noqa: E501

        \\[clearp\\] approval program.  # noqa: E501

        :return: The clear_state_program of this ApplicationParams.  # noqa: E501
        :rtype: str
        """
        return self._clear_state_program

    @clear_state_program.setter
    def clear_state_program(self, clear_state_program):
        """Sets the clear_state_program of this ApplicationParams.

        \\[clearp\\] approval program.  # noqa: E501

        :param clear_state_program: The clear_state_program of this ApplicationParams.  # noqa: E501
        :type clear_state_program: str
        """

        self._clear_state_program = clear_state_program

    @property
    def local_state_schema(self):
        """Gets the local_state_schema of this ApplicationParams.  # noqa: E501

        \\[lsch\\] local schema  # noqa: E501

        :return: The local_state_schema of this ApplicationParams.  # noqa: E501
        :rtype: ApplicationStateSchema
        """
        return self._local_state_schema

    @local_state_schema.setter
    def local_state_schema(self, local_state_schema):
        """Sets the local_state_schema of this ApplicationParams.

        \\[lsch\\] local schema  # noqa: E501

        :param local_state_schema: The local_state_schema of this ApplicationParams.  # noqa: E501
        :type local_state_schema: ApplicationStateSchema
        """

        self._local_state_schema = local_state_schema

    @property
    def global_state_schema(self):
        """Gets the global_state_schema of this ApplicationParams.  # noqa: E501

        \\[gsch\\] global schema  # noqa: E501

        :return: The global_state_schema of this ApplicationParams.  # noqa: E501
        :rtype: ApplicationStateSchema
        """
        return self._global_state_schema

    @global_state_schema.setter
    def global_state_schema(self, global_state_schema):
        """Sets the global_state_schema of this ApplicationParams.

        \\[gsch\\] global schema  # noqa: E501

        :param global_state_schema: The global_state_schema of this ApplicationParams.  # noqa: E501
        :type global_state_schema: ApplicationStateSchema
        """

        self._global_state_schema = global_state_schema

    @property
    def global_state(self):
        """Gets the global_state of this ApplicationParams.  # noqa: E501

        \\[gs\\] global state  # noqa: E501

        :return: The global_state of this ApplicationParams.  # noqa: E501
        :rtype: list[TealKeyValue]
        """
        return self._global_state

    @global_state.setter
    def global_state(self, global_state):
        """Sets the global_state of this ApplicationParams.

        \\[gs\\] global state  # noqa: E501

        :param global_state: The global_state of this ApplicationParams.  # noqa: E501
        :type global_state: list[TealKeyValue]
        """

        self._global_state = global_state

    @property
    def version(self):
        """Gets the version of this ApplicationParams.  # noqa: E501

        \\[v\\] the number of updates to the application programs  # noqa: E501

        :return: The version of this ApplicationParams.  # noqa: E501
        :rtype: int
        """
        return self._version

    @version.setter
    def version(self, version):
        """Sets the version of this ApplicationParams.

        \\[v\\] the number of updates to the application programs  # noqa: E501

        :param version: The version of this ApplicationParams.  # noqa: E501
        :type version: int
        """

        self._version = version

    @property
    def extra_program_pages(self):
        """Gets the extra_program_pages of this ApplicationParams.  # noqa: E501

        \\[epp\\] the amount of extra program pages available to this app.  # noqa: E501

        :return: The extra_program_pages of this ApplicationParams.  # noqa: E501
        :rtype: int
        """
        return self._extra_program_pages

    @extra_program_pages.setter
    def extra_program_pages(self, extra_program_pages):
        """Sets the extra_program_pages of this ApplicationParams.

        \\[epp\\] the amount of extra program pages available to this app.  # noqa: E501

        :param extra_program_pages: The extra_program_pages of this ApplicationParams.  # noqa: E501
        :type extra_program_pages: int
        """

        self._extra_program_pages = extra_program_pages

    @property
    def family_box_access(self):
        """Gets the family_box_access of this ApplicationParams.  # noqa: E501

        \\[fba\\] if true, apps with the same creator may read and write this app's boxes  # noqa: E501

        :return: The family_box_access of this ApplicationParams.  # noqa: E501
        :rtype: bool
        """
        return self._family_box_access

    @family_box_access.setter
    def family_box_access(self, family_box_access):
        """Sets the family_box_access of this ApplicationParams.

        \\[fba\\] if true, apps with the same creator may read and write this app's boxes  # noqa: E501

        :param family_box_access: The family_box_access of this ApplicationParams.  # noqa: E501
        :type family_box_access: bool
        """

        self._family_box_access = family_box_access

    @property
    def foreign_box_reads(self):
        """Gets the foreign_box_reads of this ApplicationParams.  # noqa: E501

        \\[fbr\\] if true, any app may read this app's boxes  # noqa: E501

        :return: The foreign_box_reads of this ApplicationParams.  # noqa: E501
        :rtype: bool
        """
        return self._foreign_box_reads

    @foreign_box_reads.setter
    def foreign_box_reads(self, foreign_box_reads):
        """Sets the foreign_box_reads of this ApplicationParams.

        \\[fbr\\] if true, any app may read this app's boxes  # noqa: E501

        :param foreign_box_reads: The foreign_box_reads of this ApplicationParams.  # noqa: E501
        :type foreign_box_reads: bool
        """

        self._foreign_box_reads = foreign_box_reads

    @property
    def size_sponsor(self):
        """Gets the size_sponsor of this ApplicationParams.  # noqa: E501

        \\[ss\\] the account responsible for extra pages and global state MBR  # noqa: E501

        :return: The size_sponsor of this ApplicationParams.  # noqa: E501
        :rtype: str
        """
        return self._size_sponsor

    @size_sponsor.setter
    def size_sponsor(self, size_sponsor):
        """Sets the size_sponsor of this ApplicationParams.

        \\[ss\\] the account responsible for extra pages and global state MBR  # noqa: E501

        :param size_sponsor: The size_sponsor of this ApplicationParams.  # noqa: E501
        :type size_sponsor: str
        """

        self._size_sponsor = size_sponsor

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
        if not isinstance(other, ApplicationParams):
            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
        if not isinstance(other, ApplicationParams):
            return True

        return self.dictify() != other.dictify()
