// Package python generates py-algorand-sdk's algosdk/v2client/models: one module per model,
// in the style of the openapi-generator output that the SDK has shipped (openapi_types,
// attribute_map, properties, dictify), and an __init__.py that exports them all.
//
// Both APIs write to the same directory, so a model defined by algod and indexer, such as
// Account, is the union of both definitions: algod's properties, then the properties only
// indexer has. A property in both keeps algod's type and description. The SDK's existing
// models were generated from algod, so this keeps every attribute they have.
package python

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/joe-p/algorand-oas3-generator/internal/spec"
)

// pyHandWritten lists modules in the models directory that are maintained by hand, and
// pySkipModels the models those modules define instead of the generator.
var (
	pyHandWritten = map[string]bool{"simulate_request.py": true}
	pySkipModels  = map[string]bool{
		"SimulateRequest":                 true,
		"SimulateRequestTransactionGroup": true,
		"SimulateTraceConfig":             true,
	}
)

// pyHandWrittenInit is the __init__.py import of the hand-written models.
const pyHandWrittenInit = `from algosdk.v2client.models.simulate_request import (
    SimulateRequest,
    SimulateRequestTransactionGroup,
    SimulateTraceConfig,
)
`

var pyHandWrittenExports = []string{"SimulateRequest", "SimulateRequestTransactionGroup", "SimulateTraceConfig"}

// pyCompat keeps the generated models compatible with the models the SDK shipped before.
type pyCompat struct {
	// legacyParams lists, for each model, its constructor's parameters in their original order.
	// Callers may pass them positionally, so they stay first and in this order. Every other
	// parameter is keyword-only, so that properties added to the spec later never shift
	// positional parameters.
	legacyParams map[string][]string
	// retiredProps lists properties of legacy models that the spec no longer has, keyed by
	// "Model.attribute". The models keep them so that code using them still runs.
	retiredProps map[string]pyProp
}

var pySDKCompat = pyCompat{legacyParams: pyLegacyParams, retiredProps: pyRetiredProps}

// pyLegacyParams lists, for each model the SDK shipped before this generator, its constructor's
// parameters in their original order; see pyCompat.legacyParams.
var pyLegacyParams = map[string][]string{
	"Account": {"address", "amount", "amount_without_pending_rewards", "apps_local_state",
		"apps_total_schema", "assets", "created_apps", "created_assets", "participation",
		"pending_rewards", "reward_base", "rewards", "round", "status", "sig_type", "auth_addr"},
	"AccountParticipation": {"selection_participation_key", "vote_first_valid", "vote_key_dilution",
		"vote_last_valid", "vote_participation_key", "state_proof_key"},
	"Application":            {"id", "params"},
	"ApplicationLocalState":  {"id", "schema", "key_value"},
	"ApplicationParams":      {"creator", "approval_program", "clear_state_program", "local_state_schema", "global_state_schema", "global_state", "version"},
	"ApplicationStateSchema": {"num_uint", "num_byte_slice"},
	"Asset":                  {"index", "params"},
	"AssetHolding":           {"amount", "asset_id", "creator", "is_frozen"},
	"AssetParams": {"clawback", "creator", "decimals", "default_frozen", "freeze", "manager",
		"metadata_hash", "name", "reserve", "total", "unit_name", "url"},
	"TealKeyValue": {"key", "value"},
	"TealValue":    {"type", "bytes", "uint"},
}

// pyRetiredProps lists the SDK's retired properties; see pyCompat.retiredProps.
var pyRetiredProps = map[string]pyProp{
	"AssetHolding.creator": {
		TypeDef: spec.TypeDef{PropertyName: "creator", Doc: "Address that created this asset. This is the address where the parameters for this asset can be found, and also the address where unwanted asset units can be sent in the worst case."},
		Attr:    "creator",
		PyType:  "str",
	},
}

const pyLineLength = 79

// pyReserved lists names a model attribute cannot have: Python keywords and the model's own
// methods and class attributes.
var pyReserved = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true, "assert": true,
	"async": true, "await": true, "break": true, "class": true, "continue": true, "def": true,
	"del": true, "elif": true, "else": true, "except": true, "finally": true, "for": true,
	"from": true, "global": true, "if": true, "import": true, "in": true, "is": true,
	"lambda": true, "nonlocal": true, "not": true, "or": true, "pass": true, "raise": true,
	"return": true, "try": true, "while": true, "with": true, "yield": true,
	"self": true, "dictify": true, "to_str": true, "openapi_types": true, "attribute_map": true,
}

