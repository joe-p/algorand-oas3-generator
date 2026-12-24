package rust

import (
	"fmt"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
)

// paramsArg is the name of the argument that holds an operation's optional parameters.
const paramsArg = "params"

// rawMember is the name of the field of a taggedDecl's Unknown case that holds the map's entries
// other than the tag.
const rawMember = "raw"

// clientMethods are the client's own methods, which an operation cannot be named.
var clientMethods = map[string]bool{"new": true, "with_transport": true, "transport": true}

// reservedNames are the types that generated code refers to, the runtime's types, and the
// standard prelude's common names; a declaration with one of these names would shadow it or
// make a glob import ambiguous.
var reservedNames = map[string]bool{
	// The standard library.
	"Option": true, "Result": true, "Some": true, "None": true, "Ok": true, "Err": true,
	"String": true, "Vec": true, "Default": true, "Clone": true, "Copy": true, "Debug": true,
	"PartialEq": true, "Eq": true, "PartialOrd": true, "Ord": true, "Hash": true, "Send": true,
	"Sync": true, "Sized": true, "Into": true, "From": true, "ToString": true, "ToOwned": true,
	"AsRef": true, "Iterator": true, "Drop": true, "Fn": true, "FnMut": true, "FnOnce": true,
	"BTreeMap": true, "Arc": true, "Cow": true, "Self": true, "Box": true,
	// Too vague for a crate's top level; an inline enum of a "type" property takes its
	// fallback name, the owner's name followed by "Type".
	"Type": true,
	// algorand-protocol's runtime.
	"Wire": true, "WireKey": true, "WireValue": true, "WireFormat": true, "WireContext": true,
	"WireError": true, "WireObject": true, "WireObjectBuilder": true, "QueryValue": true,
	"Bytes": true, "ByteString": true, "Address": true, "BlockHash": true,
	"Sha512_256Digest": true, "TransactionId": true,
	// algorand-http's runtime.
	"HttpRequest": true, "HttpResponse": true, "HttpTransport": true, "BoxFuture": true,
	"TransportError": true, "Error": true, "ApiError": true, "ApiRequest": true,
	"QueryItems": true, "ReqwestTransport": true, "Method": true, "ParseError": true,
	"UnknownValue": true, "OpenEnum": true,
}

// validTypeName reports whether a declaration can have the given name: it must be an identifier
// that does not shadow a type that the generated code uses.
func validTypeName(name string) bool {
	return identRE.MatchString(name) && !reservedNames[name] && !rustKeywords[name] && !unrawable[name]
}

// rustConfig returns the language-neutral model builder configuration for Rust.
func rustConfig() model.Config {
	return model.Config{
		TypeRenames:    typeRenames,
		MemberRenames:  memberRenames,
		MemberName:     func(goName string) string { return ident(snake(goName)) },
		MethodName:     func(pascal string) string { return ident(snake(pascal)) },
		EnumVariant:    enumVariantName,
		UnionVariant:   upperCamel,
		UnknownVariant: unknownVariant,
		RawMember:      rawMember,
		ParamsArg:      paramsArg,
		ClientMethods:  clientMethods,
		ValidIdent:     validIdent,
		ValidTypeName:  validTypeName,
		FileKey:        snake,
		CheckRecursion: true,
	}
}

// rustType formats a language-neutral model.Type as a Rust type string.
func rustType(t model.Type) string {
	switch t.Kind {
	case model.TypeUint64:
		return "u64"
	case model.TypeInt64:
		return "i64"
	case model.TypeUint32:
		return "u32"
	case model.TypeInt32:
		return "i32"
	case model.TypeUint16:
		return "u16"
	case model.TypeUint8:
		return "u8"
	case model.TypeFloat64:
		return "f64"
	case model.TypeBool:
		return "bool"
	case model.TypeString:
		return "String"
	case model.TypeByteString:
		return "ByteString"
	case model.TypeAddress:
		return "Address"
	case model.TypeBlockHash:
		return "BlockHash"
	case model.TypeDigest:
		return "Sha512_256Digest"
	case model.TypeBytes:
		return "Bytes"
	case model.TypeFixedBytes:
		return fmt.Sprintf("[u8; %d]", t.Length)
	case model.TypeRawBytes:
		return "Vec<u8>"
	case model.TypeWireValue:
		return "WireValue"
	case model.TypeArray:
		return "Vec<" + rustType(*t.Elem) + ">"
	case model.TypeMap:
		return "BTreeMap<" + rustType(*t.Key) + ", " + rustType(*t.Elem) + ">"
	case model.TypeNamed:
		return t.Name
	default:
		panic(fmt.Sprintf("unknown type kind %d", t.Kind))
	}
}
