package handler

import (
	"context"

	"github.com/rizqyn9/go-commerce/internal/api"
)

func (s *Server) GetHealth(
	ctx context.Context,
	req api.GetHealthRequestObject,
) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{
		Status: "OK",
	}, nil
}
