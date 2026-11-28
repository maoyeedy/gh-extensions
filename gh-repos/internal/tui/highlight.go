package tui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// highlightCode splits content into display lines and applies adaptive 16-color
// ANSI syntax highlighting unless noColor is true.
func highlightCode(content, filename, language string, noColor bool) []string {
	normalized := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(content)
	if normalized == "" {
		return nil
	}
	if noColor {
		return splitCodeLines(normalized)
	}

	lexer := lexers.Match(filename)
	if lexer == nil && language != "" {
		lexer = lexers.Get(language)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	iter, err := lexer.Tokenise(nil, normalized)
	if err != nil {
		return splitCodeLines(normalized)
	}

	return splitCodeLines(formatANSITokens(iter))
}

func formatANSITokens(iter chroma.Iterator) string {
	var b strings.Builder
	for token := iter(); token != chroma.EOF; token = iter() {
		sgr := ansiSGRForToken(token.Type)
		if sgr == "" {
			b.WriteString(token.Value)
			continue
		}
		lines := strings.Split(token.Value, "\n")
		for i, seg := range lines {
			if i > 0 {
				b.WriteByte('\n')
			}
			if seg == "" {
				continue
			}
			b.WriteString(sgr)
			b.WriteString(seg)
			b.WriteString("\x1b[0m")
		}
	}
	return b.String()
}

// ansiSGRForToken maps chroma tokens to terminal-adaptive 16-color ANSI SGR
// codes so foreground defaults adapt cleanly to both light and dark themes.
func ansiSGRForToken(tt chroma.TokenType) string {
	switch {
	case tt.InCategory(chroma.Comment):
		return "\x1b[2m"
	case tt == chroma.KeywordType:
		return "\x1b[36m"
	case tt.InCategory(chroma.Keyword) || tt == chroma.OperatorWord:
		return "\x1b[35m"
	case tt.InCategory(chroma.LiteralString):
		return "\x1b[32m"
	case tt.InCategory(chroma.LiteralNumber):
		return "\x1b[33m"
	case tt.InSubCategory(chroma.NameFunction),
		tt == chroma.NameClass,
		tt == chroma.NameTag,
		tt == chroma.NameDecorator,
		tt == chroma.NameNamespace:
		return "\x1b[34m"
	case tt.InSubCategory(chroma.NameBuiltin),
		tt == chroma.NameAttribute,
		tt == chroma.NameConstant,
		tt.InSubCategory(chroma.NameVariable):
		return "\x1b[36m"
	case tt == chroma.GenericHeading, tt == chroma.GenericSubheading:
		return "\x1b[1;34m"
	case tt == chroma.GenericStrong:
		return "\x1b[1m"
	case tt == chroma.GenericEmph:
		return "\x1b[3m"
	case tt == chroma.GenericInserted:
		return "\x1b[32m"
	case tt == chroma.GenericDeleted, tt == chroma.Error:
		return "\x1b[31m"
	default:
		return ""
	}
}

func splitCodeLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return []string{""}
	}
	return strings.Split(s, "\n")
}
