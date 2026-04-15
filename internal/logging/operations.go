package logging

import (
	"time"

	"github.com/tianchangNorth/curlmgr/internal/model"
	"github.com/tianchangNorth/curlmgr/internal/state"
)

func RecordOperation(store state.Store, action, pkg, version, source, status, message string) {
	_ = store.AppendOperation(model.OperationRecord{
		Action:    action,
		Package:   pkg,
		Version:   version,
		Source:    source,
		Status:    status,
		Message:   message,
		Timestamp: time.Now().UTC(),
	})
}
