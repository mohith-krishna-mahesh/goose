package main

import (
	"context"
	"path/filepath"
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
)

// HighlightSpan represents a colored character range on a specific line (rune-indexed)
type HighlightSpan struct {
	StartCol int
	EndCol   int
	Style    string // ANSI escape sequence for foreground color
	Priority int
}

// Highlighter stores syntax highlighting state powered by Tree-Sitter
type Highlighter struct {
	parser    *sitter.Parser
	tree      *sitter.Tree
	query     *sitter.Query
	lang      *sitter.Language
	file      string
	lineSpans map[int][]HighlightSpan
	lastLine  int
	lastSpans []HighlightSpan
}

// ANSI color escape codes matching Goose's theme
const (
	ansiReset   = "\x1b[0m"
	ansiKeyword = "\x1b[38;5;198m" // Pink / Magenta
	ansiFunc    = "\x1b[38;5;75m"  // Bright Blue
	ansiType    = "\x1b[38;5;43m"  // Cyan / Teal
	ansiString  = "\x1b[38;5;142m" // Olive / Green
	ansiComment = "\x1b[38;5;243m" // Gray
	ansiNumber  = "\x1b[38;5;208m" // Orange
	ansiOper    = "\x1b[38;5;204m" // Salmon / Coral
	ansiConst   = "\x1b[38;5;141m" // Lavender / Purple
	ansiProp    = "\x1b[38;5;222m" // Soft Yellow / Peach
	ansiTag     = "\x1b[38;5;197m" // Crimson / Rose
	ansiAttr    = "\x1b[38;5;117m" // Sky Blue
	ansiPunct   = "\x1b[38;5;246m" // Muted Gray
	ansiIdent   = "\x1b[38;5;252m" // Light Gray
)

// Tree-Sitter S-expression queries for supported languages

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

// detectLanguageFromShebang inspects the first line of content for a shebang interpreter
func detectLanguageFromShebang(content string) (*sitter.Language, string) {
	if !strings.HasPrefix(content, "#!") {
		return nil, ""
	}
	firstLine := content
	if idx := strings.IndexByte(content, '\n'); idx != -1 {
		firstLine = content[:idx]
	}
	fields := strings.Fields(strings.TrimPrefix(firstLine, "#!"))
	if len(fields) == 0 {
		return nil, ""
	}
	interp := strings.ToLower(filepath.Base(fields[0]))
	if interp == "env" {
		for _, f := range fields[1:] {
			if !strings.HasPrefix(f, "-") {
				interp = strings.ToLower(filepath.Base(f))
				break
			}
		}
	}
	switch {
	case strings.HasPrefix(interp, "python"):
		return python.GetLanguage(), pyHighlightQuery
	case interp == "bash" || interp == "sh" || interp == "zsh" || interp == "dash" || interp == "ash" || interp == "ksh":
		return bash.GetLanguage(), bashHighlightQuery
	case interp == "node" || interp == "nodejs" || interp == "deno" || interp == "bun":
		return javascript.GetLanguage(), jsHighlightQuery
	case strings.HasPrefix(interp, "ruby"):
		return ruby.GetLanguage(), rubyHighlightQuery
	case strings.HasPrefix(interp, "lua"):
		return lua.GetLanguage(), luaHighlightQuery
	default:
		return nil, ""
	}
}

// getLanguageAndQuery selects the Tree-Sitter grammar and query for a file
func getLanguageAndQuery(file string, content string) (*sitter.Language, string) {
	ext := strings.ToLower(filepath.Ext(file))
	base := strings.ToLower(filepath.Base(file))

	switch {
	case ext == ".go":
		return golang.GetLanguage(), goHighlightQuery
	case ext == ".py" || ext == ".pyw":
		return python.GetLanguage(), pyHighlightQuery
	case ext == ".js" || ext == ".mjs" || ext == ".cjs":
		return javascript.GetLanguage(), jsHighlightQuery
	case ext == ".ts" || ext == ".mts" || ext == ".cts":
		return typescript.GetLanguage(), tsHighlightQuery
	case ext == ".tsx" || ext == ".jsx":
		return tsx.GetLanguage(), tsxHighlightQuery
	case ext == ".rs":
		return rust.GetLanguage(), rustHighlightQuery
	case ext == ".c" || ext == ".h":
		return c.GetLanguage(), cHighlightQuery
	case ext == ".cpp" || ext == ".cc" || ext == ".cxx" || ext == ".hpp" || ext == ".hh" || ext == ".hxx":
		return cpp.GetLanguage(), cppHighlightQuery
	case ext == ".cs":
		return csharp.GetLanguage(), csharpHighlightQuery
	case ext == ".java":
		return java.GetLanguage(), javaHighlightQuery
	case ext == ".rb" || base == "gemfile" || base == "rakefile":
		return ruby.GetLanguage(), rubyHighlightQuery
	case ext == ".sh" || ext == ".bash" || ext == ".zsh" || ext == ".tape" || base == "makefile":
		return bash.GetLanguage(), bashHighlightQuery
	case ext == ".html" || ext == ".htm":
		return html.GetLanguage(), htmlHighlightQuery
	case ext == ".css":
		return css.GetLanguage(), cssHighlightQuery
	case ext == ".yaml" || ext == ".yml" || ext == ".json":
		return yaml.GetLanguage(), yamlHighlightQuery
	case ext == ".toml" || base == "cargo.lock":
		return toml.GetLanguage(), tomlHighlightQuery
	case ext == ".md" || ext == ".markdown":
		return markdown.GetLanguage(), markdownHighlightQuery
	case ext == ".sql":
		return sql.GetLanguage(), sqlHighlightQuery
	case ext == ".lua":
		return lua.GetLanguage(), luaHighlightQuery
	case ext == ".dockerfile" || base == "dockerfile" || base == "containerfile":
		return dockerfile.GetLanguage(), dockerfileHighlightQuery
	default:
		return detectLanguageFromShebang(content)
	}
}