// pyModel is a model merged from one or both APIs.
type pyModel struct {
	Name  string
	Props []pyProp
	// Positional is the number of leading parameters callers may pass positionally.
	Positional int
}

type pyProp struct {
	spec.TypeDef
	Attr   string
	PyType string
}

// Generate generates py-algorand-sdk's algosdk/v2client/models in sdkDir from apis, algod
// before indexer.
func Generate(sdkDir string, apis []*spec.API) error {
	dir := filepath.Join(sdkDir, "algosdk", "v2client", "models")
	files, err := genPython(spec.ShareModels(apis, spec.FirstType), pySDKCompat)
	if err != nil {
		return err
	}
	// With both specs, remove previously generated modules, so modules for removed models go
	// away. With one, keep them: the other API may still define them.
	if len(apis) == 2 {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if name := e.Name(); !e.IsDir() && strings.HasSuffix(name, ".py") && !pyHandWritten[name] {
				if err := os.Remove(filepath.Join(dir, name)); err != nil {
					return err
				}
			}
		}
	} else {
		// Export the models of the modules kept from an earlier run too.
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		all := map[string]string{}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".py") || pyHandWritten[name] || name == "__init__.py" {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return err
			}
			all[name] = string(data)
		}
		for name, src := range files {
			all[name] = src
		}
		files["__init__.py"] = pyInit(all)
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// genPython returns the generated modules by file name. apis are merged in order.
func genPython(apis []*spec.API, compat pyCompat) (map[string]string, error) {
	models, err := mergePyModels(apis, compat)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, m := range models {
		files[pySnake(m.Name)+".py"] = genPyModel(m)
	}
	files["__init__.py"] = pyInit(files)
	return files, nil
}

func mergePyModels(apis []*spec.API, compat pyCompat) ([]*pyModel, error) {
	byName := map[string]*pyModel{}
	var names []string
	for _, api := range apis {
		for _, def := range api.Models {
			if pySkipModels[def.Name] {
				continue
			}
			m := byName[def.Name]
			if m == nil {
				m = &pyModel{Name: def.Name}
				byName[def.Name] = m
				names = append(names, def.Name)
			}
			for _, p := range def.Props {
				if m.has(p.PropertyName) {
					continue
				}
				t, err := pyType(p)
				if err != nil {
					return nil, fmt.Errorf("model %s: %w", def.Name, err)
				}
				m.Props = append(m.Props, pyProp{TypeDef: p, Attr: pySnake(p.PropertyName), PyType: t})
			}
		}
	}
	sort.Strings(names)

	var out []*pyModel
	for _, name := range names {
		m := byName[name]
		sort.SliceStable(m.Props, func(i, j int) bool { return m.Props[i].PropertyName < m.Props[j].PropertyName })
		// Legacy parameters come first, in their original order.
		legacy := compat.legacyParams[name]
		var ordered []pyProp
		for _, attr := range legacy {
			if i := m.index(attr); i >= 0 {
				ordered = append(ordered, m.Props[i])
			} else if p, ok := compat.retiredProps[name+"."+attr]; ok {
				ordered = append(ordered, p)
			} else {
				return nil, fmt.Errorf("model %s: the spec no longer has property %q, which the SDK's model has", name, attr)
			}
		}
		for _, p := range m.Props {
			if !spec.Contains(legacy, p.Attr) {
				ordered = append(ordered, p)
			}
		}
		m.Props = ordered
		m.Positional = len(legacy)

		seen := map[string]bool{}
		for _, p := range m.Props {
			if pyReserved[p.Attr] || !pyIdentRE.MatchString(p.Attr) {
				return nil, fmt.Errorf("model %s: property %q has attribute name %q, which cannot be used", name, p.PropertyName, p.Attr)
			}
			if seen[p.Attr] {
				return nil, fmt.Errorf("model %s: two properties have attribute name %q", name, p.Attr)
			}
			seen[p.Attr] = true
		}
		out = append(out, m)
	}
	return out, nil
}

var pyIdentRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func (m *pyModel) has(propertyName string) bool {
	for _, p := range m.Props {
		if p.PropertyName == propertyName {
			return true
		}
	}
	return false
}

func (m *pyModel) index(attr string) int {
	for i, p := range m.Props {
		if p.Attr == attr {
			return i
		}
	}
	return -1
}

var (
	pySnakeAcronymRE = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
	pySnakeWordRE    = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	pySnakeSepRE     = regexp.MustCompile(`[^A-Za-z0-9]+`)
)

