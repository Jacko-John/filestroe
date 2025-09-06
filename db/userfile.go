package db

import (
	"filestore/constant"
	"filestore/db/mysql"
	"filestore/types"
	"fmt"
	"time"
)

func UFileInsert(uID int, fsha1, uname, fname string, fsize int64) bool {
	ret, err := mysql.GetDB().Exec(UFILE_INSERT, uID, fsha1, uname, fname, fsize)
	if err != nil {
		fmt.Println("[Error] UFileInsert:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil && raf > 0 {
		return true
	}
	fmt.Println("[Warning] UFileInsert: No rows affected")
	return false
}

func UFileGetPagedMetaList(userID int, limit int, lastUploadTime time.Time, lastID int64) ([]types.FileMeta, bool) {
	rows, err := mysql.GetDB().Query(UFILE_SELECT_META_BY_PAGE, userID, constant.StatusAvaliable, lastUploadTime.Format(constant.TimeFormat), lastID, limit)
	if err != nil {
		fmt.Println("[Error] UFileGetPagedMetaList:", err)
		return nil, false
	}
	defer rows.Close()
	list := make([]types.FileMeta, limit)
	idx := 0
	for rows.Next() {
		err = rows.Scan(&list[idx].ID, &list[idx].Sha1, &list[idx].Name, &list[idx].Size, &list[idx].UploadAt)
		if err != nil {
			fmt.Println("[Error] UFileGetPagedMetaList:", err)
			return nil, false
		}
		idx++
	}
	// fmt.Println(list[:idx])
	return list[:idx], true
}

// func UFileGetStatus(userID int, fsha1 string) (int8, bool) {
// 	var fStatus int8
// 	err := mysql.GetDB().QueryRow(UFILE_SELECT_STATUS_BY_SHA1, fsha1, userID).Scan(&fStatus)
// 	if err != nil {
// 		// fmt.Println("[Error] UFileGetStatus:", err)
// 		return 0, false
// 	}
// 	return fStatus, true
// }

func UFileUpdateStatus(fsha1, fname string, userID int, status int8) bool {
	ret, err := mysql.GetDB().Exec(UFILE_UPDATE_STATUS, status, fsha1, userID, fname)
	if err != nil {
		fmt.Println("[Error] UFileUpdateStatus:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil && raf > 0 {
		return true
	}
	return false
}

func UFileGetMeta(userID int, fsha1, fname string) (*types.FileMeta, bool) {
	fMeta := types.FileMeta{}
	err := mysql.GetDB().QueryRow(UFILE_SELECT_META_BY_TUPLE, fsha1, userID, fname).Scan(&fMeta.ID, &fMeta.Sha1, &fMeta.Name, &fMeta.Size, &fMeta.Status, &fMeta.UploadAt)
	if err != nil {
		fmt.Println("[Error] UFileGetMeta:", err)
		return nil, false
	}
	return &fMeta, true
}

func UFileDeleteMeta(userID int, fsha1, fname string) bool {
	ret, err := mysql.GetDB().Exec(UFILE_FALSE_DELETE_META, constant.StatusDeleted, fsha1, userID, fname)
	if err != nil {
		fmt.Println("[Error] UFileDeleteMeta:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil && raf > 0 {
		return true
	}
	fmt.Println("[Warning] UFileDeleteMeta: No rows affected")
	return false
}

func UFileUpdateMeta(fsha1, oldName, newName string, userID int) bool {
	ret, err := mysql.GetDB().Exec(UFILE_UPDATE_META, newName, fsha1, userID, oldName)
	if err != nil {
		fmt.Println("[Error] UFileUpdateMeta:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil {
		if raf <= 0 {
			fmt.Println("[Warning] UFileUpdateMeta: No rows affected")
		}
		return true
	}
	return false
}
