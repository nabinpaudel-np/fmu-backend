package taxonomy

import "testing"

func TestAddLegacyNames(t *testing.T) {
	m := map[string]string{"diploma / associate degree": "d1", "business & management": "b1", "bachelor's": "x"}
	AddLegacyNames(m)
	if m["associate"] != "d1" || m["diploma"] != "d1" || m["business"] != "b1" {
		t.Errorf("legacy names not added: %v", m)
	}
	if _, ok := m["disability services"]; ok {
		t.Errorf("alias added without its current name in the map")
	}
	m2 := map[string]string{"associate": "old"}
	AddLegacyNames(m2)
	if m2["associate"] != "old" {
		t.Errorf("existing name overwritten")
	}
}
