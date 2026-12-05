package models

import (
	"strconv"
	"strings"
)

// TemplateMeta is presentation metadata for a card template. It is kept
// separate from the Template row on purpose: Template.Name is the key used to
// resolve the Go view file (see ViewFile) and must never be renamed, while
// the values here are what customers see in the builder.
type TemplateMeta struct {
	Display string // customer-facing name, e.g. "Noir Gold"
	Group   string // "studio" (newest family), "modern" (current designs) or "classic" (legacy designs)
	Tone    string // "light" or "dark"
	Style   string // "colorful" or "minimal"
	Accent  string // representative accent colour for the swatch (#rrggbb)
	Tag     string // optional extra filter tag, e.g. "multipage"
}

// templateMeta is keyed by Template.Name (vcard1..42, oldVcard12..37).
// Modern names come from the theme catalogue; classic names are curated and
// deliberately colour-neutral. Edit freely - this is display data only.
var templateMeta = map[string]TemplateMeta{
	"vcard1":     {"Classic Blue", "modern", "light", "colorful", "#313bac", ""},
	"vcard2":     {"Coral", "modern", "light", "colorful", "#fb5253", ""},
	"vcard3":     {"Sky", "modern", "light", "colorful", "#4ca1f2", ""},
	"vcard4":     {"Evergreen", "modern", "light", "colorful", "#134e5e", ""},
	"vcard5":     {"Violet", "modern", "light", "colorful", "#6f34fe", ""},
	"vcard6":     {"Blossom", "modern", "light", "minimal", "#fe80ab", ""},
	"vcard7":     {"Slate", "modern", "light", "colorful", "#2e4d5c", ""},
	"vcard8":     {"Steel", "modern", "light", "colorful", "#416290", ""},
	"vcard9":     {"Flamingo", "modern", "light", "colorful", "#b24592", ""},
	"vcard10":    {"Mint Dark", "modern", "dark", "colorful", "#02daa7", ""},
	"vcard11":    {"Portfolio Pro", "modern", "light", "colorful", "#8a6d3b", "multipage"},
	"vcard12":    {"Stencil", "modern", "light", "colorful", "#f5c600", ""},
	"vcard13":    {"Aqua", "modern", "light", "colorful", "#3db8b6", ""},
	"vcard14":    {"Peach", "modern", "light", "colorful", "#ff5a0e", ""},
	"vcard15":    {"Bronze Deco", "modern", "light", "minimal", "#a4866d", ""},
	"vcard16":    {"Mono", "modern", "light", "minimal", "#212121", ""},
	"vcard17":    {"Amber Dark", "modern", "dark", "colorful", "#f7ae00", ""},
	"vcard18":    {"Fresh", "modern", "light", "colorful", "#3599ba", ""},
	"vcard19":    {"Sand Script", "modern", "light", "minimal", "#c29c77", ""},
	"vcard20":    {"Crimson Dark", "modern", "dark", "colorful", "#eb0029", ""},
	"vcard21":    {"Carnival", "modern", "light", "colorful", "#6228d7", ""},
	"vcard22":    {"Ink", "modern", "light", "colorful", "#0f2f3a", ""},
	"vcard23":    {"Olive", "modern", "light", "colorful", "#665d1e", ""},
	"vcard24":    {"Pop", "modern", "light", "colorful", "#ed088b", ""},
	"vcard25":    {"Forest", "modern", "light", "colorful", "#186f65", ""},
	"vcard26":    {"Salmon", "modern", "light", "colorful", "#fe816f", ""},
	"vcard27":    {"Honey", "modern", "light", "colorful", "#ec9245", ""},
	"vcard28":    {"Sketch", "modern", "light", "colorful", "#6549c2", ""},
	"vcard29":    {"Rosé", "modern", "light", "colorful", "#c82d4d", ""},
	"vcard30":    {"Lemon", "modern", "light", "colorful", "#f8c000", ""},
	"vcard31":    {"Racing", "modern", "light", "colorful", "#da242b", ""},
	"vcard32":    {"Sage", "modern", "light", "minimal", "#517871", ""},
	"vcard33":    {"Aurora", "modern", "light", "colorful", "#7566e3", ""},
	"vcard34":    {"Spartan", "modern", "light", "colorful", "#f68338", ""},
	"vcard35":    {"Gold Lux", "modern", "light", "colorful", "#a98345", ""},
	"vcard36":    {"Neon Rock", "modern", "light", "colorful", "#40b5c5", ""},
	"vcard37":    {"Meadow", "modern", "light", "colorful", "#2a9f2e", ""},
	"vcard38":    {"Taupe", "modern", "light", "minimal", "#716659", ""},
	"oldVcard12": {"Obsidian", "classic", "dark", "minimal", "#475569", ""},
	"oldVcard13": {"Linen", "classic", "light", "colorful", "#253c56", ""},
	"oldVcard14": {"Nightfall", "classic", "dark", "colorful", "#aa6b31", ""},
	"oldVcard15": {"Daylight", "classic", "light", "colorful", "#d0985e", ""},
	"oldVcard16": {"Porcelain", "classic", "light", "minimal", "#94a3b8", ""},
	"oldVcard17": {"Horizon", "classic", "light", "minimal", "#94a3b8", ""},
	"oldVcard18": {"Citrus", "classic", "light", "colorful", "#61b6fa", ""},
	"oldVcard19": {"Breeze", "classic", "light", "colorful", "#834534", ""},
	"oldVcard20": {"Eclipse", "classic", "dark", "minimal", "#b7975c", ""},
	"oldVcard21": {"Pearl", "classic", "light", "colorful", "#7162d1", ""},
	"oldVcard22": {"Onyx", "classic", "dark", "colorful", "#264b58", ""},
	"oldVcard23": {"Canvas", "classic", "light", "colorful", "#d87744", ""},
	"oldVcard24": {"Sunrise", "classic", "light", "colorful", "#aa763e", ""},
	"oldVcard25": {"Coastal", "classic", "light", "colorful", "#faa930", ""},
	"oldVcard26": {"Midnight", "classic", "dark", "minimal", "#475569", ""},
	"oldVcard27": {"Orchard", "classic", "light", "colorful", "#381f6e", ""},
	"oldVcard28": {"Paperwhite", "classic", "light", "colorful", "#a26e4f", ""},
	"oldVcard29": {"Carbon", "classic", "dark", "colorful", "#2e0f55", ""},
	"oldVcard30": {"Shadowline", "classic", "dark", "colorful", "#c09817", ""},
	"oldVcard31": {"Harbor", "classic", "light", "colorful", "#db6449", ""},
	"oldVcard32": {"Lumen", "classic", "light", "colorful", "#eaca75", ""},
	"oldVcard33": {"Nocturne", "classic", "dark", "colorful", "#098cab", ""},
	"oldVcard34": {"Dawn", "classic", "light", "minimal", "#94a3b8", ""},
	"oldVcard35": {"Nightshade", "classic", "dark", "minimal", "#475569", ""},
	"oldVcard36": {"Zephyr", "classic", "light", "colorful", "#2f4375", ""},
	"oldVcard37": {"Cascade", "classic", "light", "colorful", "#1f7778", ""},
	"vcard39":    {"Ivory Script", "modern", "light", "minimal", "#b5a27f", ""},
	"vcard40":    {"Noir Gold", "modern", "dark", "minimal", "#cfb88d", ""},
	"vcard41":    {"Plum Script", "modern", "light", "colorful", "#6c367c", ""},
	"vcard42":    {"Duo", "modern", "light", "colorful", "#eb8001", ""},
	"vcard43":    {"Halo", "studio", "light", "colorful", "#6366f1", "new"},
	"vcard44":    {"Velvet", "studio", "dark", "colorful", "#f472b6", "new"},
	"vcard45":    {"Paper", "studio", "light", "minimal", "#17140f", "new"},
	"vcard46":    {"Coastline", "studio", "light", "colorful", "#0891b2", "new"},
	"vcard47":    {"Sunset", "studio", "light", "colorful", "#f97316", "new"},
	"vcard48":    {"Graphite", "studio", "light", "minimal", "#2563eb", "new"},
	"vcard49":    {"Verdant", "studio", "light", "colorful", "#059669", "new"},
	"vcard50":    {"Quartz", "studio", "dark", "colorful", "#22d3ee", "new"},
}

// Meta returns the display metadata for the template, with a readable
// fallback for names that are not in the catalogue (custom templates).
func (t Template) Meta() TemplateMeta {
	if m, ok := templateMeta[t.Name]; ok {
		return m
	}
	label := t.Name
	switch {
	case strings.HasPrefix(label, "oldVcard"):
		label = "Classic " + strings.TrimPrefix(label, "oldVcard")
	case strings.HasPrefix(label, "vcard"):
		label = "Template " + strings.TrimPrefix(label, "vcard")
	case label == "":
		label = "Template " + strconv.Itoa(int(t.ID))
	}
	return TemplateMeta{Display: label, Group: "modern", Tone: "light", Style: "minimal", Accent: "#6366f1"}
}

// DisplayName is the customer-facing template name.
func (t Template) DisplayName() string { return t.Meta().Display }
