package git

import "github.com/detroix23/gogim/internal/paths"

// Bitflags type for [Manage] return.
type ManageResponse uint

const (
	ManageResponseUnknownError ManageResponse = 1 << iota
	ManageResponsePathNotFound
	ManageResponseNotRepository
	ManageResponseFetched
	ManageResponsePulled
	// The manager did update some files.
	ManageResponseUpdated
)

// Gogim's main call on each repository record.
func Manage(path string) ManageResponse {
	if !paths.PathExists(path) {
		return ManageResponsePathNotFound
	} else if !IsRepository(path) {
		return ManageResponseNotRepository
	}
	return ManageResponseUnknownError
}
