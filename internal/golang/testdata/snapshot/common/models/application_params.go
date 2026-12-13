package models

// ApplicationParams stores the global information associated with an application.
type ApplicationParams struct {
	// ApprovalProgram (approv) approval program.
	ApprovalProgram []byte `json:"approval-program"`

	// ClearStateProgram (clearp) approval program.
	ClearStateProgram []byte `json:"clear-state-program"`

	// Creator the address that created this application. This is the address where the
	// parameters and global state for this application can be found.
	Creator string `json:"creator"`

	// ExtraProgramPages (epp) the amount of extra program pages available to this app.
	ExtraProgramPages uint64 `json:"extra-program-pages,omitempty"`

	// FamilyBoxAccess (fba) if true, apps with the same creator may read and write
	// this app's boxes
	FamilyBoxAccess bool `json:"family-box-access,omitempty"`

	// ForeignBoxReads (fbr) if true, any app may read this app's boxes
	ForeignBoxReads bool `json:"foreign-box-reads,omitempty"`

	// GlobalState (gs) global state
	GlobalState []TealKeyValue `json:"global-state,omitempty"`

	// GlobalStateSchema (gsch) global schema
	GlobalStateSchema ApplicationStateSchema `json:"global-state-schema,omitempty"`

	// LocalStateSchema (lsch) local schema
	LocalStateSchema ApplicationStateSchema `json:"local-state-schema,omitempty"`

	// SizeSponsor (ss) the account responsible for extra pages and global state MBR
	SizeSponsor string `json:"size-sponsor,omitempty"`

	// Version (v) the number of updates to the application programs
	Version uint64 `json:"version,omitempty"`
}
