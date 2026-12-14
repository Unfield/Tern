// Package invoice bills a project's work: one line per task, and a time
// log of the hours behind them. src/pdfs/Invoice.svelte lays it out.
package invoice

import (
	"fmt"
	"math"
	"time"

	"dashboard/internal/db"
)

// Invoice is the props of src/pdfs/Invoice.svelte.
type Invoice struct {
	Number   string  `json:"number"`
	Issued   string  `json:"issued"`
	Due      string  `json:"due"`
	Customer string  `json:"customer"`
	Email    string  `json:"email"`
	Project  string  `json:"project"`
	Lines    []Line  `json:"lines"`
	Log      []Entry `json:"log"`
	Subtotal float64 `json:"subtotal"`
	TaxRate  float64 `json:"taxRate"`
	Tax      float64 `json:"tax"`
	Total    float64 `json:"total"`
}

// Line is a task billed.
type Line struct {
	Description string  `json:"description"`
	Hours       float64 `json:"hours"`
	Rate        float64 `json:"rate"`
	Amount      float64 `json:"amount"`
}

// Entry is time worked on a task on a day.
type Entry struct {
	Date  string  `json:"date"`
	Task  string  `json:"task"`
	Hours float64 `json:"hours"`
}

// TaxRate is the sales tax on every invoice.
const TaxRate = 0.19

// rates are the hourly rates by task priority.
var rates = map[string]float64{"high": 120, "medium": 95, "low": 80}

// New bills a project's tasks on the day now.
func New(p db.Project, tasks []db.Task, customer db.Profile, now time.Time) Invoice {
	inv := Invoice{
		Number:   fmt.Sprintf("INV-%d-%04d", now.Year(), p.ID),
		Issued:   now.Format("January 2, 2006"),
		Due:      now.AddDate(0, 0, 30).Format("January 2, 2006"),
		Customer: customer.DisplayName,
		Email:    customer.Email,
		Project:  p.Name,
		TaxRate:  TaxRate,
		Lines:    []Line{},
		Log:      []Entry{},
	}
	for _, t := range tasks {
		hours := 0.0
		for i, h := range worked(t) {
			inv.Log = append(inv.Log, Entry{Date: t.Created.AddDate(0, 0, i).Format("Jan 2, 2006"), Task: t.Title, Hours: h})
			hours += h
		}
		rate := rates[t.Priority]
		inv.Lines = append(inv.Lines, Line{Description: t.Title, Hours: hours, Rate: rate, Amount: cents(hours * rate)})
		inv.Subtotal += cents(hours * rate)
	}
	inv.Subtotal = cents(inv.Subtotal)
	inv.Tax = cents(inv.Subtotal * TaxRate)
	inv.Total = cents(inv.Subtotal + inv.Tax)
	return inv
}

// worked returns the hours logged on a task, a day each: the sample data
// has no time tracking, so they follow from the task's ID and priority.
func worked(t db.Task) []float64 {
	days := map[string]int{"high": 12, "medium": 8, "low": 5}[t.Priority]
	out := make([]float64, days)
	for i := range out {
		out[i] = 1 + float64((int(t.ID)*7+i*5)%13)/4 // 1 to 4 hours, in quarters
	}
	return out
}

func cents(v float64) float64 { return math.Round(v*100) / 100 }
