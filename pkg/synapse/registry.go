package synapse

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type Registry struct {
	classes  []reflect.Type
	names    map[string]reflect.Type
	defaults map[string]json.RawMessage
}

type CatalogBlock struct {
	Group       string           `json:"group"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Variants    []CatalogVariant `json:"variants"`
}

type CatalogVariant struct {
	Type string         `json:"type"`
	Conf []CatalogField `json:"conf"`
	In   []CatalogField `json:"in"`
	Out  []CatalogField `json:"out"`
}

type CatalogField struct {
	Name     string          `json:"name"`
	Type     string          `json:"type"`
	Kind     string          `json:"kind"`
	Default  json.RawMessage `json:"default,omitempty"`
	Factory  json.RawMessage `json:"factory,omitempty"`
	Min      json.RawMessage `json:"min,omitempty"`
	Max      json.RawMessage `json:"max,omitempty"`
	Choices  []string        `json:"choices,omitempty"`
	Optional bool            `json:"optional,omitempty"`
}

func NewRegistry(classes ...reflect.Type) (*Registry, error) {
	result := &Registry{names: make(map[string]reflect.Type),
		defaults: make(map[string]json.RawMessage)}
	for _, class := range classes {
		if err := result.Register(class); err != nil {
			return nil, fmt.Errorf("failed to register block '%v': %w", class, err)
		}
	}
	return result, nil
}

// NOTE: BlockName is the name of a type without the paths of its packages:
// "series.History[quote.Point]".
func BlockName(class reflect.Type) string {
	text := class.String()
	result, start := make([]byte, 0, len(text)), 0
	for index := range len(text) {
		if letter := text[index]; letter == '/' {
			result = result[:start]
		} else if result = append(result, letter); !nameLetter(letter) {
			start = len(result)
		}
	}
	return string(result)
}

// NOTE: TypeName is the name of a type as the editor writes it for a person: no packages, no
// pointer of an input, a series as a slice of Go: "[]Point" for synapse.Array[quote.Point],
// "Add[[]Point,Double]". BlockName stays the name kept in the files of schemes.
func TypeName(class reflect.Type) string {
	return typeName(strings.TrimPrefix(BlockName(class), "*"))
}

func nameLetter(letter byte) bool {
	return letter == '.' || letter == '-' || letter == '_' || letter >= '0' && letter <= '9' ||
		letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z'
}

func blockBase(class reflect.Type) string {
	base, _, _ := strings.Cut(BlockName(class), "[")
	return base
}

func typeName(text string) string {
	if rest, ok := strings.CutPrefix(text, "[]"); ok {
		return "[]" + typeName(rest)
	}
	open := strings.IndexByte(text, '[')
	if open <= 0 || !strings.HasSuffix(text, "]") {
		return bareName(text)
	}
	parameters := typeParameters(text[open+1 : len(text)-1])
	for index, parameter := range parameters {
		parameters[index] = typeName(parameter)
	}
	if text[:open] == "synapse.Array" && len(parameters) == 1 {
		return "[]" + parameters[0]
	}
	return bareName(text[:open]) + "[" + strings.Join(parameters, ",") + "]"
}

func typeParameters(text string) []string {
	var result []string
	depth, start := 0, 0
	for index := range len(text) {
		switch text[index] {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {
				result = append(result, text[start:index])
				start = index + 1
			}
		}
	}
	return append(result, text[start:])
}

func bareName(text string) string {
	result, start := make([]byte, 0, len(text)), 0
	for index := range len(text) {
		if letter := text[index]; letter == '.' {
			result = result[:start]
		} else if result = append(result, letter); !nameLetter(letter) {
			start = len(result)
		}
	}
	return string(result)
}

func describe(class reflect.Type) string {
	if describer, ok := reflect.New(class).Interface().(Describer); ok {
		return describer.Description()
	}
	return ""
}

func catalogFields(class reflect.Type, port string) ([]CatalogField, error) {
	result := []CatalogField{}
	group, ok := class.FieldByName(port)
	if !ok || group.Type.Kind() != reflect.Struct {
		return result, nil
	}
	for index := range group.Type.NumField() {
		field := group.Type.Field(index)
		if !field.IsExported() {
			continue
		}
		entry := CatalogField{Name: field.Name, Type: BlockName(field.Type),
			Kind: field.Type.Kind().String(), Optional: optional(field)}
		var err error
		if entry.Min, err = tagValue(field, "min"); err != nil {
			return nil, err
		} else if entry.Max, err = tagValue(field, "max"); err != nil {
			return nil, err
		} else if entry.Choices, err = fieldChoices(field); err != nil {
			return nil, err
		}
		result = append(result, entry)
	}
	return result, nil
}

func tagValue(field reflect.StructField, name string) (json.RawMessage, error) {
	text, ok := field.Tag.Lookup(name)
	if !ok {
		return nil, nil
	}
	value := reflect.New(field.Type).Elem()
	if err := parseText(value, text); err != nil {
		return nil, fmt.Errorf("failed to parse %v of '%v': %w", name, field.Name, err)
	} else if result, err := json.Marshal(value.Interface()); err != nil {
		return nil, fmt.Errorf("failed to encode %v of '%v': %w", name, field.Name, err)
	} else {
		return result, nil
	}
}

func fieldChoices(field reflect.StructField) ([]string, error) {
	chooser, ok := reflect.Zero(field.Type).Interface().(Chooser)
	text, narrow := field.Tag.Lookup("choices")
	if !ok {
		if narrow {
			return nil, fmt.Errorf("unexpected choices of '%v'", field.Name)
		}
		return nil, nil
	} else if _, ok = reflect.Zero(field.Type).Interface().(encoding.TextMarshaler); !ok {
		return nil, fmt.Errorf("choices of '%v' are not marshaled as text", field.Name)
	} else if !narrow {
		return chooser.Choices(), nil
	}
	result := strings.Split(text, ",")
	for _, choice := range result {
		if !slices.Contains(chooser.Choices(), choice) {
			return nil, fmt.Errorf("unknown choice '%v' of '%v'", choice, field.Name)
		}
	}
	if value, ok := field.Tag.Lookup("default"); ok && !slices.Contains(result, value) {
		return nil, fmt.Errorf("default '%v' of '%v' is not a choice", value, field.Name)
	}
	return result, nil
}

func (self *Registry) Register(class reflect.Type) error {
	if class == nil {
		return errors.New("unexpected <nil> block type")
	} else if class.Kind() != reflect.Struct {
		return fmt.Errorf("unexpected block kind '%v'", class.Kind())
	} else if !reflect.PointerTo(class).Implements(reflect.TypeFor[Block]()) {
		return errors.New("block interface is not implemented")
	} else if name := BlockName(class); self.names[name] != nil {
		return fmt.Errorf("block '%v' is already registered", name)
	} else if _, err := catalogFields(class, "Conf"); err != nil {
		return fmt.Errorf("failed to read configuration tags: %w", err)
	} else if err = resetConf(reflect.New(class)); err != nil {
		return fmt.Errorf("failed to read configuration defaults: %w", err)
	} else {
		self.classes = append(self.classes, class)
		self.names[name] = class
		return nil
	}
}

func (self *Registry) Classes() []reflect.Type {
	return self.classes
}

func (self *Registry) Catalog() ([]CatalogBlock, error) {
	result := []CatalogBlock{}
	for _, class := range self.classes {
		group, name, _ := strings.Cut(blockBase(class), ".")
		variant := CatalogVariant{Type: BlockName(class)}
		var err error
		if variant.Conf, err = self.catalogConf(class); err != nil {
			return nil, fmt.Errorf("failed to describe block '%v': %w", variant.Type, err)
		} else if variant.In, err = catalogFields(class, "In"); err != nil {
			return nil, fmt.Errorf("failed to describe block '%v': %w", variant.Type, err)
		} else if variant.Out, err = catalogFields(class, "Out"); err != nil {
			return nil, fmt.Errorf("failed to describe block '%v': %w", variant.Type, err)
		}
		if index := slices.IndexFunc(result, func(block CatalogBlock) bool {
			return block.Group == group && block.Name == name
		}); index < 0 {
			result = append(result, CatalogBlock{Group: group, Name: name,
				Description: describe(class), Variants: []CatalogVariant{variant}})
		} else {
			result[index].Variants = append(result[index].Variants, variant)
		}
	}
	return result, nil
}

func (self *Registry) Find(name string) (reflect.Type, bool) {
	class, ok := self.names[name]
	return class, ok
}

func (self *Registry) Create(name string) (Block, error) {
	class, ok := self.names[name]
	if !ok {
		return nil, fmt.Errorf("unknown block '%v'", name)
	}
	block, err := self.create(class)
	if err != nil {
		return nil, fmt.Errorf("failed to create block '%v': %w", name, err)
	}
	return block.Interface().(Block), nil
}

func (self *Registry) Defaults() map[string]json.RawMessage {
	return maps.Clone(self.defaults)
}

func (self *Registry) LoadDefaults(values map[string]json.RawMessage) error {
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if len(self.variants(name)) == 0 {
			self.defaults[name] = values[name]
		} else if err := self.SetDefaults(name, values[name]); err != nil {
			return err
		}
	}
	return nil
}

func (self *Registry) SetDefaults(name string, data json.RawMessage) error {
	variants := self.variants(name)
	if len(variants) == 0 {
		return fmt.Errorf("unknown block '%v'", name)
	} else if len(data) == 0 {
		delete(self.defaults, name)
		return nil
	}
	for _, class := range variants {
		block := reflect.New(class)
		if err := resetConf(block); err != nil {
			return fmt.Errorf("failed to reset block '%v': %w", BlockName(class), err)
		} else if err = decodeConf(block, data); err != nil {
			return fmt.Errorf("failed to set defaults of block '%v': %w", BlockName(class), err)
		} else if err = checkConf(block); err != nil {
			return fmt.Errorf("failed to check defaults of block '%v': %w", BlockName(class), err)
		}
	}
	self.defaults[name] = slices.Clone(data)
	return nil
}

func (self *Registry) catalogConf(class reflect.Type) ([]CatalogField, error) {
	result, err := catalogFields(class, "Conf")
	if err != nil {
		return nil, err
	}
	factory := reflect.New(class)
	if err = resetConf(factory); err != nil {
		return nil, err
	}
	current, err := self.create(class)
	if err != nil {
		return nil, err
	}
	for index := range result {
		field := &result[index]
		name := field.Name
		if field.Factory, err = json.Marshal(factory.Elem().FieldByName("Conf").
			FieldByName(name).Interface()); err != nil {
			return nil, fmt.Errorf("failed to encode factory default of '%v': %w", name, err)
		} else if field.Default, err = json.Marshal(current.Elem().FieldByName("Conf").
			FieldByName(name).Interface()); err != nil {
			return nil, fmt.Errorf("failed to encode default of '%v': %w", name, err)
		}
	}
	return result, nil
}

func (self *Registry) create(class reflect.Type) (reflect.Value, error) {
	block := reflect.New(class)
	if err := resetConf(block); err != nil {
		return reflect.Value{}, err
	} else if data := self.defaults[blockBase(class)]; len(data) != 0 {
		if err = decodeConf(block, data); err != nil {
			return reflect.Value{}, err
		}
	}
	return block, nil
}

func (self *Registry) variants(name string) []reflect.Type {
	var result []reflect.Type
	for _, class := range self.classes {
		if blockBase(class) == name {
			result = append(result, class)
		}
	}
	return result
}
