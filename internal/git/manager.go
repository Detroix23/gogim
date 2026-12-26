package git

import (
	"github.com/detroix23/gogim/internal/logic"
	"github.com/detroix23/gogim/internal/paths"
)

type Action logic.Bitflag

// [logic.Bitflag] type for [Manage] return.
type Response logic.Bitflag

const (
	ActionCheck Action = 1 << iota
	ActionFetch
	ActionPull
)

const (
	ResponseUnknownError Response = 1 << iota
	ResponsePathNotFound
	ResponseNotRepository
	ResponseFetched
	ResponsePulled
	// The manager did update some files.
	ResponseUpdated
)

func ManagerResponseFormater(flag Response) string {
	return logic.Match(flag, map[Response]string{
		ResponsePathNotFound:  "ManageResponsePathNotFound",
		ResponseNotRepository: "ManageResponseNotRepository",
		ResponseFetched:       "ManageResponseFetched",
		ResponsePulled:        "ManageResponsePulled",
		ResponseUpdated:       "ManageResponseUpdated",
	}, "ManageResponseUnknownError")
}

// Gogim's main call on each repository record.
func Manage(path string) Response {
	status := Response(logic.NONE)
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
