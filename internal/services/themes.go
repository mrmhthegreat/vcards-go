package services

// ThemeRegistry ports the original "vcardTemplates" catalogue: the Laravel
// app ships 42 card templates (vcard1..vcard42), each a Blade file plus a
// compiled vcardN.css. The Go port keeps the same catalogue but reduces the
// 42 near-identical 2,300-line Blade files to ONE section-complete master
// template (views/vcards/theme.tmpl) driven by a per-theme stylesheet and
// the layout descriptors below. Palettes and display fonts were extracted
// from the original public/assets/css/vcardN.css files so every entry keeps
// the visual identity of its PHP counterpart.

// Theme describes one of the 42 card templates.
type Theme struct {
	ID    int    // 1..42, matches the original vcardN numbering
	Key   string // stylesheet key t1..t42
	Name  string // display name shown in the builder
	Font  string // Google Font import family (display/headings)
	Body  string // body font family ("" = follow Font)
	Bg    string // page background
	Surf  string // section/card surface
	Text  string // primary text color
	Muted string // secondary text color
	A     string // accent (buttons, links, headings)
	A2    string // secondary accent (gradients, highlights)
	Dark  bool   // dark theme (light text)

	Hero    string // cover style: band|gradient|circle|slant|frame|wave
	Avatar  string // avatar shape: circle|squircle|square
	Title   string // section title style: underline|side|pill|plain
	Radius  int    // corner radius scale (px) 0/8/14/22
	Pattern string // decorative cover pattern: none|dots|blob|stripes|grid|rays
}

// ThemeFonts returns the Google Fonts families to import for the theme.
func (t Theme) ThemeFonts() string {
	if t.Body == "" || t.Body == t.Font {
		return t.Font
	}
	return t.Font + "|" + t.Body
}

