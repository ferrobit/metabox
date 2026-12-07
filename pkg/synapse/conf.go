package synapse

import (
	"bytes"
	"cmp"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"orion.io/tools/metabox/pkg/defaults"
)

type timeSpan interface {
	Microsecond() uint64
}

type autoValue interface {
	Auto() bool
}

// NOTE: The built-in configurations of the blocks (blocks of defaults.json) by the base name of a
// NOTE: block ("average.SMA"); they come after the default tags, which only blocks outside
// NOTE: metabox use.
var builtinConfs = sync.OnceValues(func() (map[string]json.RawMessage, error) {
	result := map[string]json.RawMessage{}
	if err := defaults.Decode(&result, "blocks"); err != nil {
		return nil, err
	}
	return result, nil
})

func ResetConf(block Block) error {
	if err := resetConf(reflect.ValueOf(block)); err != nil {
		return fmt.Errorf("synapse.ResetConf failed: %w", err)
	}
	return nil
}

func MarshalChoice[T Choice](value T) ([]byte, error) {
	if choices := value.Choices(); value >= 0 && int(value) < len(choices) {
		return []byte(choices[value]), nil
	}
	return nil, fmt.Errorf("invalid %v (%v)", BlockName(reflect.TypeFor[T]()), int(value))
}

func UnmarshalChoice[T Choice](target *T, text []byte) error {
	if index := slices.Index((*target).Choices(), string(text)); index >= 0 {
		*target = T(index)
		return nil
	}
	return fmt.Errorf("unknown %v '%v'", BlockName(reflect.TypeFor[T]()), string(text))
}

// NOTE: CheckBlock checks a block before its Init: the values of Conf against the tags min, max
// and choices of their fields, and the inputs, which must be linked unless their tag optional is
// "true". The engine checks every block of a scheme so.
func CheckBlock(block Block) error {
	if err := checkBlock(reflect.ValueOf(block)); err != nil {
		return fmt.Errorf("synapse.CheckBlock failed: %w", err)
	}
	return nil
}

func ReadDefaults(path string) (map[string]json.RawMessage, error) {
	result := make(map[string]json.RawMessage)
	if path == "" {
		return result, nil
	} else if data, err := os.ReadFile(path); errors.Is(err, os.ErrNotExist) {
		return result, nil
	} else if err != nil {
		return nil, fmt.Errorf("synapse.ReadDefaults failed to read '%v': %w", path, err)
	} else if err = json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("synapse.ReadDefaults failed to decode '%v': %w", path, err)
	}
	return result, nil
}

func WriteDefaults(path string, values map[string]json.RawMessage) error {
	if path == "" {
		return nil
	} else if data, err := json.MarshalIndent(values, "", "\t"); err != nil {
		return fmt.Errorf("synapse.WriteDefaults failed to encode '%v': %w", path, err)
	} else if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("synapse.WriteDefaults failed to create folder of '%v': %w", path, err)
	} else if err = os.WriteFile(path+".tmp", append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("synapse.WriteDefaults failed to write '%v': %w", path, err)
	} else if err = os.Rename(path+".tmp", path); err != nil {
		return fmt.Errorf("synapse.WriteDefaults failed to replace '%v': %w", path, err)
	}
	return nil
}

func resetConf(block reflect.Value) error {
	conf := block.Elem().FieldByName("Conf")
	if !conf.IsValid() || conf.Kind() != reflect.Struct {
		return nil
	}
	conf.SetZero()
	for index := range conf.NumField() {
		field := conf.Type().Field(index)
		if text, ok := field.Tag.Lookup("default"); ok && field.IsExported() {
			if err := parseText(conf.Field(index), text); err != nil {
				return fmt.Errorf("failed to parse default of '%v': %w", field.Name, err)
			}
		}
	}
	name := blockBase(block.Type().Elem())
	if confs, err := builtinConfs(); err != nil {
		return fmt.Errorf("failed to read built-in configurations: %w", err)
	} else if data, ok := confs[name]; !ok {
		return nil
	} else {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err = decoder.Decode(conf.Addr().Interface()); err != nil {
			return fmt.Errorf("failed to decode built-in configuration of '%v': %w", name, err)
		}
	}
	return nil
}

func checkBlock(block reflect.Value) error {
	if err := checkConf(block); err != nil {
		return err
	}
	inputs := block.Elem().FieldByName("In")
	if !inputs.IsValid() || inputs.Kind() != reflect.Struct {
		return nil
	}
	for index := range inputs.NumField() {
		if field := inputs.Type().Field(index); field.IsExported() &&
			field.Type.Kind() == reflect.Pointer && inputs.Field(index).IsNil() && !optional(field) {
			return fmt.Errorf("unexpected <nil> input '%v'", field.Name)
		}
	}
	return nil
}

