package constant

const (
	StatusAvaliable int8 = 0
	StatusDeleted   int8 = 1
	StatusBanned    int8 = 2
)

var statusName = []string{"正常", "已删除", "封禁"}

func GetStatusName(status int8) string {
	return statusName[status]
}

const (
	Success          = 0
	ErrInvalidParams = iota + 10001
	ErrInternalError
	ErrUserExists
	ErrUploadFile
	ErrNotFound
	ErrInvalidName
	ErrConflictName
	ErrRename
	ErrDelete
	ErrForbidden
)
