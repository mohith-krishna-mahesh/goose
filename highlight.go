package main

import (
	"context"
	"strings"
	"unicode/utf8"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/bash"
	"github.com/smacker/go-tree-sitter/c"
	"github.com/smacker/go-tree-sitter/cpp"
	"github.com/smacker/go-tree-sitter/csharp"
	"github.com/smacker/go-tree-sitter/css"
	"github.com/smacker/go-tree-sitter/dockerfile"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/html"
	"github.com/smacker/go-tree-sitter/java"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/lua"
	markdown "github.com/smacker/go-tree-sitter/markdown/tree-sitter-markdown"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/ruby"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/sql"
	"github.com/smacker/go-tree-sitter/toml"
	"github.com/smacker/go-tree-sitter/typescript/tsx"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
	"github.com/smacker/go-tree-sitter/yaml"

	"github.com/mohith-krishna-mahesh/go-textkit/lang"
	"github.com/mohith-krishna-mahesh/go-textkit/token"
)

// Highlighter is Goose's Tree-Sitter implementation of the go-textkit
// highlight.Highlighter interface.
//
// The grammars and S-expression queries stay here, because they depend on cgo.
// What it returns is semantic: theme.go decides what a keyword looks like, so
// a GUI client could reuse the same spans with a different palette.
type Highlighter struct {
	id      lang.ID
	parser  *sitter.Parser
	tree    *sitter.Tree
	query   *sitter.Query
	grammar *sitter.Language
	file    string
}

const goHighlightQuery = `
[
  "break" "case" "chan" "const" "continue" "default" "defer" "else"
  "fallthrough" "for" "func" "go" "goto" "if" "import" "interface"
  "map" "package" "range" "return" "select" "struct" "switch" "type" "var"
] @keyword

[
  (true)
  (false)
  (nil)
  (iota)
] @constant.builtin

(type_identifier) @type
(package_identifier) @type

(field_identifier) @field
(parameter_declaration name: (identifier) @variable.parameter)

(function_declaration name: (identifier) @function)
(method_declaration name: (field_identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (selector_expression field: (field_identifier) @function))

(interpreted_string_literal) @string
(raw_string_literal) @string
(rune_literal) @string
(escape_sequence) @constant

(int_literal) @number
(float_literal) @number
(imaginary_literal) @number

(comment) @comment

[
  "+" "-" "*" "/" "%" "&" "|" "^" "<<" ">>" "&^"
  "+=" "-=" "*=" "/=" "%=" "&=" "|=" "^=" "<<=" ">>=" "&^="
  "&&" "||" "<-" "++" "--" "==" "<" ">" "=" "!" "!=" "<=" ">=" ":="
] @operator
`

const pyHighlightQuery = `
[
  "and" "as" "assert" "async" "await" "break" "class" "continue" "def"
  "del" "elif" "else" "except" "finally" "for" "from" "global" "if"
  "import" "in" "is" "lambda" "nonlocal" "not" "or" "pass" "raise"
  "return" "try" "while" "with" "yield" "match" "case"
] @keyword

[
  (true)
  (false)
  (none)
] @constant.builtin

(parameters (identifier) @variable.parameter)
(default_parameter name: (identifier) @variable.parameter)
(attribute attribute: (identifier) @field)

(function_definition name: (identifier) @function)
(call function: (identifier) @function)
(call function: (attribute attribute: (identifier) @function))
(class_definition name: (identifier) @type)
(decorator) @attribute

(string) @string
(integer) @number
(float) @number
(comment) @comment

[
  "+" "-" "*" "/" "%" "**" "//" "@"
  "==" "!=" "<" "<=" ">" ">="
  "=" "+=" "-=" "*=" "/=" "%=" "**=" "//="
  "&" "|" "^" "~" "<<" ">>"
  "->"
] @operator
`