// pySnake converts a model or property name to snake case, as openapi-generator does:
// "ApplicationKVStorage" becomes "application_kv_storage" and "amount-without-pending-rewards"
// becomes "amount_without_pending_rewards".
func pySnake(s string) string {
	s = pySnakeAcronymRE.ReplaceAllString(s, "${1}_${2}")
	s = pySnakeWordRE.ReplaceAllString(s, "${1}_${2}")
	s = pySnakeSepRE.ReplaceAllString(s, "_")
	return strings.ToLower(s)
}

// pyType returns the openapi_types entry of a property.
func pyType(p spec.TypeDef) (string, error) {
	if p.Type == "array" {
		elem := p.ArrayType
		if elem == "" {
			elem = "object"
		}
		return "list[" + pyScalar(elem) + "]", nil
	}
	if p.Type != "" {
		return pyScalar(p.Type), nil
	}
	if p.RefType != "" {
		return p.RefType, nil
	}
	return "", fmt.Errorf("unhandled type for %q: ref=%q type=%q arrayType=%q", p.PropertyName, p.RefType, p.Type, p.ArrayType)
}

// pyScalar maps an OpenAPI type to its openapi-generator Python type. Other names are models.
func pyScalar(t string) string {
	switch t {
	case "integer":
		return "int"
	case "number":
		return "float"
	case "string", "binary":
		return "str"
	case "boolean":
		return "bool"
	case "object":
		return "object"
	}
	return t
}

