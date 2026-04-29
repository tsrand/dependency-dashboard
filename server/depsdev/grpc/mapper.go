package grpc

import (
	"fmt"
	"strings"

	depsdev "deps.dev/api/v3"
)

func toQueryRequest(system string, name string, version string) (*depsdev.QueryRequest, error) {
	grpcSystem, err := toSystem(system)
	if err != nil {
		return nil, fmt.Errorf("failed to convert system: %w", err)
	}

	req := &depsdev.QueryRequest{
		VersionKey: &depsdev.VersionKey{
			Name:    name,
			Version: version,
			System:  grpcSystem,
		},
	}
	return req, nil
}

func toSystem(s string) (depsdev.System, error) {
	val, ok := depsdev.System_value[strings.ToUpper(s)]
	if !ok {
		return depsdev.System_SYSTEM_UNSPECIFIED, fmt.Errorf("unknown system: %s", s)
	}

	return depsdev.System(val), nil
}

func extractProjectKeyID(queryResp *depsdev.QueryResult) string {
	var extID string

	for _, res := range queryResp.GetResults() {
		for _, proj := range res.GetVersion().GetRelatedProjects() {
			if proj.GetProjectKey().GetId() != "" {
				extID = proj.GetProjectKey().GetId()

				break
			}
		}

		if extID == "" {
			break
		}
	}
	return extID
}