const jsHighlightQuery = `
[
  "as" "async" "await" "break" "case" "catch" "class" "const" "continue"
  "debugger" "default" "delete" "do" "else" "export" "extends" "finally"
  "for" "from" "function" "get" "if" "import" "in" "instanceof" "let"
  "new" "of" "return" "set" "static" "switch" "target" "throw" "try"
  "typeof" "var" "void" "while" "with" "yield"
] @keyword

[
  (true)
  (false)
  (null)
  (undefined)
] @constant.builtin

(property_identifier) @field
(class_declaration name: (identifier) @type)

(function_declaration name: (identifier) @function)
(method_definition name: (property_identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (member_expression property: (property_identifier) @function))

(string) @string
(template_string) @string
(regex) @string
(number) @number
(comment) @comment

(jsx_element (jsx_opening_element name: (_) @tag))
(jsx_closing_element name: (_) @tag)
(jsx_self_closing_element name: (_) @tag)
(jsx_attribute (property_identifier) @attribute)

[
  "=" "==" "===" "!=" "!==" "<" "<=" ">" ">="
  "+" "-" "*" "/" "%" "**" "++" "--"
  "&&" "||" "??" "!" "~" "&" "|" "^" "<<" ">>" ">>>"
  "+=" "-=" "*=" "/=" "%=" "**="
  "=>" "?" ":"
] @operator
`

const tsHighlightQuery = `
[
  "as" "async" "await" "break" "case" "catch" "class" "const" "continue"
  "debugger" "default" "delete" "do" "else" "export" "extends" "finally"
  "for" "from" "function" "get" "if" "import" "in" "instanceof" "let"
  "new" "of" "return" "set" "static" "switch" "target" "throw" "try"
  "typeof" "var" "void" "while" "with" "yield"
  "interface" "type" "namespace" "module" "declare" "abstract" "enum"
  "implements" "private" "protected" "public" "readonly" "override"
] @keyword

[
  (true)
  (false)
  (null)
  (undefined)
] @constant.builtin

(property_identifier) @field

(function_declaration name: (identifier) @function)
(method_definition name: (property_identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (member_expression property: (property_identifier) @function))

(type_identifier) @type
(predefined_type) @type
(class_declaration name: (type_identifier) @type)
(interface_declaration name: (type_identifier) @type)
(enum_declaration name: (identifier) @type)

(string) @string
(template_string) @string
(number) @number
(comment) @comment

[
  "=" "==" "===" "!=" "!==" "<" "<=" ">" ">="
  "+" "-" "*" "/" "%" "**" "++" "--"
  "&&" "||" "??" "!" "~" "&" "|" "^" "<<" ">>" ">>>"
  "+=" "-=" "*=" "/=" "%=" "**="
  "=>" "?" ":"
] @operator
`

const tsxHighlightQuery = `
[
  "as" "async" "await" "break" "case" "catch" "class" "const" "continue"
  "debugger" "default" "delete" "do" "else" "export" "extends" "finally"
  "for" "from" "function" "get" "if" "import" "in" "instanceof" "let"
  "new" "of" "return" "set" "static" "switch" "target" "throw" "try"
  "typeof" "var" "void" "while" "with" "yield"
  "interface" "type" "namespace" "module" "declare" "abstract" "enum"
  "implements" "private" "protected" "public" "readonly" "override"
] @keyword

[
  (true)
  (false)
  (null)
  (undefined)
] @constant.builtin

(property_identifier) @field

(function_declaration name: (identifier) @function)
(method_definition name: (property_identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (member_expression property: (property_identifier) @function))

(type_identifier) @type
(predefined_type) @type

(string) @string
(template_string) @string
(number) @number
(comment) @comment

(jsx_element (jsx_opening_element name: (_) @tag))
(jsx_closing_element name: (_) @tag)
(jsx_self_closing_element name: (_) @tag)
(jsx_attribute (property_identifier) @attribute)
`

const rustHighlightQuery = `
[
  "as" "async" "await" "break" "const" "continue" "dyn" "else"
  "enum" "extern" "fn" "for" "if" "impl" "in" "let" "loop" "match"
  "mod" "move" "pub" "ref" "return" "static"
  "struct" "trait" "type" "unsafe" "use" "where" "while"
] @keyword

(mutable_specifier) @keyword

[
  (boolean_literal)
  (self)
] @constant.builtin

(field_identifier) @field

(function_item name: (identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (field_expression field: (field_identifier) @function))
(macro_invocation macro: (identifier) @function)

(type_identifier) @type
(primitive_type) @type

(string_literal) @string
(raw_string_literal) @string
(char_literal) @string

(integer_literal) @number
(float_literal) @number

(line_comment) @comment
(block_comment) @comment
(attribute_item) @attribute

[
  "+" "-" "*" "/" "%" "^" "!" "&" "|" "&&" "||" "<<" ">>"
  "+=" "-=" "*=" "/=" "%=" "^=" "&=" "|=" "<<=" ">>="
  "=" "==" "!=" "<" "<=" ">" ">="
  "->" "=>" "::" ".." "..="
] @operator
`

