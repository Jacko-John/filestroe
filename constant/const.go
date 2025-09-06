package constant

const (
	TimeFormat   = "2006-01-02 15:04:05"
	PasswordSalt = "jacko"
	JWTSecret    = "jacko"
)

const MaxInt64 = int64(1<<63 - 1)

type CtxKey int

const (
	CtxUser CtxKey = iota + 1
)
