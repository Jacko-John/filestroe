package types

type Message struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

type RespLogin struct {
	Token    string `json:"token"`
	Username string `json:"username"`
}

type RespRegister struct {
	Username string `json:"username"`
}

type RespPagination struct {
	Files    []FileMeta `json:"files"`
	PageSize int        `json:"page_size"`
}
