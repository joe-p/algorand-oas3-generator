package swift

import (
	"fmt"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/model"
)

const (
	paramsArg = "params"
	rawMember = "raw"
)

// clientMethods are the client's own methods/properties, which an operation cannot be named.
var clientMethods = map[string]bool{"init": true, "transport": true}

// reservedNames are Swift standard library types, Foundation types used by the runtime, and
// runtime types that generated code refers to; a declaration with one of these names would
// shadow it or cause ambiguity.
var reservedNames = map[string]bool{
	// Swift standard library & Foundation.
	"Any": true, "AnyObject": true, "Array": true, "Bool": true, "Character": true,
	"ClosedRange": true, "Codable": true, "Collection": true, "Comparable": true,
	"CustomDebugStringConvertible": true, "CustomStringConvertible": true, "Data": true,
	"Decodable": true, "Dictionary": true, "Double": true, "Encodable": true, "Equatable": true,
	"Error": true, "Float": true, "Hashable": true, "Hasher": true, "Int": true, "Int8": true,
	"Int16": true, "Int32": true, "Int64": true, "Never": true, "Optional": true, "Protocol": true,
	"Range": true, "Result": true, "Self": true, "Sendable": true, "Sequence": true, "Set": true,
	"StaticString": true, "String": true, "Substring": true, "Type": true, "UInt": true,
	"UInt8": true, "UInt16": true, "UInt32": true, "UInt64": true, "URL": true,
	"URLRequest": true, "URLResponse": true, "URLSession": true, "Void": true,
	// AlgorandProtocol runtime.
	"Wire": true, "WireDefault": true, "WireKey": true, "WireValue": true, "WireFormat": true,
	"WireContext": true, "WireError": true, "WireObject": true, "WireObjectBuilder": true,
	"QueryValue": true, "Bytes": true, "ByteString": true, "ByteLength": true,
	"ByteLength32": true, "FixedBytes": true, "Bytes32": true, "Address": true,
	"BlockHash": true, "Sha512_256Digest": true, "TransactionId": true, "ParseError": true,
	"OpenEnum": true, "UnknownValue": true, "ProtocolError": true, "HashId": true,
	"SigScheme": true, "AlgorandHashable": true,
	// AlgorandHTTP runtime.
	"HTTPMethod": true, "HTTPRequest": true, "HTTPResponse": true, "HTTPTransport": true,
	"APIError": true, "ClientError": true, "QueryItems": true, "URLSessionTransport": true,
	"URLSessionTransportError": true,
}

// validTypeName reports whether a declaration can have the given name.
func validTypeName(name string) bool {
	return identRE.MatchString(name) && !reservedNames[name] && !swiftKeywords[name] && !unbacktickable[name]
}

// swiftConfig returns the language-neutral model builder configuration for Swift.
func swiftConfig() model.Config {
	return model.Config{
		TypeRenames:    typeRenames,
		MemberRenames:  memberRenames,
		MemberName:     func(goName string) string { return ident(lowerCamel(goName)) },
		MethodName:     func(pascal string) string { return ident(lowerCamel(pascal)) },
		EnumVariant:    enumCaseName,
		UnionVariant:   enumCaseName,
		UnknownVariant: unknownVariant,
		RawMember:      rawMember,
		ParamsArg:      paramsArg,
		ClientMethods:  clientMethods,
		ValidIdent:     validIdent,
		ValidTypeName:  validTypeName,
		FileKey:        strings.ToLower,
		CheckRecursion: true,
	}
}

// swiftType formats a language-neutral model.Type as a Swift type string.
func swiftType(t model.Type) string {
	switch t.Kind {
	case model.TypeUint64:
		return "UInt64"
	case model.TypeInt64:
		return "Int64"
	case model.TypeUint32:
		return "UInt32"
	case model.TypeInt32:
		return "Int32"
	case model.TypeUint16:
		return "UInt16"
	case model.TypeUint8:
		return "UInt8"
	case model.TypeFloat64:
		return "Double"
	case model.TypeBool:
		return "Bool"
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
		if t.Length == 32 {
			return "Bytes32"
		}
		return fmt.Sprintf("FixedBytes<ByteLength%d>", t.Length)
	case model.TypeRawBytes:
		return "[UInt8]"
	case model.TypeWireValue:
		return "WireValue"
	case model.TypeArray:
		return "[" + swiftType(*t.Elem) + "]"
	case model.TypeMap:
		return "[" + swiftType(*t.Key) + ": " + swiftType(*t.Elem) + "]"
	case model.TypeNamed:
		return t.Name
	default:
		panic(fmt.Sprintf("unknown type kind %d", t.Kind))
	}
}

// swiftDefault returns the Swift default/zero expression for a model.Type.
func swiftDefault(t model.Type) string {
	switch t.Kind {
	case model.TypeUint64, model.TypeInt64, model.TypeUint32, model.TypeInt32, model.TypeUint16, model.TypeUint8:
		return "0"
	case model.TypeFloat64:
		return "0.0"
	case model.TypeBool:
		return "false"
	case model.TypeString:
		return `""`
	case model.TypeByteString:
		return "ByteString()"
	case model.TypeAddress, model.TypeBlockHash, model.TypeDigest, model.TypeFixedBytes:
		return ".zero"
	case model.TypeBytes:
		return "Bytes()"
	case model.TypeRawBytes, model.TypeArray:
		return "[]"
	case model.TypeMap:
		return "[:]"
	case model.TypeWireValue:
		return ".null"
	case model.TypeNamed:
		return ".wireZero"
	default:
		panic(fmt.Sprintf("unknown type kind %d", t.Kind))
	}
}
