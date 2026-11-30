// Package templates embeds the HTML templates and static assets so the
// final binary is fully self-contained (Laravel's resources/views +
// public/ in one Go embed).
package templates

import "embed"

//go:embed all:views
var Views embed.FS

//go:embed all:static
var Static embed.FS

//go:embed all:cardviews
var CardViews embed.FS
