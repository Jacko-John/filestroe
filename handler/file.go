package handler

import (
	"filestore/constant"
	fileservice "filestore/service/FileService"
	"filestore/types"
	"filestore/utils"
	"fmt"
	"io"
	"net/http"
)

type File struct{}

var FileHandler File

func (File) Upload(w http.ResponseWriter, r *http.Request) {
	file, head, err := r.FormFile("file")
	if err != nil {
		respWithJSON(w, types.Message{Code: constant.ErrUploadFile, Msg: "file not found"})
		fmt.Println(r.URL.Path, "[Error] in file upload", err.Error())
		return
	}
	defer file.Close()
	user := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	fMeta, code, err := fileservice.FileUpload(user, file, head)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
		return
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "upload success", Data: fMeta})
}

func (File) FastUpload(w http.ResponseWriter, r *http.Request) {
	var req types.ReqFileFastUpload
	if err := utils.DecodeJson(r.Body, &req); err != nil {
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "invalid params"})
	}
	user, ok := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	if !ok {
		respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return
	}
	fMeta, code, err := fileservice.FileFastUpload(user, req.Sha1, req.Name)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
		return
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "fast upload success", Data: fMeta})
}
func (File) Download(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	filehash := r.Form.Get("sha1")
	filename := r.Form.Get("name")
	if len(filehash) == 0 || len(filename) == 0 {
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "invalid params"})
		return
	}
	user, ok := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	if !ok {
		respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return
	}
	fileIO, meta, code, err := fileservice.FileDownload(user, filehash, filename)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
		return
	}
	defer fileIO.Close()
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", meta.Size))
	_, err = io.Copy(w, fileIO)
	if err != nil {
		fmt.Println(r.URL.Path, "[Error] in file copy", err.Error())
		return
	}
}

func (File) ListMeta(w http.ResponseWriter, r *http.Request) {
	// 获取分页参数
	var req types.ReqFileListMeta
	if err := utils.DecodeJson(r.Body, &req); err != nil {
		fmt.Printf("%+v\n err:%s", req, err.Error())
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "invalid params"})
		return
	}
	user, ok := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	if !ok {
		respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return
	}
	fileMetas, code, err := fileservice.FileGetPagedMetas(user, req.PageSize, req.LastCreateTime, req.LastID)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
		return
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "get file meta success", Data: fileMetas})
}

// func (f File) GetMeta(w http.ResponseWriter, r *http.Request) {
// 	r.ParseForm()
// 	filehash := r.Form.Get("sha1")
// 	fMeta, ok := filemeta.GetFileMetaDB(filehash)
// 	if !ok {
// 		respWithJSON(w, types.Message{Code: constant.ErrNotFound, Msg: "file not found"})
// 		return
// 	}
// 	respWithJSON(w, types.Message{Code: constant.Success, Msg: "get file meta success", Data: fMeta})
// }

func (File) Rename(w http.ResponseWriter, r *http.Request) {
	var req types.ReqFileRename
	if err := utils.DecodeJson(r.Body, &req); err != nil {
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "invalid params"})
		return
	}
	user, ok := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	if !ok {
		respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return
	}
	if code, err := fileservice.FileRname(user, req.Sha1, req.OldName, req.NewName); err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "rename success"})
}

func (File) Delete(w http.ResponseWriter, r *http.Request) {
	var req types.ReqFileDelete
	if err := utils.DecodeJson(r.Body, &req); err != nil {
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "invalid params"})
		return
	}
	user, ok := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	if !ok {
		respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return
	}
	fMeta, code, err := fileservice.FileDeleteMeta(user, req.Sha1, req.Name)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "delete success", Data: fMeta})
}
