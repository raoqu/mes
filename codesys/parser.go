package codesys

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type TokenType int

const (
	TokenLiteral TokenType = iota
	TokenDate
	TokenVar
	TokenSeq
)

type Token struct {
	Type  TokenType
	Value string
	Width int
}

var braceRegexp = regexp.MustCompile(`\{([^{}]+)\}`)

// 支持：
// 1. 字面量: GD-
// 2. 日期: {yyMMdd} {yyyyMMddHHmmss}
// 3. 变量: {03$machine}
// 4. 序列: {05seq} / {seq}
func ParseTemplate(tpl string) ([]Token, error) {
	var tokens []Token
	last := 0
	matches := braceRegexp.FindAllStringSubmatchIndex(tpl, -1)

	for _, m := range matches {
		start, end := m[0], m[1]
		innerStart, innerEnd := m[2], m[3]

		if start > last {
			tokens = append(tokens, Token{
				Type:  TokenLiteral,
				Value: tpl[last:start],
			})
		}

		expr := tpl[innerStart:innerEnd]

		// seq
		if expr == "seq" {
			tokens = append(tokens, Token{
				Type: TokenSeq,
			})
		} else if strings.HasSuffix(expr, "seq") {
			widthStr := strings.TrimSuffix(expr, "seq")
			width, err := strconv.Atoi(widthStr)
			if err != nil {
				return nil, fmt.Errorf("invalid seq token: {%s}", expr)
			}
			tokens = append(tokens, Token{
				Type:  TokenSeq,
				Width: width,
			})
		} else if strings.Contains(expr, "$") {
			// 变量 token: {03$machine}
			parts := strings.SplitN(expr, "$", 2)
			if len(parts) != 2 {
				return nil, fmt.Errorf("invalid var token: {%s}", expr)
			}
			width, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, fmt.Errorf("invalid var width: {%s}", expr)
			}
			name := strings.TrimSpace(parts[1])
			if name == "" {
				return nil, fmt.Errorf("empty var name in token: {%s}", expr)
			}
			tokens = append(tokens, Token{
				Type:  TokenVar,
				Width: width,
				Value: name,
			})
		} else {
			// 日期 token
			tokens = append(tokens, Token{
				Type:  TokenDate,
				Value: expr,
			})
		}

		last = end
	}

	if last < len(tpl) {
		tokens = append(tokens, Token{
			Type:  TokenLiteral,
			Value: tpl[last:],
		})
	}

	return tokens, nil
}
