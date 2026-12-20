package tools

import (
	"fmt"

	mcpregistry "github.com/katbyte/go-kt/mcp/registry"
)

// pageIn is a call's page as go-kt pages every list, with the list's own default for a call that names no limit, so no list gives more or fewer
// rows than it did before it could be paged.
func pageIn(limit, offset, def int) mcpregistry.PageIn {
	return mcpregistry.PageIn{Limit: mcpregistry.LimitOr(limit, def), Offset: offset}
}

// pageOf is one page of a list held whole.
func pageOf[T any](all []T, limit, offset, def int) ([]T, mcpregistry.PageOut) {
	return mcpregistry.Page(all, pageIn(limit, offset, def))
}

// pager keeps one page of a list read a row at a time, counting every row, so a long list is never held whole.
type pager struct{ limit, offset, total, kept int }

// newPager is a pager for a call's page.
func newPager(in mcpregistry.PageIn) *pager {
	limit, offset := in.Args()

	return &pager{limit: limit, offset: offset}
}

// keep counts a row and says whether it is on the page.
func (p *pager) keep() bool {
	p.total++
	if p.total <= p.offset || p.kept == p.limit {
		return false
	}
	p.kept++

	return true
}

// page is where the rows kept sit in the whole list.
func (p *pager) page() mcpregistry.PageOut { return mcpregistry.Paged(p.offset, p.kept, p.total) }

// readOn is the end of a note on a page that is not the last: the offset that has the next.
func readOn(page mcpregistry.PageOut) string {
	return fmt.Sprintf("offset %d has the next", page.NextOffset)
}

// shown says, for a note, which rows of a list a page holds: the first 50, or 101 to 150.
func shown(page mcpregistry.PageOut, n int) string {
	if page.Offset == 0 {
		return fmt.Sprintf("the first %d", n)
	}

	return fmt.Sprintf("%d to %d", page.Offset+1, page.Offset+n)
}
