package spec

import (
	"reflect"
	"sort"
)

// ShareModels returns copies of apis in which every model defined by more than one API has the
// same merged definition, for SDKs that keep algod's and indexer's models in one directory.
// apis is in precedence order (algod first), and algod is the source of truth:
//
//   - The model's description is the first API's.
//   - The model has every property of every API, in name order.
//   - A property in several APIs takes its description and requiredness from the first API that
//     has it.
//   - Where the APIs disagree on a property's type (its $ref, type, formats, items, or enum), the
//     last API's type is kept. The SDKs have always generated shared models from indexer, so
//     this keeps every field's type. For example, algod gives Account.amount format uint64,
//     which Java would map to BigInteger instead of the Long the SDK has.
//
// Whether a model came from a component response stays per API.
func ShareModels(apis []*API) []*API {
	type entry struct {
		def   StructDef
		props map[string]int
	}
	merged := map[string]*entry{}
	for _, api := range apis {
		for _, def := range api.Models {
			e := merged[def.Name]
			if e == nil {
				e = &entry{def: def, props: map[string]int{}}
				e.def.Props = nil
				merged[def.Name] = e
			}
			for _, p := range def.Props {
				i, ok := e.props[p.PropertyName]
				if !ok {
					e.props[p.PropertyName] = len(e.def.Props)
					e.def.Props = append(e.def.Props, p)
					continue
				}
				if first := e.def.Props[i]; !sameType(first, p) {
					p.PropertyName, p.Doc, p.Required = first.PropertyName, first.Doc, first.Required
					e.def.Props[i] = p
				}
			}
		}
	}

	out := make([]*API, len(apis))
	for i, api := range apis {
		c := *api
		c.Models = make([]StructDef, len(api.Models))
		for j, def := range api.Models {
			m := merged[def.Name].def
			m.FromResponse = def.FromResponse
			m.Props = append([]TypeDef(nil), m.Props...)
			sort.SliceStable(m.Props, func(a, b int) bool { return m.Props[a].PropertyName < m.Props[b].PropertyName })
			c.Models[j] = m
		}
		out[i] = &c
	}
	return out
}

// sameType reports whether two definitions of a property generate the same type.
func sameType(a, b TypeDef) bool {
	a.PropertyName, a.Doc, a.Required = "", "", false
	b.PropertyName, b.Doc, b.Required = "", "", false
	return reflect.DeepEqual(a, b)
}
