// ARA 2044 Human in the Loop Designer — pure scoring core, stdlib only.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const Agent = "ara2044"
const Port = 20440
const Version = "1.0.0"

type Metric struct {
	Key    string
	Weight float64
	Invert bool
}

var Metrics = []Metric{
	{Key: "risk", Weight: 0.35, Invert: true},
	{Key: "reversibility", Weight: 0.25, Invert: false},
	{Key: "audit_trail", Weight: 0.2, Invert: false},
	{Key: "confidence", Weight: 0.2, Invert: false},
}

var DemoItems = []map[string]any{
	map[string]any{"name": "Send Email", "risk": 42.0, "reversibility": 35.0, "audit_trail": 90.0, "confidence": 88.0},
	map[string]any{"name": "Publish Release", "risk": 58.0, "reversibility": 48.0, "audit_trail": 94.0, "confidence": 81.0},
	map[string]any{"name": "Refund Payment", "risk": 71.0, "reversibility": 62.0, "audit_trail": 97.0, "confidence": 76.0},
	map[string]any{"name": "Delete Records", "risk": 89.0, "reversibility": 12.0, "audit_trail": 85.0, "confidence": 69.0},
	map[string]any{"name": "Schedule Meeting", "risk": 24.0, "reversibility": 92.0, "audit_trail": 78.0, "confidence": 93.0},
	map[string]any{"name": "Change Prices", "risk": 66.0, "reversibility": 71.0, "audit_trail": 89.0, "confidence": 74.0},
}

type ScoredItem struct {
	Name    string             `json:"name"`
	Score   float64            `json:"score"`
	Band    string             `json:"band"`
	Level   int                `json:"level"`
	Flags   []string           `json:"flags"`
	Metrics map[string]float64 `json:"metrics"`
}

type Summary struct {
	Count   int     `json:"count"`
	Average float64 `json:"average"`
	Best    string  `json:"best"`
	Worst   string  `json:"worst"`
	Flagged int     `json:"flagged"`
}

type Result struct {
	Agent           string       `json:"agent"`
	Items           []ScoredItem `json:"items"`
	Summary         Summary      `json:"summary"`
	Recommendations []string     `json:"recommendations"`
}

func BandOf(score float64) string {
	switch {
	case score >= 80:
		return "excellent"
	case score >= 65:
		return "good"
	case score >= 50:
		return "watch"
	default:
		return "critical"
	}
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

func ScoreItem(item map[string]any) (ScoredItem, error) {
	name, _ := item["name"].(string)
	if strings.TrimSpace(name) == "" {
		return ScoredItem{}, fmt.Errorf("item.name is required")
	}
	total := 0.0
	metrics := map[string]float64{}
	flags := []string{}
	for _, m := range Metrics {
		raw, ok := item[m.Key].(float64)
		if !ok || raw < 0 || raw > 100 {
			return ScoredItem{}, fmt.Errorf("metric %s must be 0-100", m.Key)
		}
		metrics[m.Key] = raw
		eff := raw
		if m.Invert {
			eff = 100 - raw
		}
		total += m.Weight * eff
		if eff < 40 {
			flags = append(flags, m.Key)
		}
	}
	score := round1(total)
	level := int(score / 20)
	if level > 5 {
		level = 5
	}
	return ScoredItem{Name: name, Score: score, Band: BandOf(score), Level: level, Flags: flags, Metrics: metrics}, nil
}

func Analyze(items []map[string]any) (Result, error) {
	if len(items) == 0 {
		return Result{}, fmt.Errorf("expected at least one item")
	}
	scored := make([]ScoredItem, 0, len(items))
	sum, flagged := 0.0, 0
	for _, it := range items {
		s, err := ScoreItem(it)
		if err != nil {
			return Result{}, err
		}
		scored = append(scored, s)
		sum += s.Score
		if len(s.Flags) > 0 {
			flagged++
		}
	}
	ordered := append([]ScoredItem(nil), scored...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Score > ordered[j].Score })
	average := round1(sum / float64(len(scored)))
	recs := []string{}
	for _, s := range scored {
		if s.Band == "critical" {
			recs = append(recs, "rec_critical")
			break
		}
	}
	if flagged > 0 {
		recs = append(recs, "rec_flags")
	}
	if average >= 80 {
		recs = append(recs, "rec_routine")
	} else {
		recs = append(recs, "rec_improve")
	}
	return Result{Agent: Agent, Items: scored,
		Summary: Summary{Count: len(scored), Average: average, Best: ordered[0].Name,
			Worst: ordered[len(ordered)-1].Name, Flagged: flagged},
		Recommendations: recs}, nil
}

func DemoResult() Result {
	r, _ := Analyze(DemoItems)
	return r
}

func GraficoSVG() string {
	r := DemoResult()
	height := 76 + len(r.Items)*44
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\">\n", height, height)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#07090f\"/>\n", height)
	fmt.Fprintf(&b, "<text x=\"24\" y=\"34\" font-size=\"20\" font-weight=\"bold\" fill=\"#f3f6fb\">ARA 2044 · Human in the Loop Designer — demo scores</text>\n")
	for i, it := range r.Items {
		y := 56 + i*44
		w := int(math.Round(it.Score * 4.4))
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" font-size=\"15\" fill=\"#e5ebf5\">%s</text>", y+16, it.Name)
		fmt.Fprintf(&b, "<rect x=\"230\" y=\"%d\" width=\"440\" height=\"20\" rx=\"6\" fill=\"#1c2436\"/>", y)
		fmt.Fprintf(&b, "<rect x=\"230\" y=\"%d\" width=\"%d\" height=\"20\" rx=\"6\" fill=\"#f59e0b\"/>", y, w)
		fmt.Fprintf(&b, "<text x=\"682\" y=\"%d\" font-size=\"15\" font-weight=\"bold\" fill=\"#f59e0b\">%.1f</text>\n", y+16, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
