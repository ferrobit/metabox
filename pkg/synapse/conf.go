package synapse

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
)

func ResetConf(block Block) error {
	if err := resetConf(reflect.ValueOf(block)); err != nil {
		return fmt.Errorf("synapse.ResetConf failed: %w", err)
	}
	return nil
}

func MarshalChoice(choices []string, index int) ([]byte, error) {
	if index < 0 || index >= len(choices) {
		return nil, fmt.Errorf("invalid choice (%v)", index)
	}
	return []byte(choices[index]), nil
}

func UnmarshalChoice(choices []string, text []byte) (int, error) {
	if index := slices.Index(choices, string(text)); index >= 0 {
		return index, nil
	}
	return 0, fmt.Errorf("unknown choice '%v'", string(text))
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
	return nil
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
		return fmt.Errorf("unsupported type '%v'", BlockName(target.Type()))
	}
	return nil
}
