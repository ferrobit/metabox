package symbols

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Candidate struct {
	Symbol   string   `json:"symbol"`
	Category Category `json:"category"`
	Name     string   `json:"name,omitempty"`
	Exchange string   `json:"exchange,omitempty"`
	Base     string   `json:"base,omitempty"`
	Quote    string   `json:"quote,omitempty"`
	Score    int      `json:"score"`
	Parts    []string `json:"parts"`
}

type quoteName struct {
	key    string
	symbol string
}

type lookup struct {
	tables     map[Category]map[string]*Entry
	quotes     []quoteName
	stopwords  map[string]bool
	suffixes   []string
	extensions map[string]bool
	months     string
	moex       *regexp.Regexp
}

type classifier struct {
	found map[string]*Candidate
	order []*Candidate
}

const (
	FileWeight    = 60
	FolderWeight  = 40
	FolderStep    = 10
	MinWeight     = 10
	MaxFolders    = 4
	StockFolders  = 2
	StockPercent  = 50
	RepeatBonus   = 20
	MaxPairPart   = 5
	MaxStock      = 5
	MaxFutureRoot = 4
	MinBase       = 2
)

func (self *Database) Classify(path string) []Candidate {
	self.lock.RLock()
	defer self.lock.RUnlock()
	return self.index.classify(path)
}

// NOTE: Spell returns the dictionary spelling of a symbol that is written in any case; false
// means that the dictionary does not know the symbol.
func (self *Database) Spell(name string) (string, bool) {
	for _, candidate := range self.Classify(name) {
		if strings.EqualFold(candidate.Symbol, name) {
			return candidate.Symbol, true
		}
	}
	return name, false
}

func partWeight(depth int) int {
	if depth == 0 {
		return FileWeight
	}
	return max(FolderWeight-(depth-1)*FolderStep, MinWeight)
}

func splitPath(path string) []string {
	result := []string{}
	for _, part := range strings.FieldsFunc(path, func(char rune) bool {
		return char == '/' || char == '\\'
	}) {
		if part != "." && part != ".." {
			result = append(result, part)
		}
	}
	return result
}

func isLetters(text string) bool {
	for index := range len(text) {
		if char := text[index]; char < 'A' || char > 'Z' {
			return false
		}
	}
	return text != ""
}

func isDigits(text string) bool {
	for index := range len(text) {
		if char := text[index]; char < '0' || char > '9' {
			return false
		}
	}
	return text != ""
}

func isYear(text string) bool {
	return isDigits(text) && (len(text) == 1 || len(text) == 2 || len(text) == 4)
}

func entryCandidate(entry *Entry, category Category) Candidate {
	return Candidate{Symbol: entry.Symbol, Category: category, Name: entry.Name,
		Exchange: entry.Exchange}
}

func makeLookup(file *File) lookup {
	result := lookup{tables: make(map[Category]map[string]*Entry),
		stopwords: make(map[string]bool), extensions: make(map[string]bool),
		months: strings.ToUpper(file.Rules.Months),
		moex:   regexp.MustCompile(`(?:^|[^A-Za-z0-9])([A-Za-z]{1,4})-(\d{1,2})\.(\d{2})(?:$|[^0-9])`)}
	for _, category := range Categories() {
		table := make(map[string]*Entry)
		entries := file.Symbols[string(category)]
		for index := range entries {
			entry := &entries[index]
			for _, name := range append([]string{entry.Symbol}, entry.Aliases...) {
				if key := normalize(name); key == "" {
					continue
				} else if _, ok := table[key]; !ok {
					table[key] = entry
				}
			}
		}
		result.tables[category] = table
	}
	for key, entry := range result.tables[CategoryCrypto] {
		if entry.Quote {
			result.quotes = append(result.quotes, quoteName{key: key, symbol: entry.Symbol})
		}
	}
	for key, entry := range result.tables[CategoryCurrency] {
		result.quotes = append(result.quotes, quoteName{key: key, symbol: entry.Symbol})
	}
	slices.SortFunc(result.quotes, func(left, right quoteName) int {
		if order := cmp.Compare(len(right.key), len(left.key)); order != 0 {
			return order
		}
		return cmp.Compare(left.key, right.key)
	})
	for _, word := range file.Rules.Stopwords {
		result.stopwords[normalize(word)] = true
	}
	for _, suffix := range file.Rules.Suffixes {
		if key := normalize(suffix); key != "" {
			result.suffixes = append(result.suffixes, key)
			result.stopwords[key] = true
		}
	}
	for _, extension := range file.Rules.Extensions {
		result.extensions[strings.ToLower(strings.TrimPrefix(extension, "."))] = true
	}
	return result
}

func (self *lookup) classify(path string) []Candidate {
	parts := splitPath(path)
	state := classifier{found: make(map[string]*Candidate)}
	for depth := range min(len(parts), MaxFolders+1) {
		part := parts[len(parts)-1-depth]
		text := part
		if depth == 0 {
			text = self.trimExtensions(part)
		}
		state.add(self.scan(text, depth <= StockFolders), partWeight(depth), part)
	}
	result := make([]Candidate, 0, len(state.order))
	for _, candidate := range state.order {
		if len(candidate.Parts) > 1 {
			candidate.Score += RepeatBonus
		}
		result = append(result, *candidate)
	}
	slices.SortStableFunc(result, func(left, right Candidate) int {
		return cmp.Compare(right.Score, left.Score)
	})
	return result
}

