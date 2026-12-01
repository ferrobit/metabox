package synapse

import (
	"encoding"
	"math"
	"math/cmplx"
	"reflect"
)

// NOTE: EngineState is what the outputs of the blocks hold after the last tick: Time is the time
// of that tick (milliseconds), every port is named as the links name it ("sma.Out.Out").
type EngineState struct {
	Ready bool        `json:"ready"`
	Time  any         `json:"time"`
	Ports []PortState `json:"ports"`
}

type PortState struct {
	Port  string `json:"port"`
	Value any    `json:"value"`
}

type arraySummary interface {
	summary() (int, int, uint64, any)
}

const stateDepth = 3

func stateOf(value reflect.Value, depth int) any {
	if !value.IsValid() || depth > stateDepth {
		return nil
	} else if value.CanAddr() {
		if array, ok := value.Addr().Interface().(arraySummary); ok {
			length, capacity, pushed, last := array.summary()
			return map[string]any{"length": length, "capacity": capacity, "pushed": pushed,
				"last": stateOf(reflect.ValueOf(last), depth+1)}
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
// count of pushed values and last value, structures by their exported fields. The engine must not
// run meanwhile: the caller reads it between two ticks.
func (self *Engine) State() EngineState {
	result := EngineState{Ready: self.ready, Ports: []PortState{}}
	if self.ready {
		result.Time = stateOf(reflect.ValueOf(self.tick.Time), 0)
	}
	for _, entry := range self.blocks {
		block := reflect.ValueOf(entry.block)
		if block.Kind() != reflect.Pointer {
			continue
		}
		outputs := block.Elem().FieldByName("Out")
		if !outputs.IsValid() || outputs.Kind() != reflect.Struct {
			continue
		}
		for index := range outputs.NumField() {
			if field := outputs.Type().Field(index); field.IsExported() {
				result.Ports = append(result.Ports, PortState{Port: entry.name + ".Out." + field.Name,
					Value: stateOf(outputs.Field(index), 0)})
			}
		}
	}
	return result
}
