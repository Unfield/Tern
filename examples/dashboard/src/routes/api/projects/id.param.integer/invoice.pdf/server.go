// Package invoicepdf serves /api/projects/{id}/invoice.pdf: the project's
// invoice, laid out from src/pdfs/Invoice.svelte.
package invoicepdf

import (
	"strconv"
	"time"

	"github.com/Unfield/Tern/kit"

	"dashboard/internal/app"
	"dashboard/internal/invoice"
)

func GET(ctx *kit.Ctx) error {
	user, store, err := app.User(ctx)
	if err != nil {
		return err
	}
	id, _ := strconv.ParseInt(ctx.Param("id"), 10, 64)
	p, err := store.Project(ctx, user, id)
	if err != nil {
		return app.NotFound(err)
	}
	tasks, err := store.Tasks(ctx, p.ID)
	if err != nil {
		return err
	}
	customer, err := store.Profile(ctx, user)
	if err != nil {
		return err
	}
	inv := invoice.New(p, tasks, customer, time.Now())
	return ctx.PDF("Invoice", inv, inv.Number+".pdf")
}
