package karrierenrw

import (
	"time"

	"github.com/devcany/reticle-jobs/internal/model"
)

// mapToJob converts a Karriere.NRW detail response to the canonical Job struct.
func mapToJob(d *detailResponse) model.Job {
	return model.Job{
		SourceID:    d.UUID,
		Source:      "karriere.nrw",
		Title:       d.TitelDerStelle,
		Employer:    d.AusschreibendeBehoerde,
		Field:       d.Taetigkeitsfeld,
		Location:    d.Ort,
		PLZ:         d.PLZ,
		Lat:         d.Lat,
		Lon:         d.Lon,
		Career:      d.Laufbahngruppe,
		Pay:         d.BesoldungEntgelt,
		Contract:    d.Befristung,
		PublishedAt: d.Erscheinungsdatum,
		Deadline:    d.Bewerbungsfrist,
		ApplyVia:    d.JetztBewerben,
		DescHTML:    d.Stellenbeschreibung,
		URL:         d.URL,
		FetchedAt:   time.Now().UTC(),
	}
}
