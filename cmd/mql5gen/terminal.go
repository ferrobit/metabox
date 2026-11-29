package main

import (
	"errors"
	"fmt"
	"go/format"
	"strings"
)

const (
	terminalPath = sourcePath + "/terminal"
	lineLimit    = 100
)

var terminalOrder = []string{"functions", "trading", "account", "environment", "symbols",
	"timeseries", "events"}

var scratches = map[string]string{
	"Double":              "real",
	"Long":                "integer",
	"string":              "text",
	"MqlTick":             "tick",
	"MqlTradeRequest":     "request",
	"MqlTradeResult":      "result",
	"MqlTradeCheckResult": "check",
}

func lower(name string) string {
	return strings.ToLower(name[:1]) + name[1:]
}

func finishGo(body string) (string, error) {
	var imports []string
	for _, name := range []string{"errors", "fmt", "unsafe"} {
		if strings.Contains(body, name+".") {
			imports = append(imports, "\t\""+name+"\"")
		}
	}
	if strings.Contains(body, "proxy.") {
		if len(imports) != 0 {
			imports = append(imports, "")
		}
		imports = append(imports, "\t\"orion.io/tools/metabox/pkg/market/providers/mt5/proxy\"")
	}
	source := generated + "\n\npackage terminal\n\nimport (\n" + strings.Join(imports, "\n") +
		"\n)\n\n" + body
	for range 16 {
		if formatted, err := format.Source([]byte(source)); err != nil {
			return "", fmt.Errorf("failed to format Go source: %w", err)
		} else if wrapped := wrapLines(string(formatted)); wrapped == string(formatted) {
			return wrapped, nil
		} else {
			source = wrapped
		}
	}
	return "", errors.New("failed to wrap Go source")
}

func wrapLines(source string) string {
	lines := strings.Split(source, "\n")
	for index, line := range lines {
		if len(line) > lineLimit {
			if offset := breakPoint(line); offset > 0 {
				lines[index] = strings.TrimRight(line[:offset], " ") + "\n" +
					strings.TrimLeft(line[offset:], " ")
			}
		}
	}
	return strings.Join(lines, "\n")
}

func breakPoint(line string) int {
	comma, paren, quote := 0, 0, byte(0)
	for offset := 0; offset < len(line) && offset < lineLimit; offset++ {
		switch char := line[offset]; {
		case quote != 0 && char == '\\':
			offset++
		case quote != 0:
			if char == quote {
				quote = 0
			}
		case char == '"' || char == '`':
			quote = char
		case char == ',' || char == '+' || (char == '&' || char == '|') && offset > 0 &&
			line[offset-1] == char:
			comma = offset + 1
		case char == '(' && offset+1 < len(line) && line[offset+1] != ')':
			paren = offset + 1
		}
	}
	if comma > strings.IndexFunc(line, func(char rune) bool { return char != '\t' }) {
		return comma
	}
	return paren
}

func (self *model) terminalFiles() (map[string]string, error) {
	bodies := map[string]string{"functions": self.goFunctions()}
	for _, group := range groups[:len(groups)-1] {
		if text, err := self.goGroup(group); err != nil {
			return nil, fmt.Errorf("failed to generate group '%v': %w", group, err)
		} else {
			bodies[strings.ToLower(group)] = text
		}
	}
	if text, err := self.goEvents(); err != nil {
		return nil, fmt.Errorf("failed to generate events: %w", err)
	} else {
		bodies["events"] = text
	}
	result := make(map[string]string)
	for _, name := range terminalOrder {
		if strings.TrimSpace(bodies[name]) == "" {
			continue
		} else if text, err := finishGo(bodies[name]); err != nil {
			return nil, fmt.Errorf("failed to finish '%v.go': %w", name, err)
		} else {
			result[name] = text
		}
	}
	return result, nil
}

func (self *model) goFunctions() string {
	result := &output{}
	result.line("func (self *Terminal) call(index int) error {")
	result.line("switch record := self.inbox.Record(index); record.Function {")
	for _, function := range self.calls() {
		result.line("case proxy.%v:", function.name)
		result.line("return self.%v(index, record.Sequence)",
			lower(strings.TrimPrefix(function.name, "Function")))
	}
	result.line("default:")
	result.line("return fmt.Errorf(\"unexpected function '%%v'\", record.Function)")
	result.line("}")
	result.line("}")
	return result.builder.String()
}

