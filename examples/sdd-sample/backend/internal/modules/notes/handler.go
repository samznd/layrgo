package notes

import (
	"context"
	"errors"
	"strings"

	"sample/backend/internal/api"
	"sample/backend/internal/modules/notes/contract"
)

// service is what the handler needs from the business layer.
type service interface {
	Create(ctx context.Context, title, body string) (contract.Note, error)
	Get(ctx context.Context, id int64) (contract.Note, error)
	List(ctx context.Context) ([]contract.Note, error)
}

// Handler implements the notes operations of api.StrictServerInterface.
type Handler struct {
	svc service
}

// NewHandler returns a handler using svc.
func NewHandler(svc service) *Handler {
	return &Handler{svc: svc}
}

// ListNotes handles GET /notes.
func (h *Handler) ListNotes(ctx context.Context, _ api.ListNotesRequestObject) (api.ListNotesResponseObject, error) {
	notes, err := h.svc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make(api.ListNotes200JSONResponse, 0, len(notes))
	for _, n := range notes {
		out = append(out, toAPI(n))
	}
	return out, nil
}

// CreateNote handles POST /notes.
func (h *Handler) CreateNote(ctx context.Context, req api.CreateNoteRequestObject) (api.CreateNoteResponseObject, error) {
	var body string
	if req.Body.Body != nil {
		body = *req.Body.Body
	}
	n, err := h.svc.Create(ctx, req.Body.Title, body)
	if errors.Is(err, contract.ErrInvalid) {
		// The message names the broken rule and holds no internal details.
		msg := strings.TrimPrefix(err.Error(), contract.ErrInvalid.Error()+": ")
		return api.CreateNote400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Message: msg}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.CreateNote201JSONResponse(toAPI(n)), nil
}

// GetNote handles GET /notes/{id}.
func (h *Handler) GetNote(ctx context.Context, req api.GetNoteRequestObject) (api.GetNoteResponseObject, error) {
	n, err := h.svc.Get(ctx, req.Id)
	if errors.Is(err, contract.ErrNotFound) {
		return api.GetNote404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse{Message: "note not found"}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetNote200JSONResponse(toAPI(n)), nil
}

func toAPI(n contract.Note) api.Note {
	return api.Note{Id: n.ID, Title: n.Title, Body: n.Body, CreatedAt: n.CreatedAt}
}
