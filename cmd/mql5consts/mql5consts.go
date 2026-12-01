package main

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type valueKind int

type constantInfo struct {
	name  string
	mql   string
	class string
	kind  valueKind
}

type blockInfo struct {
	constants []constantInfo
}

type fileInfo struct {
	name   string
	blocks []blockInfo
}

type model struct {
	book    map[string]string
	folded  map[string]string
	types   map[string]string
	values  map[string]ast.Expr
	files   []fileInfo
	missing []string
	count   int
}

type output struct {
	builder strings.Builder
}

const (
	kindInteger valueKind = iota
	kindUnsigned
	kindDouble
	kindColor
)

const (
	sourcePath = "pkg/market/providers/mt5/types"
	bookPath   = "pkg/ports/mql5/include/mql5book.mqh"
	targetPath = "pkg/ports/mql5/experts/metabox/constants.mq5"
)

var (
	sectionPattern = regexp.MustCompile(`^// NOTE: Constants of ([a-z0-9_]+\.go)\.$`)
	bookPattern    = regexp.MustCompile(`^(?:#define\s+(\w+)|\s+([A-Za-z_]\w*)\s*(?:=|,|//|$))`)
)

func main() {
	root := flag.String("root", ".", "project root")
	formatter := flag.String("clang-format", "clang-format", "formatter of the MQL5 files")
	flag.Parse()
	if err := run(*root, *formatter); err != nil {
		fmt.Fprintf(os.Stderr, "mql5consts failed: %v\n", err)
		os.Exit(1)
	}
}

func run(root, formatter string) error {
	model := makeModel()
	if err := model.parseBook(filepath.Join(root, bookPath)); err != nil {
		return fmt.Errorf("failed to parse '%v': %w", bookPath, err)
	} else if err = model.parseSource(filepath.Join(root, sourcePath)); err != nil {
		return fmt.Errorf("failed to parse '%v': %w", sourcePath, err)
	}
	path := filepath.Join(root, targetPath)
	if text, err := formatSource(formatter, path, model.expert()); err != nil {
		return err
	} else if err = writeFile(path, text); err != nil {
		return err
	}
	for _, name := range model.missing {
		fmt.Fprintf(os.Stderr, "no MQL5 name for '%v'\n", name)
	}
	fmt.Printf("%v constants, %v skipped\n", model.count, len(model.missing))
	return nil
}

func writeFile(path, text string) error {
	// NOTE: An unchanged file keeps its modification time, `make ex5` looks at it.
	if data, err := os.ReadFile(path); err == nil && string(data) == text {
		return nil
	} else if err = os.WriteFile(path, []byte(text), 0o644); err != nil {
		return fmt.Errorf("failed to write '%v': %w", path, err)
	}
	return nil
}

func formatSource(formatter, path, text string) (string, error) {
	// NOTE: The text is formatted here, so it equals the file that `make format` leaves.
	command := exec.Command(formatter, "--style=file", "--assume-filename="+path)
	command.Stdin = strings.NewReader(text)
	command.Stderr = os.Stderr
	if result, err := command.Output(); err != nil {
		return "", fmt.Errorf("failed to format '%v' with '%v': %w", path, formatter, err)
	} else {
		return string(result), nil
	}
}

func camel(name string) string {
	var result strings.Builder
	for _, part := range strings.Split(name, "_") {
		if part == "" {
			continue
		} else if part == strings.ToUpper(part) {
			part = strings.ToLower(part)
		}
		result.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return result.String()
}

func goName(name string) string {
	base := strings.TrimSuffix(filepath.Base(name), ".go")
	return camel(base)
}

func makeModel() *model {
	return &model{book: make(map[string]string), folded: make(map[string]string),
		types: make(map[string]string), values: make(map[string]ast.Expr)}
}

func (self *model) lookup(name string) string {
	if result, ok := self.book[name]; ok {
		return result
	}
	return self.folded[strings.ToLower(name)]
}

func (self *model) parseBook(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read '%v': %w", path, err)
	}
	text := string(data)
	inside := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "enum ") {
			inside = true
			continue
		} else if strings.HasPrefix(line, "};") {
			inside = false
			continue
		} else if !inside && !strings.HasPrefix(line, "#define") {
			continue
		}
		if match := bookPattern.FindStringSubmatch(line); match == nil {
			continue
		} else if name := match[1] + match[2]; name != "" {
			if key := camel(name); self.book[key] == "" {
				self.book[key] = name
			}
			if key := strings.ToLower(camel(name)); self.folded[key] == "" {
				self.folded[key] = name
			}
		}
	}
	if len(self.book) == 0 {
		return errors.New("no constants found")
	}
	return nil
}

