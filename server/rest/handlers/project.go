package handlers

import (
	"context"

	"github.com/ts-alexandr/dependency-dashboard/project"
	"github.com/ts-alexandr/dependency-dashboard/rest"
	"github.com/ts-alexandr/dependency-dashboard/rest/mappers"
)

type ProjectHandler struct {
	prov *project.Prov
}

func NewProjectHandler(prov *project.Prov) *ProjectHandler {
	return &ProjectHandler{prov: prov}
}

func (h *ProjectHandler) FindProjects(ctx context.Context, request rest.FindProjectsRequestObject) (rest.FindProjectsResponseObject, error) {
	f := mappers.ToProjectFilter(request)

	projects, count, err := h.prov.Find(ctx, f)
	if err != nil {
		return rest.FindProjects500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.FindProjects200JSONResponse(mappers.ToProjectsREST(projects, count)), nil
}

func (h *ProjectHandler) GetProject(ctx context.Context, request rest.GetProjectRequestObject) (rest.GetProjectResponseObject, error) {
	proj, err := h.prov.Get(ctx, request.Id)
	if err != nil {
		return rest.GetProject500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.GetProject200JSONResponse(mappers.ToProjectREST(proj)), nil
}

func (h *ProjectHandler) AddProject(ctx context.Context, request rest.AddProjectRequestObject) (rest.AddProjectResponseObject, error) {
	version, err := mappers.ToProjectCreate(request)
	if err != nil {
		return rest.AddProject400JSONResponse{N400JSONResponse: rest.N400JSONResponse{Error: err.Error()}}, err
	}

	proj, err := h.prov.Add(ctx, version)
	if err != nil {
		return rest.AddProject500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.AddProject200JSONResponse(mappers.ToProjectREST(proj)), nil
}

func (h *ProjectHandler) UpdateProject(ctx context.Context, request rest.UpdateProjectRequestObject) (rest.UpdateProjectResponseObject, error) {
	proj, err := mappers.ToProjectUpdate(request)
	if err != nil {
		return rest.UpdateProject400JSONResponse{N400JSONResponse: rest.N400JSONResponse{Error: err.Error()}}, err
	}

	err = h.prov.Update(ctx, proj)
	if err != nil {
		return rest.UpdateProject500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.UpdateProject200JSONResponse(mappers.ToProjectREST(proj)), nil
}

func (h *ProjectHandler) DeleteProject(ctx context.Context, request rest.DeleteProjectRequestObject) (rest.DeleteProjectResponseObject, error) {
	err := h.prov.Delete(ctx, request.Id)
	if err != nil {
		return rest.DeleteProject500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.DeleteProject200Response{}, nil
}

func (h *ProjectHandler) SyncProject(ctx context.Context, request rest.SyncProjectRequestObject) (rest.SyncProjectResponseObject, error) {
	dep, err := h.prov.Sync(ctx, request.Id)
	if err != nil {
		return rest.SyncProject500JSONResponse{N500JSONResponse: rest.N500JSONResponse{Error: err.Error()}}, err
	}

	return rest.SyncProject200JSONResponse(mappers.ToProjectREST(dep)), nil
}
