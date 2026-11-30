package synapse

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
)

type Registry struct {
	classes []reflect.Type
	names   map[string]reflect.Type
}

func NewRegistry(classes ...reflect.Type) (*Registry, error) {
	result := &Registry{names: make(map[string]reflect.Type)}
	for _, class := range classes {
		if err := result.Register(class); err != nil {
			return nil, fmt.Errorf("failed to register block '%v': %w", class, err)
		}
	}
	return result, nil
}

func BlockName(class reflect.Type) string {
	return regexp.MustCompile(`[\w.-]+/`).ReplaceAllString(class.String(), "")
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
	} else {
		self.classes = append(self.classes, class)
		self.names[name] = class
		return nil
	}
}

func (self *Registry) Classes() []reflect.Type {
	return self.classes
}

func (self *Registry) Find(name string) (reflect.Type, bool) {
	class, ok := self.names[name]
	return class, ok
}

func (self *Registry) Create(name string) (Block, error) {
	if class, ok := self.names[name]; !ok {
		return nil, fmt.Errorf("unknown block '%v'", name)
	} else {
		return reflect.New(class).Interface().(Block), nil
	}
}
