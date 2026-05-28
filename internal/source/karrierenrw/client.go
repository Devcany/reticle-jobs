package karrierenrw

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/devcany/reticle-jobs/internal/model"
)

const (
	baseURL   = "https://api.karriere.nrw/v1.0/opennrw"
	userAgent = "reticle-jobs/0.1 (+github.com/devcany/reticle-jobs)"
)

// SearchParams holds the parameters for the search endpoint.
type SearchParams struct {
	Text     string
	Ort      string
	Umkreis  *int // nil = not sent; only valid when Ort is set
	Feld     []int
	Laufbahn []int
}

// Client is the Karriere.NRW API client.
// Use New() to construct one; never use http.DefaultClient.
type Client struct {
	http *http.Client
}

// New returns a Client with a 15s timeout.
func New() *Client {
	return &Client{
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

// -------------------------------------------------------------------
// Internal API response types
// -------------------------------------------------------------------

// searchResponse is the JSON envelope returned by the search endpoint.
type searchResponse struct {
	ResultsCount int            `json:"results_count"`
	Results      []searchResult `json:"results"`
}

type searchResult struct {
	UUID                   string  `json:"uuid"`
	Score                  float64 `json:"score"`
	AusschreibendeBehoerde string  `json:"ausschreibende_behoerde"`
	TitelDerStelle         string  `json:"titel_der_stelle"`
	Erscheinungsdatum      string  `json:"erscheinungsdatum"`
	Bewerbungsfrist        string  `json:"bewerbungsfrist"`
	Ort                    string  `json:"ort"`
}

// detailResponse mirrors the detail endpoint's JSON structure.
type detailResponse struct {
	UUID                   string   `json:"uuid"`
	Ressort                string   `json:"ressort"`
	Behoerde               string   `json:"behoerde"`
	AusschreibendeBehoerde string   `json:"ausschreibende_behoerde"`
	TitelDerStelle         string   `json:"titel_der_stelle"`
	Taetigkeitsfeld        []string `json:"taetigkeitsfeld"`
	Stellenbeschreibung    string   `json:"stellenbeschreibung"`
	AnzahlOffenerStellen   int      `json:"anzahl_offener_stellen"`
	Erscheinungsdatum      string   `json:"erscheinungsdatum"`
	Bewerbungsfrist        string   `json:"bewerbungsfrist"`
	Laufbahngruppe         string   `json:"laufbahngruppe"`
	BesoldungEntgelt       []string `json:"besoldung_entgelt"`
	Befristung             string   `json:"befristung"`
	BefristungBis          string   `json:"befristung_bis"`
	Arbeitszeit            []string `json:"arbeitszeit"`
	InterneKennziffer      string   `json:"interne_kennziffer"`
	JetztBewerben          string   `json:"jetzt_bewerben"`
	Strasse                string   `json:"strasse"`
	Ort                    string   `json:"ort"`
	PLZ                    string   `json:"plz"`
	Lat                    float64  `json:"lat"`
	Lon                    float64  `json:"lon"`
	URL                    string   `json:"url"`
	NRWWeit                bool     `json:"nrwweit"`
}

// -------------------------------------------------------------------
// Public methods
// -------------------------------------------------------------------

// Search calls the search endpoint and returns the list of results.
func (c *Client) Search(ctx context.Context, p SearchParams) ([]searchResult, error) {
	q := url.Values{}
	if p.Text != "" {
		q.Set("text", p.Text)
	}
	if p.Ort != "" {
		q.Set("ort", p.Ort)
		if p.Umkreis != nil {
			q.Set("umkreis", strconv.Itoa(*p.Umkreis))
		}
	}
	for _, f := range p.Feld {
		q.Add("taetigkeitsfeld", strconv.Itoa(f))
	}
	for _, l := range p.Laufbahn {
		q.Add("laufbahngruppe", strconv.Itoa(l))
	}

	endpoint := baseURL + "/suche?" + q.Encode()
	var sr searchResponse
	if err := c.get(ctx, endpoint, &sr); err != nil {
		return nil, fmt.Errorf("karrierenrw search: %w", err)
	}
	return sr.Results, nil
}

// Detail fetches a single job posting by UUID.
func (c *Client) Detail(ctx context.Context, uuid string) (*detailResponse, error) {
	endpoint := baseURL + "/stellenausschreibungen/" + url.PathEscape(uuid)
	var dr detailResponse
	if err := c.get(ctx, endpoint, &dr); err != nil {
		return nil, fmt.Errorf("karrierenrw detail %s: %w", uuid, err)
	}
	return &dr, nil
}

// Ingest runs a full search → detail → map pipeline.
// Individual detail failures are logged and skipped; they do not abort the run.
func (c *Client) Ingest(ctx context.Context, p SearchParams) ([]model.Job, error) {
	results, err := c.Search(ctx, p)
	if err != nil {
		return nil, err
	}
	log.Printf("karrierenrw: search returned %d results", len(results))

	jobs := make([]model.Job, 0, len(results))
	for i, r := range results {
		if i > 0 {
			// Polite delay between detail requests.
			select {
			case <-ctx.Done():
				return jobs, ctx.Err()
			case <-time.After(1 * time.Second):
			}
		}

		detail, err := c.Detail(ctx, r.UUID)
		if err != nil {
			log.Printf("karrierenrw: skip %s (%q): %v", r.UUID, r.TitelDerStelle, err)
			continue
		}
		jobs = append(jobs, mapToJob(detail))
	}
	return jobs, nil
}

// -------------------------------------------------------------------
// Internal helpers
// -------------------------------------------------------------------

func (c *Client) get(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, endpoint)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}
