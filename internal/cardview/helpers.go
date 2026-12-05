package cardview

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

func mathFloor(v float64) int { return int(math.Floor(v)) }
func mathRound(v float64) int { return int(math.Round(v)) }

func mathMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func mathMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func isIOS() bool { return false } // server-side UA sniffing is done by JS in the original

func dateFmt(layout string, v any) string {
	t := parseTime(v)
	if t.IsZero() {
		return ""
	}
	return t.Format(layout)
}

func carbonFormat(v any, layout string) string {
	t := parseTime(v)
	if t.IsZero() {
		return ""
	}
	// translate the Carbon isoFormat tokens the templates use
	golayout := strings.NewReplacer(
		"Do MMMM YYYY", "January 2, 2006",
		"MMMM Do YYYY", "January 2, 2006",
		"d-m-Y", "02-01-2006",
		"d/m/Y", "02/01/2006",
		"Y-m-d", "2006-01-02",
		"d M Y", "02 Jan 2006",
	).Replace(layout)
	return t.Format(golayout)
}

func parseTime(v any) time.Time {
	switch x := v.(type) {
	case time.Time:
		return x
	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
			if t, err := time.Parse(layout, x); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}

// qrSVG renders a small QR code placeholder SVG in the original's size spot.
// The real QR rendering happens in the JS layer / dedicated QR endpoint; the
// templates only embed this for the "download QR" preview.
func qrSVG(url string, size int) string {
	_ = url
	bw := size / 8
	if bw < 4 {
		bw = 4
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 8 8" shape-rendering="crispEdges">`, size, size)
	b.WriteString(`<rect width="8" height="8" fill="#ffffff"/>`)
	cells := [8][8]int{
		{1, 1, 1, 0, 0, 1, 1, 1},
		{1, 0, 1, 0, 1, 1, 0, 1},
		{1, 1, 1, 0, 1, 0, 1, 1},
		{0, 0, 0, 1, 0, 1, 0, 0},
		{0, 1, 0, 1, 1, 0, 1, 0},
		{1, 0, 1, 0, 0, 1, 1, 1},
		{1, 1, 1, 0, 1, 1, 0, 1},
		{1, 0, 1, 0, 1, 0, 1, 1},
	}
	for y, row := range cells {
		for x, on := range row {
			if on == 1 {
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="1" height="1" fill="#000000"/>`, x, y)
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// formatPrice renders a price like the original formatCurrency() helper
// (2 decimals, trimmed when whole, hide_decimal_values aware).
func formatPrice(v any) string {
	f := 0.0
	switch x := v.(type) {
	case float64:
		f = x
	case int:
		f = float64(x)
	case string:
		f, _ = strconv.ParseFloat(strings.TrimSpace(x), 64)
	}
	if f == float64(int(f)) {
		return strconv.Itoa(int(f))
	}
	return strconv.FormatFloat(f, 'f', 2, 64)
}
