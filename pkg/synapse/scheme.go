package synapse

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Scheme struct {
	Blocks []SchemeBlock `json:"blocks"`
	Links  []SchemeLink  `json:"links"`
}

type SchemeBlock struct {
	ID    string          `json:"id"`
	Block string          `json:"block"`
	Type  string          `json:"type"`
	Conf  json.RawMessage `json:"conf,omitempty"`
	X     float64         `json:"x"`
	Y     float64         `json:"y"`
}

type SchemeLink struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type SchemeInfo struct {
	Name     string `json:"name"`
	Modified int64  `json:"modified"`
	Blocks   int    `json:"blocks"`
}

const (
	SchemeExtension = ".json"
	SchemeNameLimit = 64
)

func CheckSchemeName(name string) error {
	if name == "" || len(name) > SchemeNameLimit || strings.TrimSpace(name) != name ||
		strings.HasPrefix(name, ".") {
		return fmt.Errorf("invalid scheme name '%v'", name)
	}
	for _, letter := range name {
		if !strings.ContainsRune("-_. ", letter) && (letter < '0' || letter > '9') &&
			(letter < 'a' || letter > 'z') && (letter < 'A' || letter > 'Z') {
			return fmt.Errorf("invalid scheme name '%v'", name)
		}
	}
	return nil
}

func ReadSchemes(folder string) ([]SchemeInfo, error) {
	result := []SchemeInfo{}
	if folder == "" {
		return result, nil
	}
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return result, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to read scheme folder '%v': %w", folder, err)
	}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), SchemeExtension)
		if !ok || entry.IsDir() || CheckSchemeName(name) != nil {
			continue
		}
		if info, err := entry.Info(); err != nil {
			return nil, fmt.Errorf("failed to read scheme '%v': %w", name, err)
		} else if scheme, err := ReadScheme(folder, name); err != nil {
			return nil, err
		} else {
			result = append(result, SchemeInfo{Name: name, Modified: info.ModTime().UnixMilli(),
				Blocks: len(scheme.Blocks)})
		}
	}
	return result, nil
}

func ReadScheme(folder string, name string) (Scheme, error) {
	var result Scheme
	if err := CheckSchemeName(name); err != nil {
		return result, err
	} else if data, err := os.ReadFile(schemePath(folder, name)); err != nil {
		return result, fmt.Errorf("failed to read scheme '%v': %w", name, err)
	} else if err = json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("failed to parse scheme '%v': %w", name, err)
	} else if err = result.Check(); err != nil {
		return result, fmt.Errorf("failed to check scheme '%v': %w", name, err)
	}
	return result, nil
}

func WriteScheme(folder string, name string, scheme Scheme) error {
	path := schemePath(folder, name)
	temporary := path + ".tmp"
	if folder == "" {
		return errors.New("unexpected empty scheme folder")
	} else if err := CheckSchemeName(name); err != nil {
		return err
	} else if err = scheme.Check(); err != nil {
		return fmt.Errorf("failed to check scheme '%v': %w", name, err)
	} else if data, err := json.MarshalIndent(scheme, "", "\t"); err != nil {
		return fmt.Errorf("failed to encode scheme '%v': %w", name, err)
	} else if err = os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("failed to create scheme folder '%v': %w", folder, err)
	} else if err = os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("failed to write scheme '%v': %w", name, err)
	} else if err = os.Rename(temporary, path); err != nil {
		return fmt.Errorf("failed to replace scheme '%v': %w", name, err)
	}
	return nil
}

func RemoveScheme(folder string, name string) error {
	if err := CheckSchemeName(name); err != nil {
		return err
	} else if err = os.Remove(schemePath(folder, name)); err != nil {
		return fmt.Errorf("failed to remove scheme '%v': %w", name, err)
	}
	return nil
}

func schemePath(folder string, name string) string {
	return filepath.Join(folder, name+SchemeExtension)
}

func (self *Scheme) Check() error {
	if self.Blocks == nil {
		self.Blocks = []SchemeBlock{}
	}
	if self.Links == nil {
		self.Links = []SchemeLink{}
	}
	identities := make(map[string]bool, len(self.Blocks))
	for index, block := range self.Blocks {
		if block.ID == "" || strings.Contains(block.ID, ".") {
			return fmt.Errorf("invalid identity '%v' of block %v", block.ID, index)
		} else if identities[block.ID] {
			return fmt.Errorf("duplicate block '%v'", block.ID)
		} else if block.Block == "" {
			return fmt.Errorf("unexpected empty name of block '%v'", block.ID)
		}
		identities[block.ID] = true
	}
	targets := make(map[string]bool, len(self.Links))
	for _, link := range self.Links {
		if err := checkEnd(link.From, "Out", identities); err != nil {
			return fmt.Errorf("failed to check link '%v': %w", link.From, err)
		} else if err = checkEnd(link.To, "In", identities); err != nil {
			return fmt.Errorf("failed to check link '%v': %w", link.To, err)
		} else if targets[link.To] {
			return fmt.Errorf("input '%v' has more than one link", link.To)
		}
		targets[link.To] = true
	}
	return nil
}

func checkEnd(end string, port string, identities map[string]bool) error {
	if parts := strings.Split(end, "."); len(parts) != 3 || parts[2] == "" {
		return fmt.Errorf("invalid port '%v'", end)
	} else if parts[1] != port {
		return fmt.Errorf("unexpected port group '%v'", parts[1])
	} else if !identities[parts[0]] {
		return fmt.Errorf("unknown block '%v'", parts[0])
	}
	return nil
}
