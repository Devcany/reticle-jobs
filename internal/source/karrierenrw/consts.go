// Package karrierenrw provides a client for the Karriere.NRW OpenData API.
package karrierenrw

// Feld maps taetigkeitsfeld IDs to the label strings returned by the API.
// Values are the exact strings from the detail endpoint's taetigkeitsfeld array.
// Confirmed (✓) = seen in live API responses; inferred (~) = pattern-derived.
var Feld = map[int]string{
	0:  "Erziehung und Bildung",          // ✓ confirmed
	1:  "Gesundheit, Sport und Soziales", // ✓ confirmed
	2:  "Handwerk und Produktion",        // ✓ confirmed
	3:  "IT und Telekommunikation",       // ✓ confirmed
	4:  "Kunst und Kultur",              // ✓ confirmed
	5:  "Landwirtschaft",               // ~ single word, unchanged
	6:  "Presse und Öffentlichkeitsarbeit", // ~ inferred (no live results)
	7:  "Recht",                         // ✓ confirmed
	8:  "Sicherheit und Ordnung",        // ✓ confirmed
	9:  "Sonstige Bereiche",             // ✓ confirmed
	10: "Technische Verwaltung",         // ✓ confirmed
	11: "Umwelt und Verwaltung",         // ~ inferred (no live results)
	12: "Verkehr, Transport und Logistik", // ~ inferred (no live results)
	13: "Verwaltung und Büro",           // ✓ confirmed
	14: "Wirtschaft, Finanzen und Marketing", // ✓ confirmed
	15: "Wissenschaft und Technik",      // ✓ confirmed
	16: "Zentrale Dienste und Personal", // ~ inferred (no live results)
}

// Laufbahngruppe maps laufbahngruppe IDs to their human-readable labels.
var Laufbahngruppe = map[int]string{
	0: "LG 1.1 Einfacher Dienst",
	1: "LG 1.2 Mittlerer Dienst",
	2: "LG 2.1 Gehobener Dienst",
	3: "LG 2.2 Höherer Dienst",
}

// Umkreis maps umkreis IDs to distance labels (for documentation only).
var Umkreis = map[int]string{
	0: "5km",
	1: "10km",
	2: "15km",
	3: "20km",
	4: "50km",
	5: "100km",
	6: "150km",
	7: "200km",
}