const cHighlightQuery = `
[
  "auto" "break" "case" "const" "continue" "default" "do" "else"
  "enum" "extern" "for" "goto" "if" "inline" "register" "restrict"
  "return" "sizeof" "static" "struct" "switch" "typedef" "union"
  "volatile" "while"
] @keyword

[
  (true)
  (false)
  (null)
] @constant.builtin

(field_identifier) @field

(function_declarator declarator: (identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (field_expression field: (field_identifier) @function))

(type_identifier) @type
(primitive_type) @type

(string_literal) @string
(char_literal) @string
(system_lib_string) @string

(number_literal) @number

(comment) @comment
["#include" "#define"] @keyword

[
  "+" "-" "*" "/" "%" "++" "--"
  "==" "!=" "<" "<=" ">" ">="
  "&&" "||" "!" "~" "&" "|" "^" "<<" ">>"
  "=" "+=" "-=" "*=" "/=" "%=" "&=" "|=" "^=" "<<=" ">>="
  "->" "."
] @operator
`

const cppHighlightQuery = `
[
  "break" "case" "catch" "class" "constexpr" "continue" "decltype"
  "default" "delete" "do" "else" "enum" "explicit" "extern"
  "final" "for" "friend" "goto" "if" "inline" "mutable" "namespace"
  "new" "noexcept" "operator" "override" "private" "protected" "public"
  "register" "return" "sizeof" "static" "struct" "switch" "template"
  "throw" "try" "typedef" "typename" "union" "using"
  "volatile" "while"
] @keyword

(this) @constant.builtin
(virtual_specifier) @keyword

[
  (true)
  (false)
  (null)
] @constant.builtin

(field_identifier) @field

(function_declarator declarator: (identifier) @function)
(call_expression function: (identifier) @function)
(call_expression function: (field_expression field: (field_identifier) @function))

(type_identifier) @type
(primitive_type) @type

(string_literal) @string
(char_literal) @string
(system_lib_string) @string

(number_literal) @number

(comment) @comment
["#include" "#define"] @keyword
`

const csharpHighlightQuery = `
[
  "abstract" "as" "base" "break" "case" "catch" "checked" "class" "const"
  "continue" "default" "delegate" "do" "else" "enum" "event" "explicit"
  "extern" "finally" "fixed" "for" "foreach" "goto" "if" "implicit"
  "in" "interface" "internal" "is" "lock" "namespace" "new" "operator"
  "out" "override" "params" "private" "protected" "public" "readonly"
  "ref" "return" "sealed" "sizeof" "stackalloc" "static" "struct"
  "switch" "this" "throw" "try" "typeof" "unchecked" "unsafe" "using"
  "virtual" "volatile" "while" "yield" "record"
] @keyword

[
  (boolean_literal)
  (null_literal)
] @constant.builtin

(method_declaration name: (identifier) @function)
(invocation_expression function: (identifier) @function)
(invocation_expression function: (member_access_expression name: (identifier) @function))

(predefined_type) @type

(string_literal) @string
(character_literal) @string
(integer_literal) @number
(real_literal) @number

(comment) @comment
`

const javaHighlightQuery = `
[
  "abstract" "assert" "break" "case" "catch" "class" "continue"
  "default" "do" "else" "enum" "extends" "final" "finally" "for"
  "if" "implements" "import" "instanceof" "interface" "native" "new"
  "package" "private" "protected" "public" "return" "static" "strictfp"
  "switch" "synchronized" "throw" "throws" "transient"
  "try" "volatile" "while" "record"
] @keyword

(this) @constant.builtin
(super) @keyword

[
  (true)
  (false)
  (null_literal)
] @constant.builtin

(method_declaration name: (identifier) @function)
(method_invocation name: (identifier) @function)

(type_identifier) @type
(integral_type) @type
(floating_point_type) @type
(boolean_type) @type
(void_type) @type

(field_access field: (identifier) @field)

(string_literal) @string
(character_literal) @string
(decimal_integer_literal) @number
(hex_integer_literal) @number

(line_comment) @comment
(block_comment) @comment
(marker_annotation name: (identifier) @attribute)
`

