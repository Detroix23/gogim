package git

import (
	"github.com/detroix23/gogim/internal/logic"
	"github.com/detroix23/gogim/internal/paths"
)

const (
	ActionCheck logic.Bitflag = 1 << iota
	ActionFetch
	ActionPull
)

const (
	ResponseUnknownError logic.Bitflag = 1 << iota
	ResponsePathNotFound
	ResponseNotRepository
	ResponseFetched
	ResponsePulled
	// The manager did update some files.
	ResponseUpdated
)

var Responses []logic.Bitflag = []logic.Bitflag{
	ResponseUnknownError, ResponsePathNotFound, ResponseNotRepository,
	ResponseFetched, ResponsePulled, ResponseUpdated,
}

func ManagerResponseFormater(flag logic.Bitflag) string {
	return logic.Match(flag, map[logic.Bitflag]string{
		ResponsePathNotFound:  "ManageResponsePathNotFound",
		ResponseNotRepository: "ManageResponseNotRepository",
		ResponseFetched:       "ManageResponseFetched",
		ResponsePulled:        "ManageResponsePulled",
		ResponseUpdated:       "ManageResponseUpdated",
	}, "ManageResponseUnknownError")
}

// Gogim's main call on each repository record.
func Manage(path string) logic.Bitflag {
	status := logic.Bitflag(logic.NONE)
	if !paths.PathExists(path) {
		return status | ResponsePathNotFound
	} else if !IsRepository(path) {
		return status | ResponseNotRepository
	}
	if logic.ExtractError(Fetch(path)) != nil {
		return status | ResponseUnknownError
	}
	status |= ResponseFetched
	if logic.ExtractError(Pull(path)) != nil {
		return status | ResponseUnknownError
	}
	status |= ResponsePulled

	return status
}
