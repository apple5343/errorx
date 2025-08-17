package errorx

type Code uint32

const (
	OK Code = iota
	Cancelled
	BadRequest
	DeadlineExceeded
	NotFound
	Internal
	Conflict
	Unauthorized
	Forbidden
)
