package data

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/PuerkitoBio/goquery"
)

const preloadedStateMarker = "window.__PRELOADED_STATE__ = JSON.parse('"

func parsePreloadedState(doc *goquery.Document, v any) (bool, error) {
	var payload string
	var found bool

	doc.Find("script").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		text := s.Text()
		idx := strings.Index(text, preloadedStateMarker)
		if idx == -1 {
			return true
		}

		rest := text[idx+len(preloadedStateMarker):]
		end := -1
		for i := 0; i < len(rest); i++ {
			if rest[i] == '\\' {
				i++
				continue
			}
			if rest[i] == '\'' {
				end = i
				break
			}
		}
		if end == -1 {
			return true
		}

		decoded, err := unquoteJSString(rest[:end])
		if err != nil {
			return true
		}

		payload = decoded
		found = true
		return false
	})

	if !found {
		return false, nil
	}

	if err := json.Unmarshal([]byte(payload), v); err != nil {
		return false, err
	}

	return true, nil
}

func unquoteJSString(s string) (string, error) {
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}

		i++
		if i >= len(s) {
			return "", fmt.Errorf("unterminated escape sequence")
		}

		switch s[i] {
		case '\\', '\'', '"', '/':
			b.WriteByte(s[i])
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte('\v')
		case '0':
			b.WriteByte(0)
		case 'u':
			r, next, err := parseUnicodeEscape(s, i+1)
			if err != nil {
				return "", err
			}
			i = next - 1
			b.WriteRune(r)
		default:
			b.WriteByte(s[i])
		}
	}

	return b.String(), nil
}

func parseUnicodeEscape(s string, start int) (rune, int, error) {
	if start+4 > len(s) {
		return 0, 0, fmt.Errorf("short unicode escape sequence")
	}

	n, err := strconv.ParseUint(s[start:start+4], 16, 16)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid unicode escape sequence: %w", err)
	}

	r := rune(n)
	next := start + 4

	if utf16.IsSurrogate(r) && r >= 0xD800 && r <= 0xDBFF &&
		next+6 <= len(s) && s[next] == '\\' && s[next+1] == 'u' {
		low, err := strconv.ParseUint(s[next+2:next+6], 16, 16)
		if err == nil {
			combined := utf16.DecodeRune(r, rune(low))
			if combined != utf8ReplacementChar {
				return combined, next + 6, nil
			}
		}
	}

	return r, next, nil
}

const utf8ReplacementChar = '\uFFFD'