func optional(field reflect.StructField) bool {
	return field.Tag.Get("optional") == "true"
}

func checkConf(block reflect.Value) error {
	conf := block.Elem().FieldByName("Conf")
	if !conf.IsValid() || conf.Kind() != reflect.Struct {
		return nil
	}
	for index := range conf.NumField() {
		if field := conf.Type().Field(index); !field.IsExported() {
			continue
		} else if err := checkField(conf.Field(index), field); err != nil {
			return fmt.Errorf("invalid configuration '%v': %w", field.Name, err)
		}
	}
	return nil
}

func checkField(value reflect.Value, field reflect.StructField) error {
	if err := checkChoice(value, field); err != nil {
		return err
	} else if auto, ok := value.Interface().(autoValue); ok && auto.Auto() {
		return nil
	}
	for _, bound := range []string{"min", "max"} {
		text, ok := field.Tag.Lookup(bound)
		if !ok {
			continue
		}
		limit := reflect.New(field.Type).Elem()
		if err := parseText(limit, text); err != nil {
			return fmt.Errorf("failed to parse %v '%v': %w", bound, text, err)
		} else if order, err := compareValues(value, limit); err != nil {
			return err
		} else if bound == "min" && order < 0 {
			return fmt.Errorf("value (%v) is less than %v", value.Interface(), text)
		} else if bound == "max" && order > 0 {
			return fmt.Errorf("value (%v) is more than %v", value.Interface(), text)
		}
	}
	return nil
}

func checkChoice(value reflect.Value, field reflect.StructField) error {
	marshaler, ok := value.Interface().(encoding.TextMarshaler)
	if _, chooser := value.Interface().(Chooser); !ok || !chooser {
		return nil
	} else if data, err := marshaler.MarshalText(); err != nil {
		return err
	} else if text, ok := field.Tag.Lookup("choices"); ok &&
		!slices.Contains(strings.Split(text, ","), string(data)) {
		return fmt.Errorf("'%v' is not one of '%v'", string(data), text)
	}
	return nil
}

func compareValues(value reflect.Value, limit reflect.Value) (int, error) {
	if span, ok := value.Interface().(timeSpan); ok {
		return cmp.Compare(span.Microsecond(), limit.Interface().(timeSpan).Microsecond()), nil
	}
	switch {
	case value.CanInt():
		return cmp.Compare(value.Int(), limit.Int()), nil
	case value.CanUint():
		return cmp.Compare(value.Uint(), limit.Uint()), nil
	case value.CanFloat() && math.IsNaN(value.Float()):
		return 0, errors.New("value is not a number")
	case value.CanFloat():
		return cmp.Compare(value.Float(), limit.Float()), nil
	default:
		return 0, fmt.Errorf("unexpected bounds of '%v'", TypeName(value.Type()))
	}
}

func decodeConf(block reflect.Value, data json.RawMessage) error {
	conf := block.Elem().FieldByName("Conf")
	if !conf.IsValid() || conf.Kind() != reflect.Struct {
		return errors.New("block has no configuration")
	} else if err := json.Unmarshal(data, conf.Addr().Interface()); err != nil {
		return fmt.Errorf("failed to decode configuration: %w", err)
	}
	return nil
}

func parseText(target reflect.Value, text string) error {
	if unmarshaler, ok := target.Addr().Interface().(encoding.TextUnmarshaler); ok {
		return unmarshaler.UnmarshalText([]byte(text))
	}
	switch kind := target.Kind(); kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if scalar, err := strconv.ParseInt(text, 0, target.Type().Bits()); err == nil {
			target.SetInt(scalar)
		} else {
			return fmt.Errorf("cannot parse %q as %v: %w", text, kind, err)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if scalar, err := strconv.ParseUint(text, 0, target.Type().Bits()); err == nil {
			target.SetUint(scalar)
		} else {
			return fmt.Errorf("cannot parse %q as %v: %w", text, kind, err)
		}
	case reflect.Float32, reflect.Float64:
		if scalar, err := strconv.ParseFloat(text, target.Type().Bits()); err == nil {
			target.SetFloat(scalar)
		} else {
			return fmt.Errorf("cannot parse %q as %v: %w", text, kind, err)
		}
	case reflect.Bool:
		if scalar, err := strconv.ParseBool(text); err == nil {
			target.SetBool(scalar)
		} else {
			return fmt.Errorf("cannot parse %q as %v: %w", text, kind, err)
		}
	case reflect.String:
		target.SetString(text)
	default:
		return fmt.Errorf("unsupported type '%v'", TypeName(target.Type()))
	}
	return nil
}
