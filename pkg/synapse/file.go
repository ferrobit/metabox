package synapse

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type SchemeProblem struct {
	Place string `json:"place"`
	Text  string `json:"text"`
}

type SchemeFile struct {
	Scheme   *Scheme         `json:"scheme"`
	Problems []SchemeProblem `json:"problems"`
}

type schemeParser struct {
	registry *Registry
	problems []SchemeProblem
	blocks   map[string]Block
	missing  map[string]string
}

const SchemeFileExtension = ".msh"

// NOTE: ParseScheme reads a scheme file (.msh, the JSON of a scheme as WriteScheme writes it) and
// tells what is wrong with it. A file that is not a scheme gives no scheme. What a scheme cannot
// hold is dropped: a block without an identity or with the identity of another one, a link to a
// port that is not there or of another type, a second link to an input, a link to a block the
// program does not know. Such a block and wrong values of a configuration are kept as they are.
func ParseScheme(registry *Registry, data []byte) SchemeFile {
	parser := &schemeParser{registry: registry, problems: []SchemeProblem{},
		blocks: make(map[string]Block), missing: make(map[string]string)}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	scheme, err := parser.parse(data)
	if err != nil {
		return SchemeFile{Problems: append(parser.problems, SchemeProblem{Place: jsonPlace(data, err),
			Text: jsonText(err)})}
	}
	return SchemeFile{Scheme: &scheme, Problems: parser.problems}
}

func jsonPlace(data []byte, err error) string {
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	offset := int64(-1)
	if errors.As(err, &syntax) {
		offset = syntax.Offset - 1
	} else if errors.As(err, &mismatch) {
		offset = mismatch.Offset - 1
	}
	if offset < 0 {
		return "file"
	}
	line, column := 1, 1
	for _, letter := range bytes.Runes(data[:min(int(offset), len(data))]) {
		if letter == '\n' {
			line, column = line+1, 1
		} else {
			column++
		}
	}
	return fmt.Sprintf("line %v, column %v", line, column)
}

func jsonText(err error) string {
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	if errors.As(err, &syntax) {
		return fmt.Sprintf("invalid JSON: %v", strings.TrimPrefix(err.Error(), "json: "))
	} else if !errors.As(err, &mismatch) {
		return strings.TrimPrefix(err.Error(), "json: ")
	}
	value, _, _ := strings.Cut(mismatch.Value, " ")
	if mismatch.Field == "" {
		return fmt.Sprintf("file holds %v, not a scheme", value)
	}
	return fmt.Sprintf("'%v' must be %v, not %v", jsonField(mismatch.Field), jsonKind(mismatch.Type),
		value)
}

// NOTE: Go 1.27 puts the index of an element of an array into the path of a field (blocks.0.x),
// older Go does not (blocks.x). The place of a problem tells the line and the column already, so
// the path names the fields only and reads the same with any Go.
func jsonField(field string) string {
	return strings.Join(slices.DeleteFunc(strings.Split(field, "."), func(part string) bool {
		_, err := strconv.Atoi(part)
		return err == nil
	}), ".")
}

func jsonKind(class reflect.Type) string {
	switch class.Kind() {
	case reflect.Bool:
		return "bool"
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint,
		reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Struct, reflect.Map:
		return "object"
	default:
		return class.String()
	}
}

func unknownField(err error) (string, bool) {
	if text, ok := strings.CutPrefix(err.Error(), `json: unknown field "`); ok {
		return strings.TrimSuffix(text, `"`), true
	}
	return "", false
}

func (self *schemeParser) add(place string, text string) {
	self.problems = append(self.problems, SchemeProblem{Place: place, Text: text})
}

