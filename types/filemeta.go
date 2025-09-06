package types

type FileMeta struct {
	ID       int64  `json:"id"`
	Sha1     string `json:"sha1"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Status   int8   `json:"status"`
	Location string `json:"location"`
	UploadAt string `json:"upload_at"`
}