const rubyHighlightQuery = `
[
  "alias" "and" "begin" "break" "case" "class" "def" "defined?" "do"
  "else" "elsif" "end" "ensure" "for" "if" "in" "module" "next" "not"
  "or" "redo" "rescue" "retry" "return" "then" "undef"
  "unless" "until" "when" "while" "yield"
] @keyword

(super) @keyword

[
  (true)
  (false)
  (nil)
  (self)
] @constant.builtin

(method name: (identifier) @function)
(call method: (identifier) @function)

(constant) @type
(class name: (constant) @type)
(module name: (constant) @type)

(string) @string
(simple_symbol) @string
(integer) @number
(float) @number

(comment) @comment
(instance_variable) @field
(class_variable) @field
`

const bashHighlightQuery = `
[
  "case" "do" "done" "elif" "else" "esac" "export" "fi" "for"
  "function" "if" "in" "select" "then" "unset" "until" "while"
] @keyword

(string) @string
(raw_string) @string
(number) @number
(comment) @comment
(command_name) @function
(variable_name) @variable
`

const htmlHighlightQuery = `
(tag_name) @tag
(erroneous_end_tag_name) @tag
(attribute_name) @attribute
(attribute_value) @string
(quoted_attribute_value) @string
(comment) @comment
(doctype) @keyword
`

const cssHighlightQuery = `
(tag_name) @tag
(class_name) @type
(id_name) @type
(property_name) @field
(string_value) @string
(color_value) @number
(integer_value) @number
(float_value) @number
(comment) @comment
(keyword_query) @keyword
`

const yamlHighlightQuery = `
(comment) @comment
(string_scalar) @string
(double_quote_scalar) @string
(single_quote_scalar) @string
(integer_scalar) @number
(float_scalar) @number
(boolean_scalar) @constant.builtin
(null_scalar) @constant.builtin
(block_mapping_pair key: (flow_node) @field)
(flow_pair key: (flow_node) @field)
`

const tomlHighlightQuery = `
(comment) @comment
(string) @string
(integer) @number
(float) @number
(boolean) @constant.builtin
(table (bare_key) @type)
(pair (bare_key) @field)
`

const markdownHighlightQuery = `
(atx_heading) @type
(atx_h1_marker) @keyword
(atx_h2_marker) @keyword
(atx_h3_marker) @keyword
(atx_h4_marker) @keyword
(atx_h5_marker) @keyword
(atx_h6_marker) @keyword
(fenced_code_block_delimiter) @keyword
(info_string) @keyword
(code_fence_content) @string
(block_quote) @comment
`

const dockerfileHighlightQuery = `
[
  "FROM" "RUN" "CMD" "ENV" "EXPOSE" "COPY"
  "ENTRYPOINT" "VOLUME" "USER" "WORKDIR" "ARG"
] @keyword
(image_name) @type
(comment) @comment
(double_quoted_string) @string
(unquoted_string) @string
`

const sqlHighlightQuery = `
(keyword_select) @keyword
(keyword_from) @keyword
(keyword_where) @keyword
(keyword_insert) @keyword
(keyword_into) @keyword
(keyword_values) @keyword
(keyword_update) @keyword
(keyword_set) @keyword
(keyword_delete) @keyword
(keyword_join) @keyword
(keyword_left) @keyword
(keyword_right) @keyword
(keyword_inner) @keyword
(keyword_outer) @keyword
(keyword_order) @keyword
(keyword_group) @keyword
(keyword_by) @keyword
(keyword_having) @keyword
(keyword_limit) @keyword
(keyword_create) @keyword
(keyword_table) @keyword
(keyword_drop) @keyword
(keyword_alter) @keyword
(keyword_as) @keyword
(keyword_and) @keyword
(keyword_or) @keyword
(keyword_not) @keyword
(keyword_in) @keyword
(keyword_is) @keyword
(keyword_null) @constant.builtin
(keyword_case) @keyword
(keyword_when) @keyword
(keyword_then) @keyword
(keyword_else) @keyword
(keyword_end) @keyword

(comment) @comment
(literal) @number
`