func (self *model) parseSource(path string) error {
	fileSet := token.NewFileSet()
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Errorf("failed to read directory '%v': %w", path, err)
	}
	var files []*ast.File
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if file, err := parser.ParseFile(fileSet, filepath.Join(path, name), nil,
			parser.ParseComments); err != nil {
			return fmt.Errorf("failed to parse '%v': %w", name, err)
		} else {
			files = append(files, file)
			names = append(names, name)
		}
	}
	for _, file := range files {
		self.collectTypes(file)
	}
	sections := make(map[string]*fileInfo)
	for index, file := range files {
		self.collectConstants(names[index], file, sections)
	}
	for _, section := range sections {
		self.files = append(self.files, *section)
	}
	slices.SortFunc(self.files, func(left, right fileInfo) int {
		return strings.Compare(left.name, right.name)
	})
	return nil
}

func (self *model) collectTypes(file *ast.File) {
	for _, decl := range file.Decls {
		if general, ok := decl.(*ast.GenDecl); !ok {
			continue
		} else if general.Tok == token.TYPE {
			for _, spec := range general.Specs {
				if spec := spec.(*ast.TypeSpec); spec.Assign == token.NoPos {
					if ident, ok := spec.Type.(*ast.Ident); ok {
						self.types[spec.Name.Name] = ident.Name
					}
				}
			}
		} else if general.Tok == token.CONST {
			for _, spec := range general.Specs {
				spec := spec.(*ast.ValueSpec)
				for index, name := range spec.Names {
					if index < len(spec.Values) {
						self.values[name.Name] = spec.Values[index]
					}
				}
			}
		}
	}
}

func (self *model) collectConstants(name string, file *ast.File, sections map[string]*fileInfo) {
	var markers []*ast.Comment
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if sectionPattern.MatchString(comment.Text) {
				markers = append(markers, comment)
			}
		}
	}
	for _, decl := range file.Decls {
		general, ok := decl.(*ast.GenDecl)
		if !ok || general.Tok != token.CONST {
			continue
		}
		var block blockInfo
		class := ""
		var values []ast.Expr
		for _, spec := range general.Specs {
			spec := spec.(*ast.ValueSpec)
			if spec.Type != nil {
				class = typeName(spec.Type)
				values = spec.Values
			} else if len(spec.Values) != 0 {
				class = ""
				values = spec.Values
			}
			for index, ident := range spec.Names {
				constant := constantInfo{name: ident.Name, class: class}
				if constant.class != "" {
					constant.kind = self.classKind(constant.class)
				} else if index < len(values) {
					constant.kind = self.exprKind(values[index], 0)
				}
				if mql := self.lookup(ident.Name); mql == "" {
					self.missing = append(self.missing, ident.Name)
				} else {
					constant.mql = mql
					block.constants = append(block.constants, constant)
				}
			}
		}
		if len(block.constants) == 0 {
			continue
		}
		section := name
		for _, marker := range markers {
			if marker.Pos() < general.Pos() {
				section = sectionPattern.FindStringSubmatch(marker.Text)[1]
			}
		}
		info := sections[section]
		if info == nil {
			info = &fileInfo{name: section}
			sections[section] = info
		}
		info.blocks = append(info.blocks, block)
		self.count += len(block.constants)
	}
}

