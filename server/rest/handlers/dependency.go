package handlers

import (
	"context"

	"github.com/ts-alexandr/dependency-dashboard/dependency"
	"github.com/ts-alexandr/dependency-dashboard/rest"
	"github.com/ts-alexandr/dependency-dashboard/rest/mappers"
)

type DependencyHandler struct {
	prov *dependency.Prov
}

func NewDependencyHandler(prov *dependency.Prov) *DependencyHandler {
	return &DependencyHandler{prov: prov}
}

func (h *DependencyHandler) FindDependencies(ctx context.Context, request rest.FindDependenciesRequestObject) (rest.FindDependenciesResponseObject, error) {
	f, err := mappers.ToDependencyFilter(request)
	if err != nil {
		return rest.FindDependencies400JSONResponse{N400JSONResponse: rest.N400JSONResponse{Error: err.Error()}}, err
	}

	dependencies, count, err := h.prov.Find(ctx, f)
	if err != nil {
		return rest.FindDependencies500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.FindDependencies200JSONResponse(mappers.ToDependenciesREST(dependencies, count)), nil
}
