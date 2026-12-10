package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Échantillons de glucose (spec 001, E8 à E12). Chaque valeur est chiffrée
// ligne par ligne ; seul l'horodatage reste en clair pour les requêtes de
// période. Unité de stockage : mg/dL.

const glucoseDDL = `
CREATE TABLE IF NOT EXISTS glucose_samples (
  user_id VARCHAR(64)  NOT NULL,
  ts      DATETIME(3)  NOT NULL,
  val     VARCHAR(255) NOT NULL,
  PRIMARY KEY (user_id, ts)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`

type GlucoseSample struct {
	T    time.Time `json:"t"`
	MgDL float64   `json:"v"`
}

const (
	glucoseMinMgDL     = 20
	glucoseMaxMgDL     = 600
	mmolToMgDL         = 18.0182
	glucoseGap         = 30 * time.Minute
	glucoseSampleCap   = 15 * time.Minute
	glucoseMaxRange    = 8 * 24 * time.Hour
	glucoseMaxPerBatch = 20000
)

var glucoseTimeLayouts = []string{
	"2006-01-02 15:04:05 -0700",
	time.RFC3339Nano,
	"2006-01-02T15:04:05-0700",
}

func parseGlucoseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, l := range glucoseTimeLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC().Truncate(time.Millisecond), true
		}
	}
	return time.Time{}, false
}

// glucoseUnitFactor : Apple exporte « mg/dL » ou « mmol<180.15…>/L ».
func glucoseUnitFactor(units string) (float64, bool) {
	u := strings.ToLower(strings.ReplaceAll(units, " ", ""))
	switch {
	case u == "" || strings.HasPrefix(u, "mg/dl"):
		return 1, true
	case strings.HasPrefix(u, "mmol"):
		return mmolToMgDL, true
	}
	return 0, false
}