func typeName(expr ast.Expr) string {
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func (self *model) classKind(class string) valueKind {
	for range 8 {
		switch class {
		case "Ulong":
			return kindUnsigned
		case "Color":
			return kindColor
		case "Double", "Float":
			return kindDouble
		}
		if underlying, ok := self.types[class]; ok {
			class = underlying
		} else {
			break
		}
	}
	return kindInteger
}

func (self *model) exprKind(expr ast.Expr, depth int) valueKind {
	if depth > 8 {
		return kindInteger
	}
	switch value := expr.(type) {
	case *ast.BasicLit:
		if value.Kind == token.FLOAT {
			return kindDouble
		}
	case *ast.Ident:
		if source, ok := self.values[value.Name]; ok {
			return self.exprKind(source, depth+1)
		}
	case *ast.ParenExpr:
		return self.exprKind(value.X, depth+1)
	case *ast.UnaryExpr:
		return self.exprKind(value.X, depth+1)
	case *ast.BinaryExpr:
		return max(self.exprKind(value.X, depth+1), self.exprKind(value.Y, depth+1))
	case *ast.CallExpr:
		if ident, ok := value.Fun.(*ast.Ident); ok {
			return self.classKind(ident.Name)
		}
	}
	return kindInteger
}

func (self *model) expert() string {
	result := &output{}
	result.line("// NOTE: Generated by cmd/mql5consts from %v; do not edit.", sourcePath)
	result.line("#property version \"1.00\"")
	result.line("#property description \"Writes MQL5 constants with their real values as a Go file\"")
	result.line("")
	result.line("input string InpFileName = \"metabox\\\\constants.go\";")
	result.line("")
	result.line("string MetaboxConstantsDouble(const double value) {")
	result.line("    string result = StringFormat(\"%%.17g\", value);")
	result.line("    if (StringFind(result, \".\") < 0 && StringFind(result, \"e\") < 0 &&")
	result.line("        StringFind(result, \"n\") < 0) {")
	result.line("        result += \".0\";")
	result.line("    }")
	result.line("    return result;")
	result.line("}")
	result.line("")
	result.line("string MetaboxConstantsColor(const color value) {")
	result.line("    if ((int)value < 0) {")
	result.line("        return StringFormat(\"Color(%%d)\", (int)value);")
	result.line("    }")
	result.line("    return StringFormat(\"Color(0x%%06X)\", (int)value);")
	result.line("}")
	result.line("")
	for _, file := range self.files {
		result.line("void MetaboxConstants%v(string &result) {", goName(file.name))
		result.line("    result += \"\\n// NOTE: Constants of %v.\\n\";", file.name)
		for _, block := range file.blocks {
			block.write(result)
		}
		result.line("}")
		result.line("")
	}
	result.line("int OnInit() {")
	result.line("    string result = \"package types\\n\\n\";")
	result.line("    result += \"// NOTE: Generated by %v; do not edit.\\n\";", targetPath)
	result.line("    result += StringFormat(\"// NOTE: MetaTrader 5 build %%d, %%s.\\n\",")
	result.line("        (int)TerminalInfoInteger(TERMINAL_BUILD),")
	result.line("        TimeToString(TimeLocal(), TIME_DATE | TIME_SECONDS));")
	for _, file := range self.files {
		result.line("    MetaboxConstants%v(result);", goName(file.name))
	}
	result.line("    uchar data[];")
	result.line("    int size = StringToCharArray(result, data, 0, WHOLE_ARRAY, CP_UTF8);")
	result.line("    int handle = FileOpen(InpFileName, FILE_WRITE | FILE_BIN | FILE_COMMON);")
	result.line("    if (handle == INVALID_HANDLE) {")
	result.line("        PrintFormat(\"failed to open '%%s': error %%d\", InpFileName,")
	result.line("            GetLastError());")
	result.line("        return INIT_FAILED;")
	result.line("    }")
	result.line("    uint written = FileWriteArray(handle, data, 0, size - 1);")
	result.line("    FileClose(handle);")
	result.line("    if (written != (uint)(size - 1)) {")
	result.line("        PrintFormat(\"failed to write '%%s': error %%d\", InpFileName,")
	result.line("            GetLastError());")
	result.line("        return INIT_FAILED;")
	result.line("    }")
	result.line("    PrintFormat(\"%v constants are written to '%%s\\\\Files\\\\%%s'\",", self.count)
	result.line("        TerminalInfoString(TERMINAL_COMMONDATA_PATH), InpFileName);")
	result.line("    ExpertRemove();")
	result.line("    return INIT_SUCCEEDED;")
	result.line("}")
	return result.builder.String()
}

func (self *blockInfo) write(result *output) {
	nameWidth, classWidth := 0, 0
	for _, constant := range self.constants {
		nameWidth = max(nameWidth, len(constant.name))
		classWidth = max(classWidth, len(constant.class))
	}
	result.line("    result += \"\\nconst (\\n\";")
	for _, constant := range self.constants {
		prefix := constant.name
		if classWidth != 0 {
			prefix += strings.Repeat(" ", nameWidth-len(constant.name)+1) + constant.class
			prefix += strings.Repeat(" ", classWidth-len(constant.class))
		} else {
			prefix += strings.Repeat(" ", nameWidth-len(constant.name))
		}
		result.line("    result += \"\\t%v = \" + %v + \"\\n\";", prefix, constant.format())
	}
	result.line("    result += \")\\n\";")
}

func (self *constantInfo) format() string {
	switch self.kind {
	case kindUnsigned:
		return fmt.Sprintf("\"Ulong(\" + (string)(ulong)%v + \")\"", self.mql)
	case kindDouble:
		return fmt.Sprintf("MetaboxConstantsDouble(%v)", self.mql)
	case kindColor:
		return fmt.Sprintf("MetaboxConstantsColor(%v)", self.mql)
	default:
		return fmt.Sprintf("IntegerToString((long)%v)", self.mql)
	}
}

func (self *output) line(format string, args ...any) {
	fmt.Fprintf(&self.builder, format, args...)
	self.builder.WriteByte('\n')
}