func (self *model) goGroup(group string) (string, error) {
	result := &output{}
	for _, function := range self.calls() {
		method := self.methods[strings.TrimPrefix(function.name, "Function")]
		if method.group != group || manual[method.name] != "" {
			continue
		} else if err := self.writeHandler(result, method); err != nil {
			return "", fmt.Errorf("failed to generate handler '%v': %w", method.name, err)
		}
	}
	return result.builder.String(), nil
}

func (self *model) writeHandler(result *output, method methodInfo) error {
	name := method.name
	request, response := self.structs[name+"Request"], self.structs[name+"Response"]
	result.line("")
	result.line("func (self *Terminal) %v(index int, sequence uint32) error {", lower(name))
	if request != nil {
		result.line("pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.%vRequest{})))",
			name)
		result.line("if err != nil {")
		result.line("return fmt.Errorf(\"failed to read %v request: %%w\", err)", name)
		result.line("}")
		result.line("call := (*proxy.%vRequest)(pointer)", name)
	}
	var args []string
	outputs := make(map[string]string)
	for _, param := range method.params {
		field := upper(param.name)
		if _, ok := self.field(request, field); ok && !self.output(param) {
			switch scratch := scratches[param.kind]; {
			case param.kind == "string":
				result.line("var %v string", param.name)
				result.line("if %v, err = self.inbox.String(index, call.%v); err != nil {",
					param.name, field)
				result.line("return fmt.Errorf(\"failed to read %v %v: %%w\", err)", name, param.name)
				result.line("}")
				args = append(args, param.name)
			case self.sources[param.kind] && scratch != "":
				result.line("if err = call.%v.Load(self.inbox, index, &self.%v); err != nil {", field,
					scratch)
				result.line("return fmt.Errorf(\"failed to read %v %v: %%w\", err)", name, param.name)
				result.line("}")
				args = append(args, "&self."+scratch)
			case self.sources[param.kind]:
				return fmt.Errorf("parameter '%v' has no scratch for '%v'", param.name, param.kind)
			default:
				args = append(args, "call."+field)
			}
		} else if _, ok := self.field(response, field); ok && self.output(param) {
			scratch, ok := scratches[param.kind]
			switch {
			case !ok:
				return fmt.Errorf("parameter '%v' has no scratch for '%v'", param.name, param.kind)
			case self.sources[param.kind]:
				result.line("self.%v = %v{}", scratch, param.kind)
			case param.kind == "string":
				result.line("self.%v = \"\"", scratch)
			default:
				result.line("self.%v = 0", scratch)
			}
			args = append(args, "&self."+scratch)
			outputs[field] = "self." + scratch
		} else {
			return fmt.Errorf("parameter '%v' has no wire field", param.name)
		}
	}
	call := fmt.Sprintf("self.target.%v(%v)", name, strings.Join(args, ", "))
	if method.result != "" {
		outputs["Returned"] = "returned"
		result.line("returned := %v", call)
	} else {
		result.line("%v", call)
	}
	if response == nil {
		result.line("size := 0")
		result.line("if !self.outbox.Fits(size, 0) {")
		result.line("return errors.New(\"%v response does not fit\")", name)
		result.line("}")
		result.line("self.outbox.Begin(proxy.Function%v, sequence, self.target.GetLastError(), size)",
			name)
		result.line("self.outbox.End()")
		result.line("return nil")
		result.line("}")
		return nil
	}
	var dynamic, stores []string
	for _, field := range response.fields {
		value, ok := outputs[field.name]
		switch {
		case field.kind == "byte":
		case !ok:
			return fmt.Errorf("response field '%v' has no source", field.name)
		case field.kind == "Text":
			dynamic = append(dynamic, fmt.Sprintf("len(%v)", value))
			stores = append(stores, fmt.Sprintf("self.outbox.Text(&reply.%v, %v)", field.name, value))
		case self.structs[field.kind] != nil:
			dynamic = append(dynamic, fmt.Sprintf("proxy.%vLength(&%v)", field.kind, value))
			stores = append(stores, fmt.Sprintf("reply.%v.Store(self.outbox, &%v)", field.name, value))
		default:
			stores = append(stores, fmt.Sprintf("reply.%v = %v", field.name, value))
		}
	}
	if len(dynamic) == 0 {
		dynamic = append(dynamic, "0")
	}
	result.line("size := int(unsafe.Sizeof(proxy.%vResponse{}))", name)
	result.line("if !self.outbox.Fits(size, %v) {", strings.Join(dynamic, "+"))
	result.line("return errors.New(\"%v response does not fit\")", name)
	result.line("}")
	begin := fmt.Sprintf("self.outbox.Begin(proxy.Function%v, sequence, self.target.GetLastError(), "+
		"size)", name)
	if head := fmt.Sprintf("\treply := (*proxy.%vResponse)(self.outbox.Begin(proxy.Function%v,",
		name, name); len(head) <= lineLimit {
		result.line("reply := (*proxy.%vResponse)(%v)", name, begin)
	} else {
		result.line("fixed := %v", begin)
		result.line("reply := (*proxy.%vResponse)(fixed)", name)
	}
	for _, store := range stores {
		result.line("%v", store)
	}
	result.line("self.outbox.End()")
	result.line("return nil")
	result.line("}")
	return nil
}

