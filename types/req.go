package types

type ReqUserRegister struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ReqUserLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ReqFileListMeta struct {
	PageSize       int    `json:"page_size"`
	LastCreateTime string `json:"last_create_time"`
	LastID         int64  `json:"last_id"`
}

type ReqFileRename struct {
	Sha1    string `json:"sha1"`
	OldName string `json:"old_name"`
	NewName string `json:"new_name"`
}

type ReqFileSha1Name struct {
	Sha1 string `json:"sha1"`
	Name string `json:"name"`
}

type ReqFileDelete ReqFileSha1Name

// type ReqFileDownload ReqFileSha1Name

type ReqFileFastUpload ReqFileSha1Name
