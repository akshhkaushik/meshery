package handlers

import (
	"encoding/base64"
	"strings"

	"github.com/gofrs/uuid"
)

// isValidMeshSyncResourceID validates that a resource ID is either a valid UUID or
// a valid base64-encoded MeshSync composite identifier. Composite IDs contain
// non-empty cluster ID, kind, API version, and resource name fields; the namespace
// may be empty for a cluster-scoped resource.
func isValidMeshSyncResourceID(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" {
		return false
	}
	if _, err := uuid.FromString(id); err == nil {
		return true
	}

	var decoded string
	if data, err := base64.StdEncoding.DecodeString(id); err == nil && len(data) > 0 {
		decoded = string(data)
	} else if data, err := base64.URLEncoding.DecodeString(id); err == nil && len(data) > 0 {
		decoded = string(data)
	} else if data, err := base64.RawURLEncoding.DecodeString(id); err == nil && len(data) > 0 {
		decoded = string(data)
	}

	if decoded != "" {
		parts := strings.SplitN(decoded, ".", 5)
		if len(parts) == 5 && parts[0] != "" && parts[1] != "" && parts[2] != "" && parts[4] != "" {
			return true
		}
	}
	return false
}