const luaHighlightQuery = `
(local) @keyword
(function_start) @keyword
(function_end) @keyword
(if_start) @keyword
(if_then) @keyword
(if_elseif) @keyword
(if_else) @keyword
(if_end) @keyword
(for_start) @keyword
(for_in) @keyword
(for_do) @keyword
(for_end) @keyword
(while_start) @keyword
(while_do) @keyword
(while_end) @keyword
(repeat_start) @keyword
(repeat_until) @keyword
"return" @keyword

(boolean) @constant.builtin
(nil) @constant.builtin

(function_statement name: (identifier) @function)
(function_call . (identifier) @function)

(comment) @comment
(string) @string
(number) @number
`

// grammarFor maps a language ID to the Tree-Sitter grammar and query Goose uses
// for it. Languages without a grammar here fall back to plain text.
func grammarFor(id lang.ID) (*sitter.Language, string) {
	switch id {
	case lang.Go:
		return golang.GetLanguage(), goHighlightQuery
	case lang.Python:
		return python.GetLanguage(), pyHighlightQuery
	case lang.JavaScript:
		return javascript.GetLanguage(), jsHighlightQuery
	case lang.TypeScript:
		return typescript.GetLanguage(), tsHighlightQuery
	case lang.TSX:
		return tsx.GetLanguage(), tsxHighlightQuery
	case lang.Rust:
		return rust.GetLanguage(), rustHighlightQuery
	case lang.C:
		return c.GetLanguage(), cHighlightQuery
	case lang.Cpp:
		return cpp.GetLanguage(), cppHighlightQuery
	case lang.CSharp:
		return csharp.GetLanguage(), csharpHighlightQuery
	case lang.Java:
		return java.GetLanguage(), javaHighlightQuery
	case lang.Ruby:
		return ruby.GetLanguage(), rubyHighlightQuery
	case lang.Bash:
		return bash.GetLanguage(), bashHighlightQuery
	case lang.HTML:
		return html.GetLanguage(), htmlHighlightQuery
	case lang.CSS:
		return css.GetLanguage(), cssHighlightQuery
	case lang.YAML, lang.JSON:
		// The YAML grammar covers JSON too.
		return yaml.GetLanguage(), yamlHighlightQuery
	case lang.TOML:
		return toml.GetLanguage(), tomlHighlightQuery
	case lang.Markdown:
		return markdown.GetLanguage(), markdownHighlightQuery
	case lang.SQL:
		return sql.GetLanguage(), sqlHighlightQuery
	case lang.Lua:
		return lua.GetLanguage(), luaHighlightQuery
	case lang.Dockerfile:
		return dockerfile.GetLanguage(), dockerfileHighlightQuery
	default:
		return nil, ""
	}
}

// kindForCapture maps a Tree-Sitter capture name onto go-textkit's vocabulary.
func kindForCapture(name string) token.Kind {
	switch {
	case strings.HasPrefix(name, "keyword"):
		return token.Keyword
	case strings.HasPrefix(name, "function"):
		return token.Function
	case strings.HasPrefix(name, "method"):
		return token.Method
	case strings.HasPrefix(name, "type"):
		return token.Type
	case strings.HasPrefix(name, "string"), strings.HasPrefix(name, "character"):
		return token.String
	case strings.HasPrefix(name, "number"), strings.HasPrefix(name, "float"):
		return token.Number
	case strings.HasPrefix(name, "boolean"):
		return token.Boolean
	case strings.HasPrefix(name, "constant"):
		return token.Constant
	case strings.HasPrefix(name, "comment"):
		return token.Comment
	case strings.HasPrefix(name, "operator"):
		return token.Operator
	case strings.HasPrefix(name, "field"), strings.HasPrefix(name, "property"):
		return token.Field
	case strings.HasPrefix(name, "tag"):
		return token.Tag
	case strings.HasPrefix(name, "attribute"):
		return token.Attribute
	case strings.HasPrefix(name, "punctuation"):
		return token.Punctuation
	default:
		return token.Variable
	}
}

