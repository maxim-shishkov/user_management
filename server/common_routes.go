package server

import (
	"context"
	"fmt"
	"net/http"
)

func notFound(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Not found mapping for route: ", r.URL.Path)
}

type Version struct {
	V string
}

func (h *Version) InitRequest(init func(any) error) error {
	return nil
}

func (h *Version) Handle(ctx context.Context) (any, error) {
	return map[string]interface{}{"version": h.V}, nil
}