// captureToANSI maps a Tree-Sitter capture name to an ANSI escape sequence
func captureToANSI(name string) string {
	switch {
	case strings.HasPrefix(name, "keyword"):
		return ansiKeyword
	case strings.HasPrefix(name, "function"), strings.HasPrefix(name, "method"):
		return ansiFunc
	case strings.HasPrefix(name, "type"):
		return ansiType
	case strings.HasPrefix(name, "string"), strings.HasPrefix(name, "character"):
		return ansiString
	case strings.HasPrefix(name, "number"), strings.HasPrefix(name, "float"):
		return ansiNumber
	case strings.HasPrefix(name, "boolean"), strings.HasPrefix(name, "constant.builtin"):
		return ansiConst
	case strings.HasPrefix(name, "constant"):
		return ansiConst
	case strings.HasPrefix(name, "comment"):
		return ansiComment
	case strings.HasPrefix(name, "operator"):
		return ansiOper
	case strings.HasPrefix(name, "field"), strings.HasPrefix(name, "property"):
		return ansiProp
	case strings.HasPrefix(name, "tag"):
		return ansiTag
	case strings.HasPrefix(name, "attribute"):
		return ansiAttr
	case strings.HasPrefix(name, "punctuation"):
		return ansiPunct
	default:
		return ansiIdent
	}
}

// capturePriority returns precedence when multiple captures cover the exact same span
func capturePriority(name string) int {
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

// byteColToRuneCol safely converts a 0-indexed byte column to a 0-indexed rune column
func byteColToRuneCol(line string, byteCol int) int {
	if byteCol <= 0 {
		return 0
	}
	if byteCol >= len(line) {
		return utf8.RuneCountInString(line)
	}
	return utf8.RuneCountInString(line[:byteCol])
}

// newHighlighter creates and initializes a Tree-Sitter highlighter
func newHighlighter(file string, content string) *Highlighter {
	lang, queryStr := getLanguageAndQuery(file, content)
	if lang == nil || queryStr == "" {
		return &Highlighter{
			file:      file,
			lineSpans: make(map[int][]HighlightSpan),
			lastLine:  -1,
		}
	}

	parser := sitter.NewParser()
	parser.SetLanguage(lang)

	query, err := sitter.NewQuery([]byte(queryStr), lang)
	if err != nil {
		parser.Close()
		return &Highlighter{
			file:      file,
			lineSpans: make(map[int][]HighlightSpan),
			lastLine:  -1,
		}
	}

	h := &Highlighter{
		parser:    parser,
		query:     query,
		lang:      lang,
		file:      file,
		lineSpans: make(map[int][]HighlightSpan),
		lastLine:  -1,
	}

	h.highlight(content)
	return h
}

// Close releases parser, query, and tree C memory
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

// highlight parses buffer content using Tree-Sitter and extracts highlight spans
func (h *Highlighter) highlight(content string) {
	clear(h.lineSpans)
	h.lastLine = -1
	h.lastSpans = nil

	if h.parser == nil || h.query == nil {
		// Attempt lazy detection if content newly has a shebang
		if h.lang == nil && len(content) > 0 {
			if lang, queryStr := detectLanguageFromShebang(content); lang != nil && queryStr != "" {
				parser := sitter.NewParser()
				parser.SetLanguage(lang)
				query, err := sitter.NewQuery([]byte(queryStr), lang)
				if err == nil {
					h.parser = parser
					h.query = query
					h.lang = lang
				} else {
					parser.Close()
					return
				}
			} else {
				return
			}
		} else {
			return
		}
	}

	tree, err := h.parser.ParseCtx(context.Background(), nil, []byte(content))
	if err != nil || tree == nil {
		return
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
			captureName := h.query.CaptureNameForId(capture.Index)
			color := captureToANSI(captureName)
			prio := capturePriority(captureName)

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

				h.lineSpans[row] = append(h.lineSpans[row], HighlightSpan{
					StartCol: startCol,
					EndCol:   endCol,
					Style:    color,
					Priority: prio,
				})
			}
		}
	}
}

// getStyleAt returns the ANSI color sequence for a rune at (line, col), or empty string if unstyled
func (h *Highlighter) getStyleAt(line, col int) string {
	if h == nil {
		return ""
	}
	var spans []HighlightSpan
	if line == h.lastLine {
		spans = h.lastSpans
	} else {
		spans = h.lineSpans[line]
		h.lastLine = line
		h.lastSpans = spans
	}
	// Narrowest matching span wins; ties break by higher priority, then later capture
	bestStyle := ""
	bestLen := int(^uint(0) >> 1)
	bestPrio := -1
	for _, span := range spans {
		if col >= span.StartCol && col < span.EndCol {
			spanLen := span.EndCol - span.StartCol
			if spanLen < bestLen || (spanLen == bestLen && span.Priority >= bestPrio) {
				bestLen = spanLen
				bestPrio = span.Priority
				bestStyle = span.Style
			}
		}
	}
	return bestStyle
}
