package catalog

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/import/walker"
	"orion.io/tools/metabox/pkg/market/quote"
)

type PlanFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type PlanGroup struct {
	Provider     string           `json:"provider"`
	Symbol       string           `json:"symbol"`
	Target       string           `json:"target"`
	Exists       bool             `json:"exists"`
	Category     symbols.Category `json:"category"`
	Score        int              `json:"score"`
	Format       quote.Format     `json:"format"`
	Version      quote.Version    `json:"version"`
	Title        string           `json:"title"`
	Data         quote.Data       `json:"data"`
	Timeframe    string           `json:"timeframe"`
	Alternatives []string         `json:"alternatives"`
	Files        []PlanFile       `json:"files"`
	Size         int64            `json:"size"`
}

type SkippedFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	Reason string `json:"reason"`
}

type Plan struct {
	Kind      string              `json:"kind"`
	Provider  string              `json:"provider"`
	Root      string              `json:"root"`
	Symbols   []string            `json:"symbols"`
	Stored    map[string][]string `json:"stored"`
	Groups    []PlanGroup         `json:"groups"`
	Skipped   []SkippedFile       `json:"skipped"`
	Files     int                 `json:"files"`
	Databases int                 `json:"databases"`
	Size      int64               `json:"size"`
}

type symbolGuess struct {
	symbol       string
	category     symbols.Category
	score        int
	alternatives []string
}

type planBuilder struct {
	catalog *Catalog
	plan    *Plan
	groups  map[string]int
	factory *imports.Factory
	words   *symbols.Database
	head    []byte
	base    string
}

const (
	DecoderScore    = 100
	MaxAlternatives = 3
	MaxSkipped      = 1000
)

func (self *Catalog) Scan(ctx context.Context, kind, provider, root string,
	factory *imports.Factory, dictionary *symbols.Database) (Plan, error) {
	result, err := self.internalScan(ctx, kind, provider, root, factory, dictionary)
	if err != nil {
		return Plan{}, fmt.Errorf("catalog.Scan failed: %w", err)
	}
	slices.SortStableFunc(result.Groups, comparePlanGroups)
	return result, nil
}

func (self *Catalog) internalScan(ctx context.Context, kind, provider, root string,
	factory *imports.Factory, dictionary *symbols.Database) (Plan, error) {
	name, err := self.importProvider(kind, provider)
	if err != nil {
		return Plan{}, err
	} else if !filepath.IsAbs(root) {
		return Plan{}, fmt.Errorf("%w: path '%v' is not absolute", ErrInvalidName, root)
	}
	result := Plan{Kind: kind, Provider: name, Root: filepath.Clean(root), Symbols: []string{},
		Stored: make(map[string][]string), Groups: []PlanGroup{}, Skipped: []SkippedFile{}}
	builder := planBuilder{catalog: self, plan: &result, groups: make(map[string]int),
		factory: factory, words: dictionary, head: make([]byte, imports.HeadSize),
		base: sourceBase(result.Root)}
	if name != "" {
		result.Symbols = builder.stored(name)
	}
	databases, err := self.findDatabases(ctx, result.Root)
	if err != nil {
		return Plan{}, fmt.Errorf("failed to find databases in '%v': %w", result.Root, err)
	}
	for _, source := range databases {
		builder.addDatabase(source)
	}
	if isDatabaseConfig(result.Root) {
		return result, nil
	} else if err = walker.WalkSkipping(result.Root, func(file *walker.File) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return builder.add(file)
	}, IsDatabase); err != nil {
		return Plan{}, fmt.Errorf("failed to scan '%v': %w", result.Root, err)
	}
	return result, nil
}

// NOTE: Groups go in the order of their symbols, groups without a symbol go last.
func comparePlanGroups(left, right PlanGroup) int {
	if left.Symbol != "" && right.Symbol == "" {
		return -1
	} else if left.Symbol == "" && right.Symbol != "" {
		return 1
	} else if result := CompareSymbols(left.Symbol, right.Symbol); result != 0 {
		return result
	}
	return cmp.Compare(timeframeLength(left.Timeframe), timeframeLength(right.Timeframe))
}

