package domain

import "testing"

func f(v float64) *float64 { return &v }

func TestValidate(t *testing.T) {
	ok := func() NewDelivery {
		return NewDelivery{HubID: "hub-centro", DestLat: f(-34.60), DestLng: f(-58.38), WeightKg: f(1.2)}
	}
	cases := []struct {
		name  string
		mod   func(*NewDelivery)
		valid bool
	}{
		{"ejemplo de la consigna", func(*NewDelivery) {}, true},
		{"peso máximo", func(d *NewDelivery) { d.WeightKg = f(2) }, true},
		{"peso mínimo", func(d *NewDelivery) { d.WeightKg = f(0.001) }, true},
		{"fuera de CABA se acepta", func(d *NewDelivery) { d.DestLng = f(-58.31) }, true},
		{"sin hub: automático", func(d *NewDelivery) { d.HubID = "" }, true},
		{"ni con 100% llega", func(d *NewDelivery) { d.DestLng = f(-58.20) }, false},
		{"ningún hub llega", func(d *NewDelivery) { d.HubID, d.DestLng = "", f(-58.20) }, false},
		{"peso 0", func(d *NewDelivery) { d.WeightKg = f(0) }, false},
		{"peso negativo", func(d *NewDelivery) { d.WeightKg = f(-1) }, false},
		{"peso 2.01", func(d *NewDelivery) { d.WeightKg = f(2.01) }, false},
		{"sin peso", func(d *NewDelivery) { d.WeightKg = nil }, false},
		{"sin lat", func(d *NewDelivery) { d.DestLat = nil }, false},
		{"sin lng", func(d *NewDelivery) { d.DestLng = nil }, false},
		{"hub inexistente", func(d *NewDelivery) { d.HubID = "hub-x" }, false},
		{"lat 91", func(d *NewDelivery) { d.DestLat = f(91) }, false},
		{"lng 181", func(d *NewDelivery) { d.DestLng = f(181) }, false},
	}
	for _, c := range cases {
		d := ok()
		c.mod(&d)
		if err := d.Validate(); (err == nil) != c.valid {
			t.Errorf("%s: err = %v, quería válido = %v", c.name, err, c.valid)
		}
	}
}

func TestCandidates(t *testing.T) {
	// Destino al lado de Hub Sur: sin hub elegido, del más cercano al más lejano.
	got := Candidates("", -34.665, -58.43)
	if len(got) != 3 || got[0].HubID != "hub-sur" || got[1].HubID != "hub-centro" || got[2].HubID != "hub-norte" {
		t.Fatalf("orden = %+v", got)
	}
	// Cerca manda el piso de 30; lejos, los segundos de vuelo.
	if got[0].MinBattery != 30 || got[2].MinBattery < 79 || got[2].MinBattery > 82 {
		t.Fatalf("batería = %+v", got)
	}
	if only := Candidates("hub-norte", -34.665, -58.43); len(only) != 1 || only[0] != got[2] {
		t.Fatalf("hub elegido = %+v", only)
	}
	if none := Candidates("hub-norte", -34.70, -58.36); len(none) != 0 {
		t.Fatalf("fuera de autonomía = %+v", none)
	}
}
