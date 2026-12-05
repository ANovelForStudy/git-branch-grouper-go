package palette

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

var named = map[string]color.Attribute{
	"black": color.FgBlack, "red": color.FgRed, "green": color.FgGreen,
	"yellow": color.FgYellow, "blue": color.FgBlue, "magenta": color.FgMagenta,
	"cyan": color.FgCyan, "white": color.FgWhite, "hi-black": color.FgHiBlack,
	"hi-red": color.FgHiRed, "hi-green": color.FgHiGreen, "hi-yellow": color.FgHiYellow,
	"hi-blue": color.FgHiBlue, "hi-magenta": color.FgHiMagenta, "hi-cyan": color.FgHiCyan,
	"hi-white": color.FgHiWhite,
}

func Parse(value string, enabled bool) (*color.Color, error) {
	s := strings.ToLower(strings.TrimSpace(value))
	var c *color.Color
	switch {
	case s == "none":
		c = color.New(color.FgWhite)
		enabled = false
	case s == "":
		c = color.New(color.FgWhite)
	case strings.HasPrefix(s, "#"):
		hex := s[1:]
		if len(hex) == 3 {
			hex = fmt.Sprintf("%c%c%c%c%c%c", hex[0], hex[0], hex[1], hex[1], hex[2], hex[2])
		}
		rgb, err := strconv.ParseUint(hex, 16, 24)
		if err != nil || len(hex) != 6 {
			return nil, fmt.Errorf("invalid hex color %q", value)
		}
		c = color.RGB(int(rgb>>16), int(rgb>>8&255), int(rgb&255))
	default:
		if attr, ok := named[s]; ok {
			c = color.New(attr)
		} else if index, err := strconv.ParseUint(s, 10, 8); err == nil {
			c = color.New(38, 5, color.Attribute(index))
		} else {
			return nil, fmt.Errorf("unknown color %q", value)
		}
	}
	if enabled {
		c.EnableColor()
	} else {
		c.DisableColor()
	}
	return c, nil
}