// priorityForCapture returns precedence when multiple captures cover the same
// span.
func priorityForCapture(name string) int {
	switch {
	case strings.HasPrefix(name, "comment"):
		return 9
	case strings.HasPrefix(name, "function"), strings.HasPrefix(name, "method"):
		return 8
	case strings.HasPrefix(name, "keyword"), strings.HasPrefix(name, "tag"):
		return 7
	case strings.HasPrefix(name, "type"), strings.HasPrefix(name, "attribute"):
		return 6
	case strings.HasPrefix(name, "constant"), strings.HasPrefix(name, "boolean"):
		return 5
	case strings.HasPrefix(name, "field"), strings.HasPrefix(name, "property"):
		return 4
	case strings.HasPrefix(name, "string"), strings.HasPrefix(name, "character"),
		strings.HasPrefix(name, "number"), strings.HasPrefix(name, "float"):
		return 3
	case strings.HasPrefix(name, "operator"):
		return 2
	case strings.HasPrefix(name, "variable"):
		return 1
	default:
		return 0
	}
}

// byteColToRuneCol safely converts a 0-indexed byte column to a 0-indexed rune
// column.
func byteColToRuneCol(line string, byteCol int) int {
	if byteCol <= 0 {
		return 0
	}
	if byteCol >= len(line) {
		return utf8.RuneCountInString(line)
	}
	return utf8.RuneCountInString(line[:byteCol])
}

// newHighlighter builds a highlighter for file. Detection happens without
// content; a buffer that later gains a shebang is re-detected in Highlight.
func newHighlighter(file string) *Highlighter {
	id := lang.Detect(file, "")
	h := &Highlighter{id: id, file: file}

	grammar, query := grammarFor(id)
	if grammar == nil || query == "" {
		return h
	}
	parser := sitter.NewParser()
	parser.SetLanguage(grammar)
	q, err := sitter.NewQuery([]byte(query), grammar)
	if err != nil {
		parser.Close()
		return h
	}
	h.parser, h.query, h.grammar = parser, q, grammar
	return h
}

// Close releases parser, query and tree memory.
func (h *Highlighter) Close() {
	if h == nil {
		return
	}
	if h.tree != nil {
		h.tree.Close()
		h.tree = nil
	}
	if h.query != nil {
		h.query.Close()
		h.query = nil
	}
	if h.parser != nil {
		h.parser.Close()
		h.parser = nil
	}
}

// Highlight parses content and returns its spans, keyed by 0-based line.
func (h *Highlighter) Highlight(content string) token.Set {
	set := token.NewSet()
	if h == nil {
		return set
	}

	if h.parser == nil || h.query == nil {
		// A scratch buffer can gain a shebang after it was created.
		if h.id != lang.Plain {
			return set
		}
		id := lang.FromShebang(content)
		if id == lang.Plain {
			return set
		}
		grammar, query := grammarFor(id)
		if grammar == nil || query == "" {
			return set
		}
		parser := sitter.NewParser()
		parser.SetLanguage(grammar)
		q, err := sitter.NewQuery([]byte(query), grammar)
		if err != nil {
			parser.Close()
			return set
		}
		h.id, h.grammar, h.parser, h.query = id, grammar, parser, q
	}

	tree, err := h.parser.ParseCtx(context.Background(), nil, []byte(content))
	if err != nil || tree == nil {
		return set
	}
	if h.tree != nil {
		h.tree.Close()
	}
	h.tree = tree

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(h.query, tree.RootNode())

	lines := strings.Split(content, "\n")
	numLines := len(lines)

	for {
		match, ok := cursor.NextMatch()
		if !ok || match == nil {
			break
		}
		for _, capture := range match.Captures {
			node := capture.Node
			startPoint := node.StartPoint()
			endPoint := node.EndPoint()
			name := h.query.CaptureNameForId(capture.Index)
			kind := kindForCapture(name)
			prio := priorityForCapture(name)

			startRow := int(startPoint.Row)
			endRow := int(endPoint.Row)

			for row := startRow; row <= endRow; row++ {
				if row >= numLines {
					break
				}
				lineStr := lines[row]
				lineRuneCount := utf8.RuneCountInString(lineStr)

				startCol := 0
				if row == startRow {
					startCol = byteColToRuneCol(lineStr, int(startPoint.Column))
				}
				endCol := lineRuneCount
				if row == endRow {
					endCol = byteColToRuneCol(lineStr, int(endPoint.Column))
				}
				if endCol <= startCol {
					continue
				}

				set.Add(row, token.Span{
					Start:    startCol,
					End:      endCol,
					Kind:     kind,
					Priority: prio,
				})
			}
		}
	}
	return set
}