func (self *schemeParser) parse(data []byte) (Scheme, error) {
	var source Scheme
	result := Scheme{Blocks: []SchemeBlock{}, Links: []SchemeLink{}}
	if self.registry == nil {
		return result, errors.New("unexpected <nil> registry")
	} else if len(bytes.TrimSpace(data)) == 0 {
		return result, errors.New("file is empty")
	} else if err := json.Unmarshal(data, &source); err != nil {
		return result, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&Scheme{}); err != nil {
		if name, ok := unknownField(err); ok {
			self.add("file", fmt.Sprintf("unknown field '%v' is ignored", name))
		}
	}
	identities := make(map[string]bool, len(source.Blocks))
	for index, record := range source.Blocks {
		if place := fmt.Sprintf("block %v", index+1); record.ID == "" ||
			strings.Contains(record.ID, ".") {
			self.add(place, fmt.Sprintf("invalid identity '%v': the block is dropped", record.ID))
		} else if identities[record.ID] {
			self.add(place, fmt.Sprintf("identity '%v' is taken: the block is dropped", record.ID))
		} else if record.Block == "" {
			self.add(place, fmt.Sprintf("block '%v' has no name: it is dropped", record.ID))
		} else {
			identities[record.ID] = true
			result.Blocks = append(result.Blocks, record)
			self.block(record)
		}
	}
	targets := make(map[string]bool, len(source.Links))
	for _, link := range source.Links {
		if err := self.link(link, identities, targets); err != nil {
			self.add(fmt.Sprintf("link '%v' → '%v'", link.From, link.To),
				fmt.Sprintf("%v: the link is dropped", err))
		} else {
			targets[link.To] = true
			result.Links = append(result.Links, link)
		}
	}
	if _, err := runOrder(result); err != nil {
		self.add("scheme", err.Error())
	}
	return result, nil
}

func (self *schemeParser) block(record SchemeBlock) {
	place := fmt.Sprintf("block '%v'", record.ID)
	if len(self.registry.variants(record.Block)) == 0 {
		self.missing[record.ID] = record.Block
		self.add(place, fmt.Sprintf("unknown block '%v'", record.Block))
		return
	} else if record.Type == "" {
		return
	}
	class, ok := self.registry.Find(record.Type)
	if !ok || blockBase(class) != record.Block {
		self.add(place, fmt.Sprintf("unknown type '%v' of block '%v'", record.Type, record.Block))
		return
	}
	block, err := self.registry.create(class)
	if err != nil {
		self.add(place, err.Error())
		return
	}
	if conf := block.Elem().FieldByName("Conf"); conf.IsValid() && len(record.Conf) != 0 &&
		string(record.Conf) != "null" {
		decoder := json.NewDecoder(bytes.NewReader(record.Conf))
		decoder.DisallowUnknownFields()
		if err = json.Unmarshal(record.Conf, conf.Addr().Interface()); err != nil {
			self.add(place, fmt.Sprintf("invalid configuration: %v", jsonText(err)))
		} else if err = decoder.Decode(reflect.New(conf.Type()).Interface()); err != nil {
			if name, ok := unknownField(err); ok {
				self.add(place, fmt.Sprintf("unknown setting '%v' is ignored", name))
			}
		}
	}
	if err = checkConf(block); err != nil {
		self.add(place, err.Error())
	}
	self.blocks[record.ID] = block.Interface().(Block)
}

func (self *schemeParser) link(link SchemeLink, identities map[string]bool,
	targets map[string]bool) error {
	if err := checkEnd(link.From, "Out", identities); err != nil {
		return err
	} else if err = checkEnd(link.To, "In", identities); err != nil {
		return err
	} else if targets[link.To] {
		return fmt.Errorf("input '%v' has a link already", link.To)
	}
	source, target := blockOf(link.From), blockOf(link.To)
	for _, name := range []string{source, target} {
		if missing, ok := self.missing[name]; ok {
			return fmt.Errorf("block '%v' (%v) is missing", name, missing)
		}
	}
	if self.blocks[source] == nil || self.blocks[target] == nil {
		return nil
	}
	return connect(self.blocks, link)
}
