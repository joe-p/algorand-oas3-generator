package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Obj is a JSON object that remembers the order of its keys. Client methods are emitted in
// spec order, so the order of "paths" and of the operations within a path item matters.
type Obj struct {
	Keys []string
	M    map[string]any
}

func newObj() *Obj { return &Obj{M: map[string]any{}} }

// Get returns the value for k, or nil.
func (o *Obj) Get(k string) any {
	if o == nil {
		return nil
	}
	return o.M[k]
}

// Has reports whether k is present.
func (o *Obj) Has(k string) bool {
	if o == nil {
		return false
	}
	_, ok := o.M[k]
	return ok
}

// Obj returns the value for k if it is an object, or nil.
func (o *Obj) Obj(k string) *Obj {
	v, _ := o.Get(k).(*Obj)
	return v
}

// Arr returns the value for k if it is an array, or nil.
func (o *Obj) Arr(k string) []any {
	v, _ := o.Get(k).([]any)
	return v
}

// Str returns the value for k if it is a string, or "".
func (o *Obj) Str(k string) string {
	v, _ := o.Get(k).(string)
	return v
}

// Set adds or replaces k, appending new keys at the end.
func (o *Obj) Set(k string, v any) {
	if _, ok := o.M[k]; !ok {
		o.Keys = append(o.Keys, k)
	}
	o.M[k] = v
}

// Del removes k.
func (o *Obj) Del(k string) {
	if _, ok := o.M[k]; !ok {
		return
	}
	delete(o.M, k)
	for i, key := range o.Keys {
		if key == k {
			o.Keys = append(o.Keys[:i:i], o.Keys[i+1:]...)
			break
		}
	}
}

// Copy returns a shallow copy.
func (o *Obj) Copy() *Obj {
	c := newObj()
	for _, k := range o.Keys {
		c.Set(k, o.M[k])
	}
	return c
}

// parseJSON decodes a JSON document, keeping object key order.
func parseJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected data after the top-level JSON value")
	}
	return v, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := newObj()
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k := kt.(string)
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				if o.Has(k) {
					return nil, fmt.Errorf("duplicate key %q", k)
				}
				o.Set(k, v)
			}
			_, err := dec.Token() // '}'
			return o, err
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			_, err := dec.Token() // ']'
			return arr, err
		}
		return nil, fmt.Errorf("unexpected delimiter %v", t)
	default:
		return t, nil
	}
}

// resolvePointer resolves a local JSON reference such as "#/components/schemas/Account".
func resolvePointer(root *Obj, ref string) any {
	if !strings.HasPrefix(ref, "#/") {
		return nil
	}
	var cur any = root
	for _, tok := range strings.Split(ref[2:], "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		o, ok := cur.(*Obj)
		if !ok {
			return nil
		}
		cur = o.Get(tok)
		if cur == nil {
			return nil
		}
	}
	return cur
}

// refName returns the last segment of a reference, which is the referenced type's name.
func refName(ref string) string {
	if ref == "" {
		return ""
	}
	return ref[strings.LastIndex(ref, "/")+1:]
}
