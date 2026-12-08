package spec

import (
	"reflect"
	"testing"
)

func TestShareModels(t *testing.T) {
	algod := &API{Name: "algod", Models: []StructDef{
		{Name: "Account", Doc: "algod account", HasDoc: true, Props: []TypeDef{
			{PropertyName: "amount", Type: "integer", Format: "uint64", EffectiveFormat: "uint64", Doc: "algod amount", Required: true},
			{PropertyName: "min-balance", Type: "integer", Doc: "algod only"},
			{PropertyName: "total-boxes", Type: "integer", Doc: "algod boxes"},
		}},
		{Name: "AlgodOnly", Props: []TypeDef{{PropertyName: "x", Type: "string"}}},
	}}
	indexer := &API{Name: "indexer", Models: []StructDef{
		{Name: "Account", Doc: "indexer account", HasDoc: true, FromResponse: true, Props: []TypeDef{
			{PropertyName: "amount", Type: "integer", Doc: "indexer amount"},
			{PropertyName: "deleted", Type: "boolean", Doc: "indexer only"},
			{PropertyName: "total-boxes", Type: "integer", Doc: "indexer boxes", Required: true},
		}},
	}}
	out := ShareModels([]*API{algod, indexer}, LastType)

	want := StructDef{Name: "Account", Doc: "algod account", HasDoc: true, Props: []TypeDef{
		// The types disagree, so indexer's type is kept with algod's doc and requiredness.
		{PropertyName: "amount", Type: "integer", Doc: "algod amount", Required: true},
		{PropertyName: "deleted", Type: "boolean", Doc: "indexer only"},
		{PropertyName: "min-balance", Type: "integer", Doc: "algod only"},
		{PropertyName: "total-boxes", Type: "integer", Doc: "algod boxes"},
	}}
	if got := out[0].Models[0]; !reflect.DeepEqual(got, want) {
		t.Errorf("algod Account:\ngot  %+v\nwant %+v", got, want)
	}
	want.FromResponse = true
	if got := out[1].Models[0]; !reflect.DeepEqual(got, want) {
		t.Errorf("indexer Account:\ngot  %+v\nwant %+v", got, want)
	}
	if got := out[0].Models[1]; !reflect.DeepEqual(got, algod.Models[1]) {
		t.Errorf("AlgodOnly changed: %+v", got)
	}
	first := ShareModels([]*API{algod, indexer}, FirstType)
	want.Props[0] = algod.Models[0].Props[0]
	want.FromResponse = false
	if got := first[0].Models[0]; !reflect.DeepEqual(got, want) {
		t.Errorf("algod Account with FirstType:\ngot  %+v\nwant %+v", got, want)
	}

	if algod.Models[0].Doc != "algod account" || len(indexer.Models[0].Props) != 3 || out[0].Name != "algod" {
		t.Error("ShareModels modified its input or lost the API's name")
	}
}
