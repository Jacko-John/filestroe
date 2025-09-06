package fileservice

import (
	"errors"
	"filestore/constant"
	"filestore/db"
	"filestore/types"
	"filestore/utils"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

func FileDeleteMeta(user *types.UserClaims, fsha1, fname string) (*types.FileMeta, int, error) {
	fMeta, ok := db.UFileGetMeta(user.ID, fsha1, fname)
	if !ok {
		return nil, constant.ErrNotFound, errors.New("db: file not found")
	} else if fMeta.Status == constant.StatusDeleted {
		return nil, constant.ErrForbidden, errors.New("file already deleted")
	}
	if ok := db.UFileDeleteMeta(user.ID, fsha1, fname); !ok {
		return nil, constant.ErrInternalError, errors.New("db: file delete failed")
	}
	return fMeta, 0, nil
}

// GetPagedFileMetas 获取分页的文件元数据
func FileGetPagedMetas(user *types.UserClaims, pageSize int, lastUploadTime string, lastID int64) ([]types.FileMeta, int, error) {
	var lut time.Time
	var err error
	if lastUploadTime == "" {
		lut = time.Now()
	} else {
		lut, err = time.Parse(constant.TimeFormat, lastUploadTime)
		if err != nil {
			fmt.Println("[Error]", err)
			return nil, constant.ErrInvalidParams, errors.New("invalid last upload time")
		}
	}
	if lastID == 0 {
		lastID = constant.MaxInt64
	}
	files, ok := db.UFileGetPagedMetaList(user.ID, utils.ClampInt(pageSize, constant.MinPageSize, constant.MaxPageSize), lut, lastID)
	// fmt.Println("[Debug] page size:", pageSize, "last upload time:", lut.Format(constant.TimeFormat), files)
	if !ok {
		return nil, constant.ErrInternalError, errors.New("db: fail to get file meta list")
	}
	return files, 0, nil
}

func FileDownload(user *types.UserClaims, fsha1, fname string) (io.ReadCloser, *types.FileMeta, int, error) {
	ufMeta, ok := db.UFileGetMeta(user.ID, fsha1, fname)
	if !ok {
		return nil, nil, constant.ErrNotFound, errors.New("db: file not found")
	} else if ufMeta.Status != constant.StatusAvaliable {
		return nil, nil, constant.ErrForbidden, errors.New("file not avaliable")
	}
	fMeta, ok := db.FileGetMeta(fsha1)
	if !ok {
		return nil, nil, constant.ErrNotFound, errors.New("db: file not found")
	}
	file, err := os.Open(fMeta.Location)
	if err != nil {
		fmt.Println("[Error] in open file", err.Error())
		return nil, nil, constant.ErrNotFound, errors.New("file open failed")
	}
	return file, fMeta, 0, nil
}

func FileUpload(user *types.UserClaims, file multipart.File, head *multipart.FileHeader) (*types.FileMeta, int, error) {
	isDone := false
	Location := "files/" + utils.GenerateUUID() + filepath.Ext(head.Filename)
	localFile, err := os.Create(Location)
	if err != nil {
		fmt.Println("[Error] in file creation", err.Error())
		return nil, constant.ErrInternalError, errors.New("file creation failed")
	}
	defer localFile.Close()
	defer func() {
		if !isDone {
			os.Remove(Location)
		}
	}()
	size, err := io.Copy(localFile, file)
	if err != nil {
		fmt.Println("[Error] in file copy", err.Error())
		return nil, constant.ErrUploadFile, errors.New("file copy failed")
	}
	fsha1, err := utils.GetFileSha1(localFile)
	if err != nil {
		fmt.Println("[Error] in file sha1", err.Error())
		return nil, constant.ErrInternalError, errors.New("file sha1 failed")
	}
	if _, ok := db.FileGetID(fsha1); !ok {
		if ok = db.FileInsertMeta(fsha1, head.Filename, Location, size); !ok {
			return nil, constant.ErrInternalError, errors.New("db: file meta insert failed")
		}
	}
	if fMeta, ok := db.UFileGetMeta(user.ID, fsha1, head.Filename); ok {
		if fMeta.Status == constant.StatusDeleted {
			if ok := db.UFileUpdateStatus(fsha1, head.Filename, user.ID, constant.StatusAvaliable); !ok {
				return nil, constant.ErrInternalError, errors.New("db: file status update failed")
			}
		} else {
			return nil, constant.ErrForbidden, errors.New("file already uploaded")
		}
	} else if ok = db.UFileInsert(user.ID, fsha1, user.Name, head.Filename, size); !ok {
		return nil, constant.ErrInternalError, errors.New("db: user file insert failed")
	}
	isDone = true
	return &types.FileMeta{
		Sha1: fsha1,
		Name: head.Filename,
		Size: size,
		// Location: Location,
		UploadAt: time.Now().Format(constant.TimeFormat),
	}, 0, nil
}

func FileFastUpload(user *types.UserClaims, fsha1, fname string) (*types.FileMeta, int, error) {
	fid, ok := db.FileGetID(fsha1)
	if !ok {
		return nil, constant.ErrNotFound, errors.New("file not found, please use normal upload")
	}
	if ufMeta, ok := db.UFileGetMeta(user.ID, fsha1, fname); ok {
		if ufMeta.Status == constant.StatusDeleted {
			if ok := db.UFileUpdateStatus(fsha1, fname, user.ID, constant.StatusAvaliable); !ok {
				return nil, constant.ErrInternalError, errors.New("db: file status update failed")
			}
		} else {
			return nil, constant.ErrForbidden, errors.New("file already uploaded")
		}
		ufMeta.UploadAt = time.Now().Format(constant.TimeFormat)
		ufMeta.Name = fname
		return ufMeta, 0, nil
	} else if fMeta, ok := db.FileGetMetaByID(fid); ok {
		if ok = db.UFileInsert(user.ID, fsha1, user.Name, fname, fMeta.Size); !ok {
			return nil, constant.ErrInternalError, errors.New("db: user file insert failed")
		}
		return &types.FileMeta{
			ID:       0,
			Name:     fname,
			Sha1:     fsha1,
			Size:     fMeta.Size,
			Status:   constant.StatusAvaliable,
			UploadAt: time.Now().Format(constant.TimeFormat),
		}, 0, nil
	}
	return nil, constant.ErrNotFound, errors.New("file not found, please use normal upload")
}

func FileRname(user *types.UserClaims, fsha1, oldName, newName string) (int, error) {
	fMeta, ok := db.UFileGetMeta(user.ID, fsha1, oldName)
	if !ok {
		return constant.ErrNotFound, errors.New("db: file not found")
	} else if fMeta.Status != constant.StatusAvaliable {
		return constant.ErrForbidden, errors.New("file not avaliable")
	}
	if !utils.IsValidFileName(newName) {
		return constant.ErrInvalidName, errors.New("invalid file name")
	}
	if ok := db.UFileUpdateMeta(fsha1, oldName, newName, user.ID); !ok {
		return constant.ErrInternalError, errors.New("db: file meta update failed")
	}
	return 0, nil
}