func (self *model) goEvents() (string, error) {
	result := &output{}
	for _, function := range self.functions {
		name := strings.TrimPrefix(function.name, "Function")
		if method, ok := self.methods[name]; ok && method.group == "Handler" {
			if err := self.writeGoEvent(result, method); err != nil {
				return "", fmt.Errorf("failed to generate event '%v': %w", name, err)
			}
		}
	}
	return result.builder.String(), nil
}

func (self *model) writeGoEvent(result *output, method methodInfo) error {
	name := method.name
	message := self.structs[name+"Message"]
	var params, dynamic, stores []string
	for _, param := range method.params {
		kind := param.kind
		if param.pointer {
			kind = "*" + kind
		}
		params = append(params, param.name+" "+kind)
		if message == nil {
			continue
		}
		field, ok := self.field(message, upper(param.name))
		switch {
		case !ok:
			return fmt.Errorf("parameter '%v' has no wire field", param.name)
		case field.kind == "Text":
			dynamic = append(dynamic, fmt.Sprintf("len(%v)", param.name))
			stores = append(stores, fmt.Sprintf("self.outbox.Text(&message.%v, %v)", field.name,
				param.name))
		case self.structs[field.kind] != nil:
			dynamic = append(dynamic, fmt.Sprintf("proxy.%vLength(%v)", field.kind, param.name))
			stores = append(stores, fmt.Sprintf("message.%v.Store(self.outbox, %v)", field.name,
				param.name))
		default:
			stores = append(stores, fmt.Sprintf("message.%v = %v", field.name, param.name))
		}
	}
	returned := ""
	switch method.result {
	case "":
		returned = "self.run()"
	case "Double":
		returned = "return self.run().Real"
	case "Int", "Long":
		returned = fmt.Sprintf("return %v(self.run().Integer)", method.result)
	default:
		return errors.New("unsupported event result '" + method.result + "'")
	}
	result.line("")
	result.line("func (self *Terminal) %v(%v) %v {", name, strings.Join(params, ", "), method.result)
	if message == nil {
		result.line("if pointer := self.begin(proxy.Function%v, 0, 0); pointer != nil {", name)
	} else {
		if len(dynamic) == 0 {
			dynamic = append(dynamic, "0")
		}
		result.line("if pointer := self.begin(proxy.Function%v, "+
			"int(unsafe.Sizeof(proxy.%vMessage{})), %v); pointer != nil {", name, name,
			strings.Join(dynamic, "+"))
		result.line("message := (*proxy.%vMessage)(pointer)", name)
		for _, store := range stores {
			result.line("%v", store)
		}
	}
	result.line("%v", returned)
	result.line("}")
	if method.result != "" {
		result.line("return 0")
	}
	result.line("}")
	return nil
}
