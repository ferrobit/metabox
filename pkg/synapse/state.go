package synapse

import (
	"encoding"
	"encoding/json"
	"math"
	"math/cmplx"
	"reflect"
)

// NOTE: EngineState is what the outputs of the blocks hold after the last tick: Time is the time
// of that tick (milliseconds), every port is named as the links name it ("sma.Out.Out"). Blocks
// are the blocks in the order they run.
type EngineState struct {
	Ready  bool         `json:"ready"`
	Time   any          `json:"time"`
	Ports  []PortState  `json:"ports"`
	Blocks []BlockState `json:"blocks"`
}

type PortState struct {
	Port  string `json:"port"`
	Value any    `json:"value"`
}

// NOTE: BlockState is a block as the engine runs it: its name on the scheme, its class, what its
// configuration holds (the values as a scheme file writes them) and the output every input takes
// its value from (From is empty for an input without a link).
type BlockState struct {
	Name   string       `json:"name"`
	Class  string       `json:"class"`
	Conf   []ConfState  `json:"conf"`
	Inputs []InputState `json:"inputs"`
}

type ConfState struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

type InputState struct {
	Port string `json:"port"`
	From string `json:"from"`
}

type arraySummary interface {
	summary() (int, int, uint64, any, any)
}

const stateDepth = 3

func stateOf(value reflect.Value, depth int) any {
	if !value.IsValid() || depth > stateDepth {
		return nil
	} else if value.CanAddr() {
		if array, ok := value.Addr().Interface().(arraySummary); ok {
			length, capacity, pushed, first, last := array.summary()
			return map[string]any{"length": length, "capacity": capacity, "pushed": pushed,
				"first": stateOf(reflect.ValueOf(first), depth+1),
				"last":  stateOf(reflect.ValueOf(last), depth+1)}
		}
	}
	switch item := value.Interface().(type) {
	case Time:
		return float64(item.Microsecond()) / 1000
	case Period:
		return item.Seconds()
	case complex128:
		return stateNumber(cmplx.Abs(item))
	case encoding.TextMarshaler:
		if text, err := item.MarshalText(); err == nil {
			return string(text)
		}
		return nil
	}
	switch value.Kind() {
	case reflect.Bool:
		return value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return value.Uint()
	case reflect.Float32, reflect.Float64:
		return stateNumber(value.Float())
	case reflect.String:
		return value.String()
	case reflect.Pointer:
		if value.IsNil() {
			return nil
		}
		return stateOf(value.Elem(), depth+1)
	case reflect.Slice:
		return map[string]any{"length": value.Len()}
	case reflect.Struct:
		return stateFields(value, depth)
	default:
		return nil
	}
}

func stateFields(value reflect.Value, depth int) any {
	result := map[string]any{}
	for index := range value.NumField() {
		if field := value.Type().Field(index); field.IsExported() {
			result[field.Name] = stateOf(value.Field(index), depth+1)
		}
	}
	return result
}

func stateNumber(value float64) any {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return nil
	}
	return value
}

// NOTE: State reads the outputs as plain values: numbers (null when not a number), times in
// milliseconds, periods in seconds, waves by their amplitude, arrays by their length, capacity,
// count of pushed values, first and last value, structures by their exported fields. The engine
// must not run meanwhile: the caller reads it between two ticks.
func (self *Engine) State() EngineState {
	result := EngineState{Ready: self.ready, Ports: []PortState{},
		Blocks: make([]BlockState, 0, len(self.blocks))}
	if self.ready {
		result.Time = stateOf(reflect.ValueOf(self.tick.Time), 0)
	}
	for _, entry := range self.blocks {
		state := BlockState{Name: entry.name, Class: entry.class, Conf: []ConfState{},
			Inputs: []InputState{}}
		block := reflect.ValueOf(entry.block)
		if block.Kind() != reflect.Pointer {
			result.Blocks = append(result.Blocks, state)
			continue
		}
		for _, field := range stateGroup(block, "Conf") {
			state.Conf = append(state.Conf, ConfState{Name: field.name, Value: confOf(field.value)})
		}
		for _, field := range stateGroup(block, "In") {
			state.Inputs = append(state.Inputs, InputState{Port: field.name,
				From: entry.sources[field.name]})
		}
		for _, field := range stateGroup(block, "Out") {
			result.Ports = append(result.Ports, PortState{Port: entry.name + ".Out." + field.name,
				Value: stateOf(field.value, 0)})
		}
		result.Blocks = append(result.Blocks, state)
	}
	return result
}

type stateField struct {
	name  string
	value reflect.Value
}

func stateGroup(block reflect.Value, name string) []stateField {
	group := block.Elem().FieldByName(name)
	if !group.IsValid() || group.Kind() != reflect.Struct {
		return nil
	}
	result := make([]stateField, 0, group.NumField())
	for index := range group.NumField() {
		if field := group.Type().Field(index); field.IsExported() {
			result = append(result, stateField{name: field.Name, value: group.Field(index)})
		}
	}
	return result
}

// NOTE: A value of the configuration that JSON cannot write (a number that is not one) is null.
func confOf(value reflect.Value) json.RawMessage {
	if text, err := json.Marshal(value.Addr().Interface()); err == nil {
		return text
	}
	return json.RawMessage("null")
}
