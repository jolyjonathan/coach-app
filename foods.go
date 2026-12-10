package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Journal nutritionnel (spec 001, E13). Ciqual 2025 est une référence en
// lecture seule, embarquée dans le binaire (D-36) ; Open Food Facts n'est
// interrogé que par code-barres, et chaque produit trouvé est mis en cache
// dans foods_off pour être retrouvé ensuite par son nom.

//go:embed ref/ciqual2025.json
var ciqualRaw []byte

const foodsOffDDL = `CREATE TABLE IF NOT EXISTS foods_off (
	code VARCHAR(14) NOT NULL PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	kcal DOUBLE NULL, prot DOUBLE NULL, glu DOUBLE NULL,
	suc DOUBLE NULL, lip DOUBLE NULL, fib DOUBLE NULL,
	fetched_at DATETIME(3) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

type Food struct {
	Source string   `json:"source"`
	Code   string   `json:"code"`
	Name   string   `json:"name"`
	Group  string   `json:"group,omitempty"`
	Kcal   *float64 `json:"kcal,omitempty"`
	Prot   *float64 `json:"prot,omitempty"`
	Glu    *float64 `json:"glu,omitempty"`
	Suc    *float64 `json:"suc,omitempty"`
	Lip    *float64 `json:"lip,omitempty"`
	Fib    *float64 `json:"fib,omitempty"`
	folded string
}

var (
	ciqualOnce  sync.Once
	ciqualFoods []Food
)

func ciqual() []Food {
	ciqualOnce.Do(func() {
		var doc struct {
			Foods []struct {
				C, N, G                        string
				Kcal, Prot, Glu, Suc, Lip, Fib *float64
			} `json:"foods"`
		}
		if err := json.Unmarshal(ciqualRaw, &doc); err != nil {
			log.Printf("ciqual: %v", err)
			return
		}
		for _, f := range doc.Foods {
			ciqualFoods = append(ciqualFoods, Food{Source: "ciqual", Code: f.C, Name: f.N, Group: f.G,
				Kcal: f.Kcal, Prot: f.Prot, Glu: f.Glu, Suc: f.Suc, Lip: f.Lip, Fib: f.Fib, folded: foldFR(f.N)})
		}
	})
	return ciqualFoods
}

var frFold = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u",
	"ÿ", "y", "œ", "oe", "æ", "ae", "’", "'",
)

func foldFR(s string) string {
	return frFold.Replace(strings.ToLower(s))
}

func matchesAll(folded string, terms []string) bool {
	for _, t := range terms {
		if !strings.Contains(folded, t) {
			return false
		}
	}
	return true
}

const foodSearchMax = 25

// searchFoods cherche dans Ciqual et dans le cache Open Food Facts ; tous
// les mots doivent apparaître dans le nom, accents et casse ignorés. Les noms
// qui commencent par le premier mot passent devant.
func searchFoods(q string) ([]Food, error) {
	terms := strings.Fields(foldFR(q))
	if len(terms) == 0 {
		return []Food{}, nil
	}
	var out []Food
	for _, f := range ciqual() {
		if matchesAll(f.folded, terms) {
			out = append(out, f)
		}
	}
	cached, err := loadOffCache()
	if err != nil {
		return nil, err
	}
	for _, f := range cached {
		if matchesAll(f.folded, terms) {
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := strings.HasPrefix(out[i].folded, terms[0]), strings.HasPrefix(out[j].folded, terms[0])
		if pi != pj {
			return pi
		}
		return len(out[i].Name) < len(out[j].Name)
	})
	if len(out) > foodSearchMax {
		out = out[:foodSearchMax]
	}
	return out, nil
}

func loadOffCache() ([]Food, error) {
	rows, err := dbConn.Query(`SELECT code,name,kcal,prot,glu,suc,lip,fib FROM foods_off`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Food
	for rows.Next() {
		f := Food{Source: "off"}
		if err := rows.Scan(&f.Code, &f.Name, &f.Kcal, &f.Prot, &f.Glu, &f.Suc, &f.Lip, &f.Fib); err != nil {
			return nil, err
		}
		f.folded = foldFR(f.Name)
		out = append(out, f)
	}
	return out, rows.Err()
}

// --- Open Food Facts, par code-barres ---

var (
	offBaseURL   = "https://world.openfoodfacts.org"
	offClient    = &http.Client{Timeout: 5 * time.Second}
	barcodeRe    = regexp.MustCompile(`^\d{8,14}$`)
	errOffAbsent = errors.New("produit introuvable sur Open Food Facts")
)

func offLookup(code string) (Food, error) {
	var f Food
	if err := dbConn.QueryRow(`SELECT code,name,kcal,prot,glu,suc,lip,fib FROM foods_off WHERE code=?`, code).
		Scan(&f.Code, &f.Name, &f.Kcal, &f.Prot, &f.Glu, &f.Suc, &f.Lip, &f.Fib); err == nil {
		f.Source = "off"
		return f, nil
	}
	req, err := http.NewRequest(http.MethodGet, offBaseURL+"/api/v2/product/"+code+
		"?fields=product_name,product_name_fr,nutriments", nil)
	if err != nil {
		return f, err
	}
	req.Header.Set("User-Agent", "coach-app/1.0")
	res, err := offClient.Do(req)
	if err != nil {
		return f, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return f, errOffAbsent
	}
	if res.StatusCode != http.StatusOK {
		return f, fmt.Errorf("open food facts : HTTP %d", res.StatusCode)
	}
	var doc struct {
		Status  int `json:"status"`
		Product struct {
			Name      string         `json:"product_name"`
			NameFR    string         `json:"product_name_fr"`
			Nutriment map[string]any `json:"nutriments"`
		} `json:"product"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&doc); err != nil {
		return f, err
	}
	name := strings.TrimSpace(doc.Product.NameFR)
	if name == "" {
		name = strings.TrimSpace(doc.Product.Name)
	}
	if doc.Status != 1 || name == "" {
		return f, errOffAbsent
	}
	if r := []rune(name); len(r) > 255 {
		name = string(r[:255])
	}
	n := doc.Product.Nutriment
	f = Food{Source: "off", Code: code, Name: name,
		Kcal: offNum(n, "energy-kcal_100g"), Prot: offNum(n, "proteins_100g"), Glu: offNum(n, "carbohydrates_100g"),
		Suc: offNum(n, "sugars_100g"), Lip: offNum(n, "fat_100g"), Fib: offNum(n, "fiber_100g")}
	_, err = dbConn.Exec(`INSERT INTO foods_off (code,name,kcal,prot,glu,suc,lip,fib,fetched_at)
		VALUES (?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),kcal=VALUES(kcal),prot=VALUES(prot),
		glu=VALUES(glu),suc=VALUES(suc),lip=VALUES(lip),fib=VALUES(fib),fetched_at=VALUES(fetched_at)`,
		f.Code, f.Name, f.Kcal, f.Prot, f.Glu, f.Suc, f.Lip, f.Fib, time.Now().UTC())
	if err != nil {
		log.Printf("foods_off cache %s: %v", code, err)
	}
	return f, nil
}

func offNum(n map[string]any, key string) *float64 {
	v, ok := n[key].(float64)
	if !ok || v < 0 || v > 1000 {
		return nil
	}
	return &v
}

// GET /api/foods/search?q=…  ou  ?barcode=…
func handleFoodSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if code := strings.TrimSpace(r.URL.Query().Get("barcode")); code != "" {
		if !barcodeRe.MatchString(code) {
			writeErr(w, http.StatusBadRequest, "code-barres attendu : 8 à 14 chiffres")
			return
		}
		f, err := offLookup(code)
		if errors.Is(err, errOffAbsent) {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			log.Printf("open food facts %s: %v", code, err)
			writeErr(w, http.StatusBadGateway, "Open Food Facts injoignable pour le moment")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"foods": []Food{f}})
		return
	}
	q := r.URL.Query().Get("q")
	if len([]rune(q)) > 80 {
		writeErr(w, http.StatusBadRequest, "recherche trop longue")
		return
	}
	foods, err := searchFoods(q)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "recherche impossible")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"foods": foods})
}
