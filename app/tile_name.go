package app

import (
	"regexp"
	"sort"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
)

// The narrowest tile, inside its padding.
const tileNameWidth = 132

func (a *App) tileName(name string) string {
	if shown, ok := a.tileNames[name]; ok {
		return shown
	}
	// Measure with the window's fonts and the same size as the tile.
	// The standalone shaper defaults to 14 DIP on Linux and Windows.
	c := ui.Current()
	shown := layoutTileName(name, func(s string) float32 {
		return c.ShapeText(s, style.FontSize(labelSize), 0).Width
	})
	const cachedNames = 4096
	if a.tileNames == nil {
		a.tileNames = make(map[string]string)
	} else if len(a.tileNames) >= cachedNames {
		clear(a.tileNames)
	}
	a.tileNames[name] = shown
	return shown
}

// Prefer to keep episodes, resolutions, version numbers and extensions whole.
var namePart = regexp.MustCompile(`(?i)s[0-9]+e[0-9]+|[0-9]{3,4}p|v[0-9]+(\.[0-9]+)*|[0-9]+(\.[0-9]+)+|\.[a-z0-9]{1,8}$`)

// Only the displayed label gets a line break and an ellipsis. Cut at
// grapheme boundaries, including around the missing middle of line two.
func layoutTileName(name string, width func(string) float32) string {
	if width(name) <= tileNameWidth {
		return name
	}
	var seg segmenter.Segmenter
	if err := seg.InitWithString(name); err != nil {
		return "…"
	}
	var cuts []int
	for it := seg.GraphemeIterator(); it.Next(); {
		cuts = append(cuts, it.Grapheme().OffsetInBytes)
	}
	n := len(cuts)
	if n < 2 {
		return "…"
	}
	cuts = append(cuts, len(name))
	parts := namePart.FindAllStringIndex(name, -1)
	allowed := func(i int) bool {
		if i == 0 || i == n {
			return true
		}
		for _, part := range parts {
			if part[0] < cuts[i] && cuts[i] < part[1] {
				return false
			}
		}
		return !strings.Contains("（([【「《", name[cuts[i-1]:cuts[i]]) &&
			!strings.Contains("）)]】」》。，、！？", name[cuts[i]:cuts[i+1]])
	}
	// Find the fullest first line. For two complete lines minimize the
	// difference in their widths, favoring breaks at separators.
	last := sort.Search(n, func(i int) bool { return width(name[:cuts[i+1]]) > tileNameWidth })
	if last == 0 {
		return "…"
	}
	if last == n {
		return name
	}
	complete := width(name[cuts[last]:]) <= tileNameWidth
	best, score := last, float32(1e6)
	for i := last; i > 0; i-- {
		left := width(name[:cuts[i]])
		cost := tileNameWidth - left
		if complete {
			right := width(name[cuts[i]:])
			if right > tileNameWidth {
				break
			}
			cost = abs32(left - right)
		}
		if !allowed(i) {
			cost += tileNameWidth
		}
		if strings.Contains(" ._-", name[cuts[i-1]:cuts[i]]) {
			if complete {
				cost -= 12
			} else {
				cost -= 42
			}
		}
		if cost < score {
			best, score = i, cost
		}
		if !complete && left < tileNameWidth*2/3 && score < tileNameWidth {
			break
		}
	}
	head := strings.TrimRight(name[:cuts[best]], " ")
	tail := strings.TrimLeft(name[cuts[best]:], " ")
	if width(tail) > tileNameWidth {
		// Reserve half a line for the suffix by actual width, since a
		// grapheme can occupy several times the space of a Latin letter.
		r := n
		for r > best && width(name[cuts[r-1]:]) <= tileNameWidth/2 {
			r--
		}
		if r > best && !allowed(r) {
			// Include a version or extension that straddles the midpoint.
			start := r
			for start > best && !allowed(start) {
				start--
			}
			if width("…"+name[cuts[start]:]) <= tileNameWidth {
				r = start
			} else {
				for r < n && !allowed(r) {
					r++
				}
			}
		}
		suffix := "…" + name[cuts[r]:]
		l := best + sort.Search(r-best, func(i int) bool {
			return width(name[cuts[best]:cuts[best+i+1]]+suffix) > tileNameWidth
		})
		for l > best && !allowed(l) {
			l--
		}
		tail = strings.Trim(name[cuts[best]:cuts[l]], " ") + suffix
	}
	return head + "\n" + tail
}