func guessSymbol(dictionary *symbols.Database, decoded, filePath string) symbolGuess {
	result := symbolGuess{}
	candidates := dictionary.Classify(filePath)
	if decoded != "" {
		result.symbol, result.score = decoded, DecoderScore
		if found := dictionary.Classify(decoded); len(found) != 0 {
			result.symbol, result.category = found[0].Symbol, found[0].Category
		}
	} else if len(candidates) != 0 {
		result.symbol, result.category = candidates[0].Symbol, candidates[0].Category
		result.score = candidates[0].Score
	}
	for _, candidate := range candidates {
		if candidate.Symbol != result.symbol && len(result.alternatives) < MaxAlternatives &&
			!slices.Contains(result.alternatives, candidate.Symbol) {
			result.alternatives = append(result.alternatives, candidate.Symbol)
		}
	}
	return result
}

// NOTE: Importers get the whole path of a file: MetaTrader 5 history files have the symbol in
// the name of their folder, not in their own name.
func sourceBase(root string) string {
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		return filepath.Dir(root)
	}
	return root
}

func sourcePath(base, name string) string {
	return filepath.Join(base, filepath.FromSlash(name))
}

func (self *Catalog) providerSymbols(kind, provider string) ([]string, string, error) {
	path, name, err := self.providerPath(kind, provider)
	if err != nil {
		return nil, "", err
	} else if _, err = os.Stat(path); err != nil {
		return nil, "", fmt.Errorf("failed to find provider '%v': %w", provider, err)
	} else if symbols, err := self.symbolNames(path); err != nil {
		return nil, "", fmt.Errorf("failed to list symbols of '%v': %w", name, err)
	} else {
		return symbols, name, nil
	}
}

func (self *planBuilder) add(file *walker.File) error {
	count, err := io.ReadFull(file.Reader, self.head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("failed to read file head: %w", err)
	}
	size := max(file.Size, 0)
	self.plan.Files, self.plan.Size = self.plan.Files+1, self.plan.Size+size
	matches := self.factory.Detect(sourcePath(self.base, file.Path), self.head[:count])
	if len(matches) == 0 {
		self.skip(file.Path, size, "unknown file format")
		return nil
	}
	guess := guessSymbol(self.words, matches[0].Symbol, file.Path)
	info, data := matches[0].Importer.Info(), imports.DataOf(matches[0].Importer)
	provider := self.plan.Provider
	if provider == "" {
		if provider, err = NormalizeName(info.ProviderID); err != nil {
			self.skip(file.Path, size, "provider of the format is not known")
			return nil
		}
	}
	key := guess.symbol + "\x00" + string(info.Format) + "\x00" + string(info.Version) + "\x00" +
		matches[0].Timeframe
	index, ok := self.groups[key]
	if !ok {
		index = len(self.plan.Groups)
		self.groups[key] = index
		group := PlanGroup{Provider: provider, Symbol: guess.symbol, Category: guess.category,
			Score: guess.score, Format: info.Format, Version: info.Version, Title: info.Title,
			Data: data, Timeframe: matches[0].Timeframe, Alternatives: guess.alternatives,
			Files: []PlanFile{}}
		if target, err := self.target(guess.symbol, group); err == nil {
			group.Target, group.Exists = MatchSymbol(self.stored(provider),
				SpellSymbol(self.words, strings.ToLower(target)))
		}
		self.plan.Groups = append(self.plan.Groups, group)
	}
	group := &self.plan.Groups[index]
	group.Files = append(group.Files, PlanFile{Path: file.Path, Size: size})
	group.Size += size
	return nil
}

// NOTE: A provider that is not on disk yet has no symbols: it is created by the import.
func (self *planBuilder) stored(provider string) []string {
	if result, ok := self.plan.Stored[provider]; ok {
		return result
	}
	result, _, err := self.catalog.providerSymbols(self.plan.Kind, provider)
	if err != nil {
		result = []string{}
	}
	self.plan.Stored[provider] = result
	return result
}

func (self *planBuilder) skip(name string, size int64, reason string) {
	if len(self.plan.Skipped) < MaxSkipped {
		self.plan.Skipped = append(self.plan.Skipped, SkippedFile{Path: name, Size: size,
			Reason: reason})
	}
}

func (self *planBuilder) target(symbol string, group PlanGroup) (string, error) {
	if group.Data == quote.DataCandles {
		return RatesName(symbol, group.Timeframe)
	}
	return NormalizeSymbol(symbol)
}
