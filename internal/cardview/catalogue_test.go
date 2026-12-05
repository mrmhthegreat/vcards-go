package cardview

import (
	"os"
	"regexp"
	"testing"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// fallbackName matches the placeholder names models.Template.Meta() invents
// for templates missing from the catalogue ("Template 12", "Classic 99").
var fallbackName = regexp.MustCompile(`^(Template|Classic) \d+$`)

// TestCatalogueIntegrity guards the seeded template list: every entry must
// have a card page, a product page, a customer-facing name and a preview
// image that actually exists. (A missing preview was a real bug: 25 of the
// original 68 thumbnails 404ed.)
func TestCatalogueIntegrity(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, n := range reg.Names() {
		have[n] = true
	}
	if len(CARD_TEMPLATES) != 76 {
		t.Fatalf("expected 76 seeded templates, got %d", len(CARD_TEMPLATES))
	}
	seen := map[string]bool{}
	for i, ct := range CARD_TEMPLATES {
		tpl := models.Template{ID: uint(i + 1), Name: ct.Name}
		if seen[ct.Name] {
			t.Errorf("duplicate template name %s", ct.Name)
		}
		seen[ct.Name] = true
		if ct.Name != "vcard11" && !have[tpl.ViewFile()] {
			t.Errorf("%s: no card page %q", ct.Name, tpl.ViewFile())
		}
		if !have[tpl.ProductViewFile()] {
			t.Errorf("%s: no product page %q", ct.Name, tpl.ProductViewFile())
		}
		if _, err := os.Stat("../../public/" + ct.Path); err != nil {
			t.Errorf("%s: preview image missing: %s", ct.Name, ct.Path)
		}
		if d := tpl.DisplayName(); fallbackName.MatchString(d) {
			t.Errorf("%s: no customer-facing name in the catalogue (got %q)", ct.Name, d)
		}
	}
}
