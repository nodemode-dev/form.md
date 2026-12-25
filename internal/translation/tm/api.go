package tm

import (
	"context"
	"errors"
	"io"

	"github.com/nodemode-ai/form.md/internal/store"
)

var errPending = errors.New("not built yet")

func New(db *store.Store) *Store { return &Store{db: db} }

func (s *Store) Add(ctx context.Context, workspaceID string, e Entry) error { return errPending }

func (s *Store) Lookup(ctx context.Context, workspaceID, text, src, tgt string, prev, next string, limit int) ([]Match, error) {
	return nil, errPending
}

func (s *Store) Delete(ctx context.Context, workspaceID, id string) error { return errPending }

func (s *Store) Count(ctx context.Context, workspaceID string) (int, error) { return 0, errPending }

func (s *Store) ImportTMX(ctx context.Context, workspaceID string, r io.Reader, opt ImportOptions) (ImportResult, error) {
	return ImportResult{}, errPending
}

func (s *Store) ExportTMX(ctx context.Context, workspaceID string, w io.Writer, opt ExportOptions) (int, error) {
	return 0, errPending
}

func (s *Store) TermAdd(ctx context.Context, workspaceID string, t Term) (Term, error) {
	return Term{}, errPending
}

func (s *Store) TermFind(ctx context.Context, workspaceID, text, src, tgt string) ([]TermHit, error) {
	return nil, errPending
}

func (s *Store) TermList(ctx context.Context, workspaceID string, q TermQuery) ([]Term, error) {
	return nil, errPending
}

func (s *Store) TermDelete(ctx context.Context, workspaceID, id string) error { return errPending }

func (s *Store) ImportTBX(ctx context.Context, workspaceID string, r io.Reader, opt ImportOptions) (ImportResult, error) {
	return ImportResult{}, errPending
}

func (s *Store) ExportTBX(ctx context.Context, workspaceID string, w io.Writer, opt ExportOptions) (int, error) {
	return 0, errPending
}

func (s *Store) ImportTermsCSV(ctx context.Context, workspaceID string, r io.Reader, opt ImportOptions) (ImportResult, error) {
	return ImportResult{}, errPending
}

func ReadXLIFF(r io.Reader) (*Document, error) { return nil, errPending }

func WriteXLIFF(w io.Writer, d *Document) error { return errPending }

func Check(segs []Segment, terms []Term, src, tgt string) []Finding { return nil }

func Split(text, lang string) []Piece { return nil }
