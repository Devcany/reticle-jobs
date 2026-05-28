// reticle-jobs is a CLI for ingesting job postings from public sources.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/devcany/reticle-jobs/internal/scoring"
	"github.com/devcany/reticle-jobs/internal/source/karrierenrw"
)

func main() {
	log.SetFlags(log.Ltime | log.Lshortfile)

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: reticle-jobs <subcommand>")
		fmt.Fprintln(os.Stderr, "  ingest  fetch job postings from a source")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "ingest":
		runIngest(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand: %q\n", os.Args[1])
		fmt.Fprintln(os.Stderr, "available: ingest")
		os.Exit(1)
	}
}

// -------------------------------------------------------------------
// Subcommand: ingest
// -------------------------------------------------------------------

// multiIntFlag is a flag.Value that accepts repeated integer flags.
type multiIntFlag []int

func (m *multiIntFlag) String() string { return fmt.Sprintf("%v", []int(*m)) }
func (m *multiIntFlag) Set(s string) error {
	v, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("%q is not an integer", s)
	}
	*m = append(*m, v)
	return nil
}

func runIngest(args []string) {
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)

	source   := fs.String("source", "karriere.nrw", "data source (only karriere.nrw in P0/P1)")
	ort      := fs.String("ort", "", "location name for the search")
	umkreis  := fs.Int("umkreis", -1, "radius ID 0..7 (only with --ort); -1 = omit")
	out      := fs.String("out", "", "write JSON to this file instead of stdout")
	doScore  := fs.Bool("score", false, "score and sort results by weighted keyword matches in title")
	kwPath   := fs.String("keywords", "keywords.json", "path to keywords.json weight file (used with --score)")

	var feldFlags multiIntFlag
	fs.Var(&feldFlags, "feld", "taetigkeitsfeld ID (repeatable); e.g. --feld 3")

	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}

	if *source != "karriere.nrw" {
		fmt.Fprintf(os.Stderr, "unknown source %q (only karriere.nrw supported in P0/P1)\n", *source)
		os.Exit(1)
	}

	p := karrierenrw.SearchParams{
		Ort:  *ort,
		Feld: []int(feldFlags),
	}
	if *umkreis >= 0 {
		u := *umkreis
		p.Umkreis = &u
	}

	client := karrierenrw.New()
	jobs, err := client.Ingest(context.Background(), p)
	if err != nil {
		log.Fatalf("ingest failed: %v", err)
	}

	// P1: optional scoring + sorting
	if *doScore {
		weights, err := scoring.Load(*kwPath)
		if err != nil {
			log.Fatalf("scoring: %v", err)
		}
		jobs = scoring.Score(jobs, weights)
		scoring.Sort(jobs)
	}

	data, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		log.Fatalf("json marshal: %v", err)
	}

	if *out != "" {
		if err := os.WriteFile(*out, data, 0644); err != nil {
			log.Fatalf("write %s: %v", *out, err)
		}
		log.Printf("wrote %d job(s) to %s", len(jobs), *out)
	} else {
		fmt.Println(string(data))
	}
}
