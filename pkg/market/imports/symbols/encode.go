package symbols

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const FileHeader = "# metabox symbol dictionary.\n" +
	"# Entries with origin \"builtin\" are restored from the program on every load,\n" +
	"# entries with origin \"download\" are replaced by updates, all other entries are kept.\n"

func encodeFile(file *File) []byte {
	var builder strings.Builder
	builder.WriteString(FileHeader)
	builder.WriteString("version = " + strconv.Itoa(file.Version) + "\n\n[rules]\n")
	builder.WriteString("extensions = " + quoteList(file.Rules.Extensions) + "\n")
	builder.WriteString("months = " + quoteString(file.Rules.Months) + "\n")
	builder.WriteString("stopwords = " + quoteList(file.Rules.Stopwords) + "\n")
	builder.WriteString("suffixes = " + quoteList(file.Rules.Suffixes) + "\n\n[sources]\n")
	for _, name := range sortedKeys(file.Sources) {
		builder.WriteString(name + " = " + quoteList(file.Sources[name]) + "\n")
	}
	builder.WriteString("\n[updated]\n")
	for _, name := range sortedKeys(file.Updated) {
		builder.WriteString(name + " = " + file.Updated[name].UTC().Format(time.RFC3339) + "\n")
	}
	builder.WriteString("\n[symbols]\n")
	for _, category := range Categories() {
		builder.WriteString(string(category) + " = [\n")
		for _, entry := range file.Symbols[string(category)] {
			builder.WriteString("  " + encodeEntry(&entry) + ",\n")
		}
		builder.WriteString("]\n")
	}
	return []byte(builder.String())
}

func encodeEntry(entry *Entry) string {
	fields := []string{"symbol = " + quoteString(entry.Symbol)}
	if entry.Name != "" {
		fields = append(fields, "name = "+quoteString(entry.Name))
	}
	if entry.Exchange != "" {
		fields = append(fields, "exchange = "+quoteString(entry.Exchange))
	}
	if len(entry.Aliases) != 0 {
		fields = append(fields, "aliases = "+quoteList(entry.Aliases))
	}
	if entry.Quote {
		fields = append(fields, "quote = true")
	}
	if entry.Origin == OriginBuiltin || entry.Origin == OriginDownload {
		fields = append(fields, "origin = "+quoteString(string(entry.Origin)))
	}
	return "{ " + strings.Join(fields, ", ") + " }"
}

func sortedKeys[T any](values map[string]T) []string {
	result := make([]string, 0, len(values))
	for name := range values {
		result = append(result, name)
	}
	slices.Sort(result)
	return result
}

func quoteList(values []string) string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = quoteString(value)
	}
	return "[" + strings.Join(result, ", ") + "]"
}

func quoteString(text string) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for _, char := range text {
		if char == '"' || char == '\\' {
			builder.WriteByte('\\')
			builder.WriteRune(char)
		} else if char < 0x20 || char == 0x7f {
			builder.WriteString(fmt.Sprintf("\\u%04X", char))
		} else {
			builder.WriteRune(char)
		}
	}
	builder.WriteByte('"')
	return builder.String()
}
