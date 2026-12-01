package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"marwa/guardian/internal/platform"
	"marwa/guardian/internal/store"
)

func TestParseTemperatureLines(t *testing.T) {
	got := platform.ParseTemperatureLines("perf|\\_TZ.THM0|318|K\r\nacpi|ACPI\\ThermalZone\\TZ00_0|3182|dK\nperf|bidon|0|K\nsys|x86_pkg_temp|47.25|C\nmal|forme\n")
	if len(got) != 3 {
		t.Fatalf("3 capteurs plausibles attendus (0 K écarté) : %+v", got)
	}
	if got[0].Celsius != 44.9 || got[1].Celsius != 45.1 || got[2].Celsius != 47.3 {
		t.Fatalf("conversions kelvin / dixièmes de kelvin / Celsius : %+v", got)
	}
}

func TestCheckTemperature(t *testing.T) {
	a, s := testAgent(t)
	fx := fixtures(t, map[string]string{"temperatures.json": `[{"sensor":"Zone CPU","celsius":93,"source":"essai"},{"sensor":"Carte mère","celsius":41,"source":"essai"}]`})
	t.Setenv("GUARDIAN_FIXTURES", fx)
	a.CheckTemperature()
	inc := open(s, "temperature_haute")
	if len(inc) != 1 || inc[0].Severity != store.Critical || !strings.Contains(inc[0].Problem, "93 °C") || !strings.Contains(inc[0].Title, "Surchauffe") {
		t.Fatalf("surchauffe critique attendue : %+v", inc)
	}
	if st := a.Status(); len(st.Temps) != 2 || st.Temps[0].Celsius != 93 {
		t.Fatalf("mesures dans l'état (la plus chaude d'abord) : %+v", st.Temps)
	}
	// Retour à la normale : incident résolu
	_ = os.WriteFile(filepath.Join(fx, "temperatures.json"), []byte(`[{"sensor":"Zone CPU","celsius":55}]`), 0o644)
	a.CheckTemperature()
	if len(open(s, "temperature_haute")) != 0 {
		t.Fatal("température redevenue normale : incident résolu")
	}
	// Trop froid
	_ = os.WriteFile(filepath.Join(fx, "temperatures.json"), []byte(`[{"sensor":"Zone CPU","celsius":3}]`), 0o644)
	a.CheckTemperature()
	if c := open(s, "temperature_basse"); len(c) != 1 || c[0].Severity != store.Warning {
		t.Fatalf("trop froid : avertissement attendu : %+v", c)
	}
	// Aucun capteur : « non mesurable », aucune alerte inventée
	_ = os.WriteFile(filepath.Join(fx, "temperatures.json"), []byte(`[]`), 0o644)
	a.CheckTemperature()
	if st := a.Status(); st.Temps != nil || !strings.Contains(st.Errors["temperature"], "aucun capteur") {
		t.Fatalf("aucun capteur : signalé comme non mesurable : %+v %v", st.Temps, st.Errors)
	}
}
