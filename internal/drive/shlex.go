package drive

import (
	"errors"
	"strings"
)

func Split(line string) ([]string, error) {
	var words []string
	var word strings.Builder
	inWord := false
	rs := []rune(line)
	for i := 0; i < len(rs); i++ {
		switch c := rs[i]; {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if inWord {
				words, word, inWord = append(words, word.String()), strings.Builder{}, false
			}
		case c == '\'':
			inWord = true
			end := i + 1
			for end < len(rs) && rs[end] != '\'' {
				end++
			}
			if end == len(rs) {
				return nil, errors.New("no closing quotation")
			}
			word.WriteString(string(rs[i+1 : end]))
			i = end
		case c == '"':
			inWord = true
			i++
			for ; i < len(rs) && rs[i] != '"'; i++ {
				if rs[i] == '\\' && i+1 < len(rs) && strings.ContainsRune("\"\\$`", rs[i+1]) {
					i++
				}
				word.WriteRune(rs[i])
			}
			if i == len(rs) {
				return nil, errors.New("no closing quotation")
			}
		case c == '\\':
			if i+1 == len(rs) {
				return nil, errors.New("no escaped character")
			}
			inWord = true
			i++
			word.WriteRune(rs[i])
		default:
			inWord = true
			word.WriteRune(c)
		}
	}
	if inWord {
		words = append(words, word.String())
	}
	return words, nil
}
