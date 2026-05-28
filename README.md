# reticle-jobs

Go CLI for ingesting public job postings into a canonical data model.  
**P0 scope:** Karriere.NRW OpenData API.

## Quick start

```bash
go install github.com/devcany/reticle-jobs/cmd/reticle-jobs@latest

reticle-jobs ingest \
  --ort Detmold \
  --umkreis 4 \
  --feld 3
```

This fetches IT & Telekommunikation jobs (`--feld 3`) within 50 km of Detmold
(`--umkreis 4`) and prints a JSON array to stdout.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--source` | `karriere.nrw` | Data source (only `karriere.nrw` in P0) |
| `--ort` | — | Location name passed to the search |
| `--umkreis` | — | Radius ID 0–7 (requires `--ort`): 0=5 km … 4=50 km … 7=200 km |
| `--feld` | — | Tätigkeitsfeld ID, repeatable: 3=IT, 13=Verwaltung/Büro, … |
| `--out` | — | Write JSON to file instead of stdout |

## Output

JSON array of `Job` objects (see `internal/model/job.go`).

## Scoring (P1)

Add `--score` to rank results by weighted keyword matches in the job title:

```bash
reticle-jobs ingest \
  --ort Detmold \
  --umkreis 4 \
  --feld 3 \
  --score

# Custom keyword file:
reticle-jobs ingest --ort Detmold --umkreis 4 --feld 3 \
  --score --keywords /etc/reticle/keywords.json
```

Edit `keywords.json` at the repo root to adjust weights — no recompile needed.
Each job gets a `score` (sum of matched weights) and `matched` (which keywords hit).
Results are sorted descending by score, newest-first on ties.

## Roadmap

| Version | Scope |
|---------|-------|
| P0 | Karriere.NRW ingest + canonical model (this) |
| P1 | Scoring, embeddings, persona matching |
| P2 | Interamt connector |
| P3 | Telegram delivery |