// parseGlucoseFromAHAE extrait les échantillons `blood_glucose` d'un envoi
// Health Auto Export. Les autres métriques sont laissées au parseur physio.
func parseGlucoseFromAHAE(raw []byte, now time.Time) ([]GlucoseSample, int) {
	var payload struct {
		Data struct {
			Metrics []struct {
				Name  string `json:"name"`
				Units string `json:"units"`
				Data  []struct {
					Date string  `json:"date"`
					Qty  float64 `json:"qty"`
				} `json:"data"`
			} `json:"metrics"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return nil, 0
	}
	byTime := map[time.Time]float64{}
	ignored := 0
	for _, m := range payload.Data.Metrics {
		if m.Name != "blood_glucose" {
			continue
		}
		f, ok := glucoseUnitFactor(m.Units)
		if !ok {
			ignored += len(m.Data)
			continue
		}
		for _, d := range m.Data {
			t, ok := parseGlucoseTime(d.Date)
			v := math.Round(d.Qty*f*10) / 10
			if !ok || v < glucoseMinMgDL || v > glucoseMaxMgDL ||
				t.After(now.Add(24*time.Hour)) || t.Before(now.AddDate(-2, 0, 0)) {
				ignored++
				continue
			}
			byTime[t] = v
		}
	}
	out := make([]GlucoseSample, 0, len(byTime))
	for t, v := range byTime {
		out = append(out, GlucoseSample{T: t, MgDL: v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].T.Before(out[j].T) })
	return out, ignored
}

func sealGlucose(v float64) (string, error) {
	plain := strconv.FormatFloat(v, 'f', 1, 64)
	if err := initTokenAEAD(); err != nil {
		if getenv("COACH_ALLOW_CLEARTEXT", "") == "1" {
			return plain, nil
		}
		return "", err
	}
	return encryptWithAEAD(tokenAEAD, plain)
}

func openGlucose(stored string) (float64, error) {
	plain := stored
	if strings.HasPrefix(stored, encPrefix) {
		if err := initTokenAEAD(); err != nil {
			return 0, err
		}
		p, err := decryptWithAEAD(tokenAEAD, stored)
		if err != nil {
			return 0, err
		}
		plain = p
	}
	return strconv.ParseFloat(plain, 64)
}

// storeGlucose est idempotent : un second envoi du même échantillon
// remplace la valeur sans créer de doublon (clé user_id + ts).
func storeGlucose(uid string, samples []GlucoseSample) error {
	if len(samples) == 0 {
		return nil
	}
	tx, err := dbConn.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO glucose_samples (user_id,ts,val) VALUES (?,?,?)
		ON DUPLICATE KEY UPDATE val=VALUES(val)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, s := range samples {
		enc, err := sealGlucose(s.MgDL)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := stmt.Exec(uid, s.T, enc); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func loadGlucose(uid string, from, to time.Time) ([]GlucoseSample, error) {
	rows, err := dbConn.Query(`SELECT ts,val FROM glucose_samples
		WHERE user_id=? AND ts>=? AND ts<? ORDER BY ts`, uid, from.UTC(), to.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GlucoseSample
	for rows.Next() {
		var t time.Time
		var enc string
		if err := rows.Scan(&t, &enc); err != nil {
			return nil, err
		}
		v, err := openGlucose(enc)
		if err != nil {
			return nil, err
		}
		out = append(out, GlucoseSample{T: t.UTC(), MgDL: v})
	}
	return out, rows.Err()
}

func loadAllGlucose(uid string) ([]GlucoseSample, error) {
	return loadGlucose(uid, time.Unix(0, 0), time.Now().Add(48*time.Hour))
}

func deleteGlucose(uid string) error {
	_, err := dbConn.Exec(`DELETE FROM glucose_samples WHERE user_id=?`, uid)
	return err
}

type glucoseGapRange struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// glucoseGaps renvoie les intervalles de plus de 30 min sans mesure dans
// [from, to], bords compris.
func glucoseGaps(s []GlucoseSample, from, to time.Time) []glucoseGapRange {
	var gaps []glucoseGapRange
	prev := from
	for _, x := range s {
		if x.T.Sub(prev) > glucoseGap {
			gaps = append(gaps, glucoseGapRange{prev, x.T})
		}
		prev = x.T
	}
	if to.Sub(prev) > glucoseGap {
		gaps = append(gaps, glucoseGapRange{prev, to})
	}
	return gaps
}

type glucoseSummary struct {
	CoveredMin float64 `json:"coveredMin"`
	BelowMin   float64 `json:"belowMin"`
	AboveMin   float64 `json:"aboveMin"`
	Low        float64 `json:"low"`
	High       float64 `json:"high"`
}

// summarizeGlucose pondère chaque mesure par le temps jusqu'à la suivante,
// plafonné à 15 min pour qu'un trou ne compte pas comme du temps mesuré.
func summarizeGlucose(s []GlucoseSample, to time.Time, low, high float64) glucoseSummary {
	out := glucoseSummary{Low: low, High: high}
	for i, x := range s {
		end := to
		if i+1 < len(s) {
			end = s[i+1].T
		}
		d := end.Sub(x.T)
		if d > glucoseSampleCap {
			d = glucoseSampleCap
		}
		if d <= 0 {
			continue
		}
		m := d.Minutes()
		out.CoveredMin += m
		if low > 0 && x.MgDL < low {
			out.BelowMin += m
		}
		if high > 0 && x.MgDL > high {
			out.AboveMin += m
		}
	}
	round := func(v float64) float64 { return math.Round(v) }
	out.CoveredMin, out.BelowMin, out.AboveMin = round(out.CoveredMin), round(out.BelowMin), round(out.AboveMin)
	return out
}

func parseGlucoseRange(r *http.Request) (time.Time, time.Time, error) {
	q := r.URL.Query()
	from, err1 := time.Parse(time.RFC3339, q.Get("from"))
	to, err2 := time.Parse(time.RFC3339, q.Get("to"))
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, errors.New("from et to attendus au format RFC 3339")
	}
	if !to.After(from) || to.Sub(from) > glucoseMaxRange {
		return time.Time{}, time.Time{}, errors.New("période invalide (8 jours au plus)")
	}
	return from.UTC(), to.UTC(), nil
}

func parseThreshold(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < glucoseMinMgDL || v > glucoseMaxMgDL {
		return 0
	}
	return v
}

// GET /api/glucose?from=…&to=…[&low=…&high=…]
func handleGlucoseRange(w http.ResponseWriter, r *http.Request) {
	uid := currentUser(r)
	if !hasHealthConsent(uid) {
		writeErr(w, http.StatusForbidden, "consentement aux données de santé requis")
		return
	}
	from, to, err := parseGlucoseRange(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	samples, err := loadGlucose(uid, from, to)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "lecture impossible")
		return
	}
	end := to
	if now := time.Now().UTC(); end.After(now) {
		end = now
	}
	resp := map[string]any{
		"samples": samplesOrEmpty(samples),
		"gaps":    glucoseGaps(samples, from, end),
	}
	low, high := parseThreshold(r.URL.Query().Get("low")), parseThreshold(r.URL.Query().Get("high"))
	if low > 0 || high > 0 {
		resp["summary"] = summarizeGlucose(samples, end, low, high)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, resp)
}

func samplesOrEmpty(s []GlucoseSample) []GlucoseSample {
	if s == nil {
		return []GlucoseSample{}
	}
	return s
}

func hasHealthConsent(uid string) bool {
	usersMu.RLock()
	defer usersMu.RUnlock()
	u := usersByID[uid]
	return u != nil && u.HealthConsent != nil && u.HealthConsent.Version == CurrentPrivacyVersion
}

type glucoseReceipt struct {
	Last24h    int        `json:"last24h"`
	Total      int        `json:"total"`
	LastSample *time.Time `json:"lastSample,omitempty"`
}

func glucoseReceiptFor(uid string, now time.Time) (glucoseReceipt, error) {
	var out glucoseReceipt
	var last sql.NullTime
	err := dbConn.QueryRow(`SELECT COUNT(*), COALESCE(SUM(ts >= ?),0), MAX(ts)
		FROM glucose_samples WHERE user_id=?`, now.Add(-24*time.Hour), uid).
		Scan(&out.Total, &out.Last24h, &last)
	if err != nil {
		return out, err
	}
	if last.Valid {
		t := last.Time.UTC()
		out.LastSample = &t
	}
	return out, nil
}
