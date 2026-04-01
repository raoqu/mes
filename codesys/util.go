package codesys

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func buildPeriodKey(resetCycle string, t time.Time) string {
	switch resetCycle {
	case "day":
		return t.Format("20060102")
	case "month":
		return t.Format("200601")
	case "year":
		return t.Format("2006")
	default:
		return "default"
	}
}

func formatDateToken(layout string, t time.Time) string {
	// 注意替换顺序，长 token 先替换
	replacer := strings.NewReplacer(
		"yyyy", "2006",
		"yy", "06",
		"MM", "01",
		"dd", "02",
		"DD", "02",
		"HH", "15",
		"hh", "15",
		"mm", "04",
		"ss", "05",
	)
	goLayout := replacer.Replace(layout)
	return t.Format(goLayout)
}

func leftPadZero(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat("0", width-len(s)) + s
}

func formatVar(v any, width int) string {
	if v == nil {
		return ""
	}

	switch x := v.(type) {
	case int:
		return fmt.Sprintf("%0*d", width, x)
	case int8:
		return fmt.Sprintf("%0*d", width, x)
	case int16:
		return fmt.Sprintf("%0*d", width, x)
	case int32:
		return fmt.Sprintf("%0*d", width, x)
	case int64:
		return fmt.Sprintf("%0*d", width, x)
	case uint:
		return fmt.Sprintf("%0*d", width, x)
	case uint8:
		return fmt.Sprintf("%0*d", width, x)
	case uint16:
		return fmt.Sprintf("%0*d", width, x)
	case uint32:
		return fmt.Sprintf("%0*d", width, x)
	case uint64:
		return fmt.Sprintf("%0*d", width, x)
	case string:
		if width > 0 {
			if _, err := strconv.ParseInt(x, 10, 64); err == nil {
				n, _ := strconv.ParseInt(x, 10, 64)
				return fmt.Sprintf("%0*d", width, n)
			}
			return leftPadZero(x, width)
		}
		return x
	default:
		s := fmt.Sprintf("%v", v)
		if width > 0 {
			if _, err := strconv.ParseInt(s, 10, 64); err == nil {
				n, _ := strconv.ParseInt(s, 10, 64)
				return fmt.Sprintf("%0*d", width, n)
			}
			return leftPadZero(s, width)
		}
		return s
	}
}

func Render(tokens []Token, vars map[string]any, t time.Time, seq int64) (string, error) {
	var b strings.Builder

	for _, tk := range tokens {
		switch tk.Type {
		case TokenLiteral:
			b.WriteString(tk.Value)

		case TokenDate:
			b.WriteString(formatDateToken(tk.Value, t))

		case TokenVar:
			v, ok := vars[tk.Value]
			if !ok {
				return "", fmt.Errorf("missing variable: %s", tk.Value)
			}
			b.WriteString(formatVar(v, tk.Width))

		case TokenSeq:
			if tk.Width > 0 {
				b.WriteString(fmt.Sprintf("%0*d", tk.Width, seq))
			} else {
				b.WriteString(strconv.FormatInt(seq, 10))
			}
		}
	}

	return b.String(), nil
}