// pyDoc returns a description as one docstring line. Like openapi-generator, it escapes
// backslashes and replaces each newline with a space.
func pyDoc(doc string) string {
	doc = strings.ReplaceAll(doc, `\`, `\\`)
	doc = strings.ReplaceAll(doc, `"""`, `\"\"\"`)
	doc = strings.ReplaceAll(doc, "\r", "")
	doc = strings.ReplaceAll(doc, "\n", " ")
	return strings.TrimSpace(doc)
}

// pyBracket lays out a bracketed list as black does for a collection literal or a function
// definition: on one line if it fits, otherwise one item per line with a trailing comma.
func pyBracket(indent, open string, items []string, close string) string {
	one := indent + open + strings.Join(items, ", ") + close
	if len(items) == 0 || pyWidth(one) <= pyLineLength {
		return one + "\n"
	}
	var b strings.Builder
	b.WriteString(indent + open + "\n")
	for _, it := range items {
		b.WriteString(indent + "    " + it + ",\n")
	}
	b.WriteString(indent + close + "\n")
	return b.String()
}

// pyDef lays out a function definition or call as black does: on one line if it fits, otherwise
// with the arguments on their own line, otherwise one argument per line with a trailing comma.
func pyDef(indent, open string, items []string, close string) string {
	one := indent + open + strings.Join(items, ", ") + close
	if pyWidth(one) <= pyLineLength {
		return one + "\n"
	}
	body := indent + "    " + strings.Join(items, ", ")
	if len(items) > 1 && pyWidth(body) <= pyLineLength {
		return indent + open + "\n" + body + "\n" + indent + close + "\n"
	}
	return pyBracket(indent, open, items, close)
}

// pyAssign lays out an assignment as black does, wrapping a long right-hand side in
// parentheses.
func pyAssign(indent, target, value string) string {
	one := indent + target + " = " + value
	if pyWidth(one) <= pyLineLength {
		return one + "\n"
	}
	return indent + target + " = (\n" + indent + "    " + value + "\n" + indent + ")\n"
}

// pyWidth counts a line's characters as black does.
func pyWidth(s string) int { return len([]rune(s)) }

func pyQuote(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func genPyModel(m *pyModel) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	w("# coding: utf-8\n\n\nimport pprint\n\n\nclass %s(object):\n", m.Name)
	w(`    """
    Attributes:
      openapi_types (dict): The key is attribute name
                            and the value is attribute type.
      attribute_map (dict): The key is attribute name
                            and the value is json key in definition.
    """

`)
	var types, attrs, params []string
	for i, p := range m.Props {
		types = append(types, pyQuote(p.Attr)+": "+pyQuote(p.PyType))
		attrs = append(attrs, pyQuote(p.Attr)+": "+pyQuote(p.PropertyName))
		if i == m.Positional {
			params = append(params, "*")
		}
		params = append(params, p.Attr+"=None")
	}
	b.WriteString(pyBracket("    ", "openapi_types = {", types, "}"))
	b.WriteString("\n")
	b.WriteString(pyBracket("    ", "attribute_map = {", attrs, "}"))
	b.WriteString("\n")
	b.WriteString(pyDef("    ", "def __init__(", append([]string{"self"}, params...), "):  # noqa: E501"))
	w("        \"\"\"%s - a model defined in OpenAPI\"\"\"  # noqa: E501\n", m.Name)
	if len(m.Props) > 0 {
		b.WriteString("\n")
	}
	for _, p := range m.Props {
		w("        self._%s = None\n", p.Attr)
	}
	if len(m.Props) > 0 {
		b.WriteString("\n")
	}
	for _, p := range m.Props {
		// An enum's setter rejects None, so it is set only when given.
		if p.Required && len(p.Enum) == 0 {
			b.WriteString(pyAssign("        ", "self."+p.Attr, p.Attr))
		} else {
			w("        if %s is not None:\n", p.Attr)
			b.WriteString(pyAssign("            ", "self."+p.Attr, p.Attr))
		}
	}

	for _, p := range m.Props {
		doc := pyDoc(p.Doc)
		docLine := ""
		if doc != "" {
			docLine = "        " + doc + "  # noqa: E501"
		}
		w(`
    @property
    def %[1]s(self):
        """Gets the %[1]s of this %[2]s.  # noqa: E501

%[3]s

        :return: The %[1]s of this %[2]s.  # noqa: E501
        :rtype: %[4]s
        """
        return self._%[1]s

    @%[1]s.setter
%[5]s        """Sets the %[1]s of this %[2]s.

%[3]s

        :param %[1]s: The %[1]s of this %[2]s.  # noqa: E501
        :type %[1]s: %[4]s
        """
`, p.Attr, m.Name, docLine, p.PyType, pyDef("    ", "def "+p.Attr+"(", []string{"self", p.Attr}, "):"))
		if len(p.Enum) > 0 && p.Type != "array" {
			var vals []string
			for _, v := range p.Enum {
				if p.Type == "integer" || p.Type == "number" {
					vals = append(vals, v)
				} else {
					vals = append(vals, pyQuote(v))
				}
			}
			b.WriteString(pyBracket("        ", "allowed_values = [", vals, "]  # noqa: E501"))
			w(`        if %[1]s not in allowed_values:  # noqa: E501
            raise ValueError(
                "Invalid value for `+"`%[1]s`"+` ({0}), must be one of {1}".format(  # noqa: E501
                    %[1]s, allowed_values
                )
            )
`, p.Attr)
		}
		b.WriteString("\n" + pyAssign("        ", "self._"+p.Attr, p.Attr))
	}

	isInstance := pyDef("        ", "if not isinstance(", []string{"other", m.Name}, "):")
	w(`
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
        """For `+"`print` and `pprint`"+`"""
        return self.to_str()

    def __eq__(self, other):
        """Returns true if both objects are equal"""
%[2]s            return False

        return self.dictify() == other.dictify()

    def __ne__(self, other):
        """Returns true if both objects are not equal"""
%[2]s            return True

        return self.dictify() != other.dictify()
`, m.Name, isInstance)
	return b.String()
}

var pyClassRE = regexp.MustCompile(`(?m)^class (\w+)\(`)

// pyInit returns models/__init__.py, which exports the class of each module in files.
func pyInit(files map[string]string) string {
	type export struct{ module, class string }
	var exports []export
	for name, src := range files {
		if name == "__init__.py" {
			continue
		}
		module := strings.TrimSuffix(name, ".py")
		if m := pyClassRE.FindStringSubmatch(src); m != nil {
			exports = append(exports, export{module, m[1]})
		}
	}
	sort.Slice(exports, func(i, j int) bool { return exports[i].class < exports[j].class })

	var b strings.Builder
	b.WriteString(`# coding: utf-8

# flake8: noqa
"""
    Algorand REST API models.

    Generated by algorand-oas3-generator.
"""


from __future__ import absolute_import

# import models into model package
`)
	var names []string
	for _, e := range exports {
		line := fmt.Sprintf("from algosdk.v2client.models.%s import %s", e.module, e.class)
		if pyWidth(line) > pyLineLength {
			line = fmt.Sprintf("from algosdk.v2client.models.%s import (\n    %s,\n)", e.module, e.class)
		}
		b.WriteString(line + "\n")
		names = append(names, e.class)
	}
	b.WriteString(pyHandWrittenInit)
	names = append(names, pyHandWrittenExports...)
	b.WriteString("\n")
	var quoted []string
	for _, n := range names {
		quoted = append(quoted, pyQuote(n))
	}
	b.WriteString(pyBracket("", "__all__ = [", quoted, "]"))
	return b.String()
}