// AllThemes is the full catalogue, order preserved from the original.
var AllThemes = []Theme{
	{ID: 1, Key: "t1", Name: "Classic Blue", Font: "Poppins", Bg: "#e9ecf5", Surf: "#ffffff", Text: "#232742", Muted: "#7a80a6", A: "#313bac", A2: "#6777ef", Hero: "band", Avatar: "circle", Title: "underline", Radius: 14, Pattern: "none"},
	{ID: 2, Key: "t2", Name: "Coral", Font: "Outfit", Bg: "#fdeeee", Surf: "#ffffff", Text: "#3a4151", Muted: "#969696", A: "#fb5253", A2: "#fa393a", Hero: "slant", Avatar: "circle", Title: "pill", Radius: 16, Pattern: "blob"},
	{ID: 3, Key: "t3", Name: "Sky", Font: "Manrope", Bg: "#eef3f9", Surf: "#ffffff", Text: "#141e30", Muted: "#6b7b93", A: "#4ca1f2", A2: "#3172b1", Hero: "gradient", Avatar: "circle", Title: "side", Radius: 14, Pattern: "none"},
	{ID: 4, Key: "t4", Name: "Evergreen", Font: "Poppins", Bg: "#eaf2ee", Surf: "#ffffff", Text: "#141414", Muted: "#5c6b64", A: "#134e5e", A2: "#71b280", Hero: "gradient", Avatar: "square", Title: "underline", Radius: 10, Pattern: "stripes"},
	{ID: 5, Key: "t5", Name: "Violet", Font: "Poppins", Bg: "#efeaff", Surf: "#ffffff", Text: "#2d1863", Muted: "#806eaf", A: "#6f34fe", A2: "#4b01fe", Hero: "circle", Avatar: "circle", Title: "pill", Radius: 22, Pattern: "dots"},
	{ID: 6, Key: "t6", Name: "Blossom", Font: "Poppins", Bg: "#f3efff", Surf: "#ffffff", Text: "#3a3357", Muted: "#8c9eff", A: "#fe80ab", A2: "#6571ff", Hero: "wave", Avatar: "squircle", Title: "pill", Radius: 22, Pattern: "blob"},
	{ID: 7, Key: "t7", Name: "Slate", Font: "Poppins", Bg: "#ecf0f3", Surf: "#ffffff", Text: "#1c4854", Muted: "#7d8fa0", A: "#2e4d5c", A2: "#5b8291", Hero: "frame", Avatar: "square", Title: "side", Radius: 8, Pattern: "grid"},
	{ID: 8, Key: "t8", Name: "Steel", Font: "Nunito", Bg: "#e8edf4", Surf: "#ffffff", Text: "#141e30", Muted: "#71809b", A: "#416290", A2: "#203556", Hero: "band", Avatar: "circle", Title: "underline", Radius: 12, Pattern: "none"},
	{ID: 9, Key: "t9", Name: "Flamingo", Font: "Inter", Bg: "#fdeef2", Surf: "#ffffff", Text: "#181818", Muted: "#808080", A: "#b24592", A2: "#f15f79", Hero: "slant", Avatar: "squircle", Title: "pill", Radius: 18, Pattern: "dots"},
	{ID: 10, Key: "t10", Name: "Mint Dark", Font: "Work Sans", Bg: "#242630", Surf: "#31343f", Text: "#f2f4f8", Muted: "#a2a8bd", A: "#02daa7", A2: "#019e75", Dark: true, Hero: "band", Avatar: "squircle", Title: "side", Radius: 14, Pattern: "stripes"},
	{ID: 11, Key: "t11", Name: "Portfolio", Font: "Marcellus", Body: "Karla", Bg: "#f7f6f2", Surf: "#ffffff", Text: "#1c1c1c", Muted: "#6f6f6f", A: "#8a6d3b", A2: "#b39055", Hero: "frame", Avatar: "square", Title: "plain", Radius: 0, Pattern: "none"},
	{ID: 12, Key: "t12", Name: "Stencil", Font: "Saira Stencil One", Body: "DM Serif Display", Bg: "#fcefc7", Surf: "#ffffff", Text: "#080a11", Muted: "#5e5e5e", A: "#f5c600", A2: "#080a11", Hero: "band", Avatar: "square", Title: "underline", Radius: 0, Pattern: "grid"},
	{ID: 13, Key: "t13", Name: "Aqua", Font: "Figtree", Bg: "#ecf9f9", Surf: "#ffffff", Text: "#12484a", Muted: "#a2a8b4", A: "#3db8b6", A2: "#7fd3d1", Hero: "circle", Avatar: "circle", Title: "pill", Radius: 24, Pattern: "blob"},
	{ID: 14, Key: "t14", Name: "Peach", Font: "Merienda", Bg: "#ffcdad", Surf: "#fff6ee", Text: "#282c32", Muted: "#a9afb8", A: "#ff5a0e", A2: "#ff8f52", Hero: "wave", Avatar: "squircle", Title: "pill", Radius: 22, Pattern: "dots"},
	{ID: 15, Key: "t15", Name: "Bronze Deco", Font: "Limelight", Body: "Jost", Bg: "#e4dad2", Surf: "#f6f0e9", Text: "#3b3129", Muted: "#9b8b7a", A: "#a4866d", A2: "#c8b6a8", Hero: "frame", Avatar: "square", Title: "underline", Radius: 2, Pattern: "rays"},
	{ID: 16, Key: "t16", Name: "Mono", Font: "Figtree", Bg: "#f3f3f3", Surf: "#ffffff", Text: "#212121", Muted: "#757575", A: "#212121", A2: "#000000", Hero: "band", Avatar: "square", Title: "side", Radius: 0, Pattern: "none"},
	{ID: 17, Key: "t17", Name: "Amber Dark", Font: "Outfit", Bg: "#232323", Surf: "#343434", Text: "#ffffff", Muted: "#b9b9b9", A: "#f7ae00", A2: "#ffae00", Dark: true, Hero: "band", Avatar: "squircle", Title: "underline", Radius: 16, Pattern: "dots"},
	{ID: 18, Key: "t18", Name: "Fresh", Font: "Rubik", Bg: "#d7eaf2", Surf: "#ffffff", Text: "#20313c", Muted: "#6b8899", A: "#3599ba", A2: "#f69904", Hero: "wave", Avatar: "circle", Title: "pill", Radius: 18, Pattern: "blob"},
	{ID: 19, Key: "t19", Name: "Sand Script", Font: "Playwrite HU", Body: "Karla", Bg: "#f1e8e0", Surf: "#faf5ef", Text: "#3d362f", Muted: "#99897b", A: "#c29c77", A2: "#d9c5bb", Hero: "circle", Avatar: "circle", Title: "plain", Radius: 24, Pattern: "none"},
	{ID: 20, Key: "t20", Name: "Crimson Dark", Font: "Abhaya Libre", Bg: "#121519", Surf: "#1c2125", Text: "#f2f3f5", Muted: "#9b9fa6", A: "#eb0029", A2: "#ff5b6e", Dark: true, Hero: "band", Avatar: "square", Title: "side", Radius: 6, Pattern: "stripes"},
	{ID: 21, Key: "t21", Name: "Carnival", Font: "Rye", Body: "Saira", Bg: "#fdf3ea", Surf: "#ffffff", Text: "#3d2b4f", Muted: "#8d7ba0", A: "#6228d7", A2: "#ee2a7b", Hero: "circle", Avatar: "squircle", Title: "pill", Radius: 20, Pattern: "rays"},
	{ID: 22, Key: "t22", Name: "Ink", Font: "Poppins", Bg: "#e7edf0", Surf: "#ffffff", Text: "#0f2f3a", Muted: "#9facb0", A: "#0f2f3a", A2: "#2d6272", Hero: "band", Avatar: "circle", Title: "underline", Radius: 10, Pattern: "none"},
	{ID: 23, Key: "t23", Name: "Olive", Font: "Poppins", Bg: "#e7e6db", Surf: "#ffffff", Text: "#2c2a1c", Muted: "#6e6a4d", A: "#665d1e", A2: "#9a8d3f", Hero: "frame", Avatar: "squircle", Title: "side", Radius: 8, Pattern: "grid"},
	{ID: 24, Key: "t24", Name: "Pop", Font: "Autour One", Body: "Nunito", Bg: "#f4f4ff", Surf: "#ffffff", Text: "#423f8d", Muted: "#8f8cc4", A: "#ed088b", A2: "#1cbbb4", Hero: "wave", Avatar: "circle", Title: "pill", Radius: 24, Pattern: "dots"},
	{ID: 25, Key: "t25", Name: "Forest", Font: "Philosopher", Bg: "#e0ebe8", Surf: "#ffffff", Text: "#12312c", Muted: "#5f7a74", A: "#186f65", A2: "#f3c623", Hero: "band", Avatar: "circle", Title: "underline", Radius: 12, Pattern: "stripes"},
	{ID: 26, Key: "t26", Name: "Salmon", Font: "Oswald", Body: "Nunito", Bg: "#ffd9d4", Surf: "#fff5f2", Text: "#303030", Muted: "#a08a84", A: "#fe816f", A2: "#ffb3a6", Hero: "slant", Avatar: "squircle", Title: "side", Radius: 16, Pattern: "blob"},
	{ID: 27, Key: "t27", Name: "Honey", Font: "Poppins", Bg: "#f9e7cb", Surf: "#fffaf0", Text: "#4a3a20", Muted: "#a08a5f", A: "#ec9245", A2: "#f7b267", Hero: "wave", Avatar: "circle", Title: "pill", Radius: 20, Pattern: "dots"},
	{ID: 28, Key: "t28", Name: "Sketch", Font: "Rubik Dirt", Body: "Nunito", Bg: "#f6f1ff", Surf: "#ffffff", Text: "#33275c", Muted: "#8d84a8", A: "#6549c2", A2: "#9a7fe0", Hero: "frame", Avatar: "squircle", Title: "underline", Radius: 18, Pattern: "grid"},
	{ID: 29, Key: "t29", Name: "Rosé", Font: "Merienda", Bg: "#ffd6d7", Surf: "#fff5f5", Text: "#3c2024", Muted: "#a07b80", A: "#c82d4d", A2: "#f7a8aa", Hero: "circle", Avatar: "circle", Title: "pill", Radius: 22, Pattern: "blob"},
	{ID: 30, Key: "t30", Name: "Lemon", Font: "Poppins", Bg: "#fdf6de", Surf: "#ffffff", Text: "#141414", Muted: "#6f6a52", A: "#f8c000", A2: "#ffda4d", Hero: "band", Avatar: "square", Title: "side", Radius: 14, Pattern: "stripes"},
	{ID: 31, Key: "t31", Name: "Racing", Font: "Figtree", Bg: "#d3d7e1", Surf: "#ffffff", Text: "#152b63", Muted: "#616d85", A: "#da242b", A2: "#152b63", Hero: "slant", Avatar: "square", Title: "underline", Radius: 8, Pattern: "stripes"},
	{ID: 32, Key: "t32", Name: "Sage", Font: "Poppins", Bg: "#e3e9e8", Surf: "#ffffff", Text: "#33403d", Muted: "#7a8a86", A: "#517871", A2: "#fbd77a", Hero: "circle", Avatar: "squircle", Title: "pill", Radius: 20, Pattern: "none"},
	{ID: 33, Key: "t33", Name: "Aurora", Font: "Figtree", Bg: "#efe6fb", Surf: "#ffffff", Text: "#34137c", Muted: "#8b7ab8", A: "#7566e3", A2: "#ce4d86", Hero: "gradient", Avatar: "circle", Title: "pill", Radius: 22, Pattern: "blob"},
	{ID: 34, Key: "t34", Name: "Spartan", Font: "League Spartan", Bg: "#f1efeb", Surf: "#ffffff", Text: "#191919", Muted: "#6f6f6f", A: "#f68338", A2: "#191919", Hero: "band", Avatar: "square", Title: "side", Radius: 0, Pattern: "grid"},
	{ID: 35, Key: "t35", Name: "Gold Lux", Font: "Outfit", Bg: "#f2ece7", Surf: "#fbf8f4", Text: "#2e2a24", Muted: "#9a8f7f", A: "#a98345", A2: "#c9a86a", Hero: "frame", Avatar: "circle", Title: "underline", Radius: 2, Pattern: "rays"},
	{ID: 36, Key: "t36", Name: "Neon Rock", Font: "New Rocker", Body: "Nunito", Bg: "#d7fcfd", Surf: "#ffffff", Text: "#144660", Muted: "#6a95a5", A: "#40b5c5", A2: "#144660", Hero: "slant", Avatar: "squircle", Title: "underline", Radius: 16, Pattern: "rays"},
	{ID: 37, Key: "t37", Name: "Meadow", Font: "Carattere", Body: "Montserrat", Bg: "#e9f2ec", Surf: "#ffffff", Text: "#1e3b24", Muted: "#6b8a74", A: "#2a9f2e", A2: "#8fd093", Hero: "circle", Avatar: "circle", Title: "plain", Radius: 24, Pattern: "dots"},
	{ID: 38, Key: "t38", Name: "Taupe", Font: "Secular One", Body: "Nunito", Bg: "#ffffff", Surf: "#f4f2f0", Text: "#716659", Muted: "#a39a8e", A: "#716659", A2: "#a89a88", Hero: "band", Avatar: "square", Title: "side", Radius: 10, Pattern: "none"},
	{ID: 39, Key: "t39", Name: "Ivory Script", Font: "Dancing Script", Body: "Mulish", Bg: "#ffffff", Surf: "#faf7f1", Text: "#151515", Muted: "#727272", A: "#b5a27f", A2: "#dfd0b8", Hero: "circle", Avatar: "circle", Title: "plain", Radius: 24, Pattern: "none"},
	{ID: 40, Key: "t40", Name: "Noir Gold", Font: "Mulish", Bg: "#20232b", Surf: "#2a2e38", Text: "#f5f1e8", Muted: "#b9b2a2", A: "#cfb88d", A2: "#918070", Dark: true, Hero: "frame", Avatar: "squircle", Title: "underline", Radius: 8, Pattern: "grid"},
	{ID: 41, Key: "t41", Name: "Plum Script", Font: "Tangerine", Body: "Mulish", Bg: "#fcebe9", Surf: "#ffffff", Text: "#43293f", Muted: "#ac5fa2", A: "#6c367c", A2: "#dcb8a2", Hero: "wave", Avatar: "circle", Title: "pill", Radius: 22, Pattern: "blob"},
	{ID: 42, Key: "t42", Name: "Duo", Font: "Lato", Bg: "#faf6f1", Surf: "#ffffff", Text: "#192f5d", Muted: "#7d8aa3", A: "#eb8001", A2: "#192f5d", Hero: "band", Avatar: "squircle", Title: "underline", Radius: 12, Pattern: "stripes"},
}

// themeByID indexes the catalogue.
var themeByID = func() map[int]Theme {
	m := make(map[int]Theme, len(AllThemes))
	for _, t := range AllThemes {
		m[t.ID] = t
	}
	return m
}()

// ThemeByID returns the theme for a template id; unknown ids fall back to 1.
func ThemeByID(id int) Theme {
	if t, ok := themeByID[id]; ok {
		return t
	}
	return AllThemes[0]
}

// ThemeByKey resolves a theme by its stylesheet key.
func ThemeByKey(key string) (Theme, bool) {
	for _, t := range AllThemes {
		if t.Key == key {
			return t, true
		}
	}
	return Theme{}, false
}
