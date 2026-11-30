package tunnel

import "example.com/app/services/internal/db/gen/store"

// RunInfo answers KindRunInfo: the run's row and its thread's.
type RunInfo struct {
	Run    store.Run    `json:"run"`
	Thread store.Thread `json:"thread"`
}
