package models

import "testing"

func TestTemplateCatalogue(t *testing.T) {
	if len(templateMeta) != 76 {
		t.Fatalf("want 76 catalogue entries, got %d", len(templateMeta))
	}
	seen := map[string]string{}
	for k, m := range templateMeta {
		if m.Display == "" || m.Accent == "" || m.Group == "" {
			t.Errorf("incomplete entry %s", k)
		}
		if o, ok := seen[m.Display]; ok {
			t.Errorf("duplicate display name %q: %s and %s", m.Display, k, o)
		}
		seen[m.Display] = k
	}
	if (Template{Name: "oldVcard99"}).DisplayName() != "Classic 99" {
		t.Error("fallback name for unknown legacy template")
	}
	if (Template{Name: "vcard43"}).Meta().Group != "studio" {
		t.Error("vcard43 should be in the studio group")
	}
}
