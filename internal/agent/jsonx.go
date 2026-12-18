package agent

import "strings"

// ParseResult validates a model answer, first strictly and then after a bounded
// repair of common formatting mistakes (markdown fences, surrounding prose,
// trailing commas, raw control characters inside strings). Semantic checks,
// including evidence ID validation, are always performed by Validate.
func ParseResult(raw string, known map[string]Evidence) (Result, error) {
	if result, err := Validate(raw, known); err == nil {
		return result, nil
	}
	repaired := repairModelJSON(raw)
	if repaired == raw {
		return Validate(repaired, known)
	}
	return Validate(repaired, known)
}

// decodeTolerant decodes a model response that should be a single JSON object,
// accepting the same bounded repairs as ParseResult.
func decodeTolerant(raw string, v any) error {
	if err := decodeArgs(raw, v); err == nil {
		return nil
	}
	return decodeArgs(repairModelJSON(raw), v)
}

// repairModelJSON extracts the first balanced JSON object and removes common
// syntax defects. It never invents fields or evidence IDs.
func repairModelJSON(raw string) string {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
	if strings.HasPrefix(s, "```") {
		if nl := strings.IndexByte(s, '\n'); nl >= 0 {
			s = s[nl+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	if obj, ok := balancedJSONObject(s); ok {
		s = obj
	}
	return stripTrailingCommasAndEscapeControls(s)
}

func balancedJSONObject(s string) (string, bool) {
	start := strings.IndexByte(s, '{')
	if start < 0 {
		return "", false
	}
	depth := 0
	inString, escaped := false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1], i+1 < len(s)
			}
		}
	}
	return "", false
}

func stripTrailingCommasAndEscapeControls(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inString, escaped := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inString {
			if escaped {
				escaped = false
				b.WriteByte(c)
				continue
			}
			switch c {
			case '\\':
				escaped = true
				b.WriteByte(c)
			case '"':
				inString = false
				b.WriteByte(c)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				b.WriteByte(c)
			}
			continue
		}
		switch c {
		case '"':
			inString = true
			b.WriteByte(c)
		case ',':
			j := i + 1
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\r' || s[j] == '\n') {
				j++
			}
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				continue
			}
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
