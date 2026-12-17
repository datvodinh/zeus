package side

import "net/http"

// AppRoutes is the HTTP the project side answers for a signed-in app, by pattern. What a pattern names in its path
// ({project}, {id} for a thread) says whose records the request is about.
func (s *Side) AppRoutes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /v1/threads/{id}/cover":             s.Covers.Serve,
		"GET /v1/threads/{id}/steps/{index}":     s.Steps.Shot,
		"POST /v1/files/{project}/upload":        s.Files.Upload,
		"GET /v1/files/{project}/raw":            s.Files.Download,
		"GET /v1/files/{project}/thumb":          s.Files.Thumb,
		"GET /v1/artifacts/{project}/{name}/raw": s.Artifacts.Raw,
	}
}

// MachineRoutes is the HTTP the project side answers for one of your computers, about a run it has ({run}).
func (s *Side) MachineRoutes() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"PUT /v1/checkpoints/{run}":         s.Checkpoints.Put,
		"GET /v1/checkpoints/{run}":         s.Checkpoints.Get,
		"GET /v1/files/{run}":               s.Files.RunList,
		"GET /v1/files/{run}/raw":           s.Files.RunGet,
		"PUT /v1/files/{run}/raw":           s.Files.RunPut,
		"DELETE /v1/files/{run}/raw":        s.Files.RunDelete,
		"PUT /v1/artifacts/{run}":           s.Artifacts.RunPublish,
		"GET /v1/artifacts/{run}":           s.Artifacts.RunList,
		"GET /v1/artifacts/{run}/files":     s.Artifacts.RunGet,
		"GET /v1/artifacts/{run}/comments":  s.Artifacts.RunComments,
		"POST /v1/artifacts/{run}/comments": s.Artifacts.RunReply,
		"GET /v1/artifacts/{run}/rows":      s.Artifacts.RunRows,
		"POST /v1/artifacts/{run}/rows":     s.Artifacts.RunRowsSet,
		"POST /v1/files/{run}/staged":       s.Files.RunStaged,
	}
}
