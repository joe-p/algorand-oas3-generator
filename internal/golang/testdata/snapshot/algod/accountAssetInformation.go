package algod

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/common"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/common/models"
)

// AccountAssetInformationParams contains all of the query parameters for url serialization.
type AccountAssetInformationParams struct {

	// AfterTime include results after the given time.
	AfterTime string `url:"after-time,omitempty"`

	// NotePrefix specifies a prefix which must be contained in the note field.
	NotePrefix string `url:"note-prefix,omitempty"`

	// Round round to look up.
	Round uint64 `url:"round,omitempty"`
}

// AccountAssetInformation get account information about a given asset.
type AccountAssetInformation struct {
	c *Client

	address string
	assetId uint64

	p AccountAssetInformationParams
}

// AfterTimeString include results after the given time.
func (s *AccountAssetInformation) AfterTimeString(AfterTime string) *AccountAssetInformation {
	s.p.AfterTime = AfterTime

	return s
}

// AfterTime include results after the given time.
func (s *AccountAssetInformation) AfterTime(AfterTime time.Time) *AccountAssetInformation {
	AfterTimeStr := AfterTime.Format(time.RFC3339)

	return s.AfterTimeString(AfterTimeStr)
}

// NotePrefix specifies a prefix which must be contained in the note field.
func (s *AccountAssetInformation) NotePrefix(NotePrefix []byte) *AccountAssetInformation {
	s.p.NotePrefix = base64.StdEncoding.EncodeToString(NotePrefix)

	return s
}

// round round to look up.
func (s *AccountAssetInformation) round(round uint64) *AccountAssetInformation {
	s.p.Round = round

	return s
}

// Do performs the HTTP request
func (s *AccountAssetInformation) Do(ctx context.Context, headers ...*common.Header) (response models.AssetHolding, err error) {
	err = s.c.get(ctx, &response, fmt.Sprintf("/v2/accounts/%s/assets/%s", common.EscapeParams(s.address, s.assetId)...), s.p, headers)
	return
}
