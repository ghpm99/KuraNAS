package storagepaths

// CheckPathRequest asks whether Path can be used as an area of Kind:
// storage_root, cold_tier or backup_destination.
type CheckPathRequest struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// CheckPathResultDto is the verdict of a path check. Message is already
// translated server-side and names the reason when IsUsable is false.
type CheckPathResultDto struct {
	IsUsable bool   `json:"ok"`
	Message  string `json:"message"`
}