func (self *lookup) trimExtensions(name string) string {
	for {
		if index := strings.LastIndexByte(name, '.'); index <= 0 {
			return name
		} else if !self.extensions[strings.ToLower(name[index+1:])] {
			return name
		} else {
			name = name[:index]
		}
	}
}

func (self *lookup) words(text string) []string {
	result := []string{}
	for _, field := range strings.FieldsFunc(text, func(char rune) bool {
		return !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9')
	}) {
		if word := strings.ToUpper(field); len(word) >= MinBase && !isDigits(word) &&
			!self.stopwords[word] {
			result = append(result, word)
		}
	}
	return result
}

func (self *lookup) scan(text string, stocks bool) []Candidate {
	result := self.scanMoex(text)
	words := self.words(text)
	for index, word := range words {
		result = self.match(result, word, stocks)
		if index+1 < len(words) {
			if next := words[index+1]; len(word) <= MaxPairPart && len(next) <= MaxPairPart &&
				isLetters(word) && isLetters(next) {
				result = self.matchPair(result, word+next)
			}
		}
	}
	return result
}

func (self *lookup) scanMoex(text string) []Candidate {
	result := []Candidate{}
	if len(self.months) != 12 {
		return result
	}
	for _, match := range self.moex.FindAllStringSubmatch(text, -1) {
		entry := self.tables[CategoryFuture][normalize(match[1])]
		if month, err := strconv.Atoi(match[2]); err != nil || entry == nil || month < 1 ||
			month > 12 {
			continue
		} else {
			candidate := entryCandidate(entry, CategoryFuture)
			candidate.Base = candidate.Symbol
			candidate.Symbol += string(self.months[month-1]) + match[3]
			result = append(result, candidate)
		}
	}
	return result
}

func (self *lookup) variants(word string) []string {
	result := []string{word}
	for _, suffix := range self.suffixes {
		if len(word)-len(suffix) >= MinBase+1 && strings.HasSuffix(word, suffix) {
			result = append(result, word[:len(word)-len(suffix)])
		}
	}
	return result
}

func (self *lookup) match(result []Candidate, word string, stocks bool) []Candidate {
	for _, variant := range self.variants(word) {
		result = self.matchPair(result, variant)
		if entry := self.tables[CategoryCFD][variant]; entry != nil {
			result = append(result, entryCandidate(entry, CategoryCFD))
		}
		result = self.matchFuture(result, variant)
		if entry := self.tables[CategoryStock][variant]; stocks && entry != nil &&
			len(variant) <= MaxStock && isLetters(variant) {
			result = append(result, entryCandidate(entry, CategoryStock))
		}
	}
	return result
}

func (self *lookup) currency(code string) (*Entry, bool) {
	if entry := self.tables[CategoryMetal][code]; entry != nil {
		return entry, true
	}
	return self.tables[CategoryCurrency][code], false
}

func (self *lookup) matchPair(result []Candidate, text string) []Candidate {
	if len(text) == 6 {
		base, baseMetal := self.currency(text[:3])
		quote, quoteMetal := self.currency(text[3:])
		if base != nil && quote != nil && base != quote {
			category := CategoryCurrency
			if baseMetal || quoteMetal {
				category = CategoryMetal
			}
			baseSymbol, quoteSymbol := base.Symbol, quote.Symbol
			return append(result, Candidate{Symbol: baseSymbol + quoteSymbol, Category: category,
				Name: base.Name + " / " + quote.Name, Base: baseSymbol, Quote: quoteSymbol})
		}
	}
	for _, quote := range self.quotes {
		if len(text)-len(quote.key) < MinBase || !strings.HasSuffix(text, quote.key) {
			continue
		} else if base := self.tables[CategoryCrypto][text[:len(text)-len(quote.key)]]; base != nil {
			baseSymbol := base.Symbol
			return append(result, Candidate{Symbol: baseSymbol + quote.symbol,
				Category: CategoryCrypto, Name: base.Name, Base: baseSymbol, Quote: quote.symbol})
		}
	}
	return result
}

func (self *lookup) matchFuture(result []Candidate, text string) []Candidate {
	for index := range min(MaxFutureRoot, len(text)-2) {
		length := index + 1
		if !strings.ContainsRune(self.months, rune(text[length])) || !isYear(text[length+1:]) {
			continue
		} else if entry := self.tables[CategoryFuture][text[:length]]; entry != nil {
			candidate := entryCandidate(entry, CategoryFuture)
			candidate.Base, candidate.Symbol = candidate.Symbol, candidate.Symbol+text[length:]
			result = append(result, candidate)
		}
	}
	return result
}

func (self *classifier) add(candidates []Candidate, weight int, part string) {
	seen := make(map[string]bool)
	for _, candidate := range candidates {
		key := string(candidate.Category) + ":" + candidate.Symbol
		if seen[key] {
			continue
		}
		seen[key] = true
		score := weight
		if candidate.Category == CategoryStock {
			score = weight * StockPercent / 100
		}
		if current, ok := self.found[key]; ok {
			current.Score += score
			current.Parts = append(current.Parts, part)
		} else {
			candidate.Score, candidate.Parts = score, []string{part}
			self.found[key] = &candidate
			self.order = append(self.order, &candidate)
		}
	}
}
