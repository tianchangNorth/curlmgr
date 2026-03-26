package logging

import (
	"time"

	"curlmgr/internal/model"
	"curlmgr/internal/state"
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
