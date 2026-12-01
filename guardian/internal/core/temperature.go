package core

import (
	"errors"
	"fmt"
	"sort"

	"marwa/guardian/internal/platform"
	"marwa/guardian/internal/store"
)

// CheckTemperature : capteurs de température de l'ordinateur. Surchauffe (poussière, ventilateur, soleil, local
// fermé) : risque d'arrêt brutal et d'usure ; froid excessif : risque de condensation. Aucun capteur lisible : la
// console l'indique (« non mesurable »), rien n'est inventé.
func (a *Agent) CheckTemperature() {
	cfg := a.cfg()
	temps, err := platform.Temperatures()
	if err != nil {
		if errors.Is(err, platform.ErrNoSensor) {
			a.set(func(s *Status) { s.Temps = nil })
		}
		a.fail("temperature", err)
		return
	}
	a.ok("temperature")
	sort.Slice(temps, func(i, j int) bool { return temps[i].Celsius > temps[j].Celsius })
	a.set(func(s *Status) { s.Temps = temps })
	now := a.Now()
	hot, cold := temps[0], temps[len(temps)-1]
	_ = a.S.Metric("temperature_max", hot.Celsius, now)
	details := map[string]string{}
	for _, t := range temps {
		details[t.Sensor] = fmt.Sprintf("%.1f °C", t.Celsius)
	}
	// Chaud
	sev := 0
	switch {
	case hot.Celsius >= cfg.TempCritC:
		sev = store.Critical
	case hot.Celsius >= cfg.TempWarnC:
		sev = store.Warning
	}
	if sev == 0 {
		a.clear("temperature_haute", "", fmt.Sprintf("%.0f °C", hot.Celsius))
	} else {
		title := "Ordinateur chaud"
		if sev == store.Critical {
			title = "Surchauffe de l'ordinateur"
		}
		a.raise(store.Incident{Code: "temperature_haute", Severity: sev, Title: title,
			Problem:      fmt.Sprintf("Le capteur « %s » mesure %.0f °C (alerte à partir de %.0f °C, critique à %.0f °C).", hot.Sensor, hot.Celsius, cfg.TempWarnC, cfg.TempCritC),
			Consequences: "Un ordinateur trop chaud ralentit, peut s'éteindre brutalement pendant une vente et s'use plus vite (disque, carte mère).",
			Recommendations: []string{"Vérifiez que les grilles d'aération ne sont pas bouchées et que le ventilateur tourne.",
				"Éloignez le PC du soleil et des sources de chaleur ; laissez de l'espace autour.", "Faites dépoussiérer l'ordinateur par un technicien.",
				"Si la chaleur revient souvent : ventilateur ou pâte thermique à faire vérifier."},
			Details: details, Confidence: "mesuré par le capteur de l'ordinateur (zone thermique ; peut différer de la température exacte du processeur)"})
	}
	// Froid
	if cold.Celsius <= cfg.TempColdC {
		a.raise(store.Incident{Code: "temperature_basse", Severity: store.Warning, Title: "Ordinateur trop froid",
			Problem:      fmt.Sprintf("Le capteur « %s » mesure %.0f °C (alerte en dessous de %.0f °C).", cold.Sensor, cold.Celsius, cfg.TempColdC),
			Consequences: "Un ordinateur très froid peut subir de la condensation à la mise en marche (risque de court-circuit) ; une valeur aussi basse peut aussi venir d'un capteur défectueux.",
			Recommendations: []string{"Laissez l'ordinateur revenir à la température de la pièce avant de l'utiliser.", "Évitez les climatiseurs soufflant directement sur le PC.",
				"Si la pièce n'est pas froide : le capteur est peut-être défectueux, faites vérifier l'ordinateur."},
			Details: details, Confidence: "mesuré par le capteur de l'ordinateur"})
	} else {
		a.clear("temperature_basse", "", fmt.Sprintf("%.0f °C", cold.Celsius))
	}
}
