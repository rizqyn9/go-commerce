package handler

import (
	"github.com/rizqyn9/go-commerce/internal/api"
)

type Server struct{}

func New() api.StrictServerInterface {
	return &Server{}
}
