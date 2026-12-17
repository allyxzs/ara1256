
package main

import ("fmt";"math";"sort")

type Input struct {
	MonthlyRevenue float64 `json:"monthly_revenue"`
	MonthlyCosts   float64 `json:"monthly_costs"`
	ReceivablesDays float64 `json:"receivables_days"`
	PayablesDays   float64 `json:"payables_days"`
	InventoryDays  float64 `json:"inventory_days"`
	LateRate       float64 `json:"late_rate"`
	TopClientShare float64 `json:"top_client_share"`
	FixedCostShare float64 `json:"fixed_cost_share"`
}
type Leak struct { Key string; Amount float64; Advice string }
type Summary struct {
	Score float64; GapDays float64; TiedCash float64; MarginPct float64; Leaks []Leak
}
func demoInput() Input { return Input{120000,96000,52,28,35,0.18,0.42,0.61} }
func analyze(in Input) (Summary,error) {
	if in.MonthlyRevenue <= 0 { return Summary{}, fmt.Errorf("monthly_revenue must be > 0") }
	for _,v := range []float64{in.LateRate,in.TopClientShare,in.FixedCostShare} {
		if v < 0 || v > 1 { return Summary{}, fmt.Errorf("rates must be between 0 and 1") }
	}
	gap := in.ReceivablesDays + in.InventoryDays - in.PayablesDays
	if gap < 0 { gap = 0 }
	tied := in.MonthlyRevenue/30*gap
	margin := (in.MonthlyRevenue-in.MonthlyCosts)/in.MonthlyRevenue*100
	leaks := []Leak{
		{"leak_gap", tied, "shorten the cash conversion cycle"},
		{"leak_receivables", in.MonthlyRevenue/30*math.Max(0,in.ReceivablesDays-30), "invoice earlier and offer early-payment terms"},
		{"leak_late", in.MonthlyRevenue*in.LateRate, "automate reminders before due dates"},
		{"leak_concentration", in.MonthlyRevenue*math.Max(0,in.TopClientShare-0.25), "diversify the client base"},
		{"leak_fixed", in.MonthlyCosts*math.Max(0,in.FixedCostShare-0.5), "turn fixed costs into variable ones"},
	}
	sort.Slice(leaks, func(i,j int) bool { return leaks[i].Amount > leaks[j].Amount })
	score := 100.0
	score -= math.Min(30, gap*0.4); score -= in.LateRate*60
	score -= math.Max(0,in.TopClientShare-0.25)*60; score -= math.Max(0,in.FixedCostShare-0.5)*50
	if margin < 10 { score -= (10-margin) }
	if score < 0 { score = 0 }
	return Summary{math.Round(score*10)/10, gap, math.Round(tied), math.Round(margin*10)/10, leaks}, nil
}
func (s Summary) text() string {
	out := fmt.Sprintf("ARA 1256 - Cash Flow Consultant (demo, 2026-12-17)\nhealth score %.1f · cash gap %.0f days · cash tied up %.0f · margin %.1f%%\nleaks ranked:\n", s.Score, s.GapDays, s.TiedCash, s.MarginPct)
	for _,l := range s.Leaks { out += fmt.Sprintf("- %s %.0f — %s\n", l.Key, l.Amount, l.Advice) }
	return out
}
type metric struct { K string `json:"k"`; V float64 `json:"v"` }
type item struct { K string `json:"k"`; V float64 `json:"v"`; D string `json:"d,omitempty"` }
func (s Summary) jsonMap() map[string]any {
	items := []item{}
	for _,l := range s.Leaks { items = append(items, item{l.Key, math.Round(l.Amount), l.Advice}) }
	return map[string]any{"agent":"ara1256",
		"metrics":[]metric{{"score",s.Score},{"gap_days",s.GapDays},{"tied_cash",s.TiedCash},{"margin_pct",s.MarginPct}},
		"items":items}
}
