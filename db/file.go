package db

import (
	"filestore/constant"
	"filestore/db/mysql"
	"filestore/types"
	"fmt"
	"time"
)

func FileInsertMeta(fsha1, name, addr string, size int64) bool {
	ret, err := mysql.GetDB().Exec(FILE_INSERT_META, fsha1, name, addr, size)
	if err != nil {
		fmt.Println("[Error] FileInsertMeta:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil && raf > 0 {
		return true
	}
	fmt.Println("[Warning] FileInsertMeta: No rows affected")
	return false
}

func FileUpdateMeta(sha1, name, addr string) bool {
	ret, err := mysql.GetDB().Exec(FILE_UPDATE_META, name, addr, sha1, constant.StatusAvaliable)
	if err != nil {
		fmt.Println("[Error] FileUpdateMeta:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil {
		if raf <= 0 {
			fmt.Println("[Warning] FileUpdateMeta: No rows affected")
		}
		return true
	}
	return false
}

func FileGetMeta(fsha1 string) (f *types.FileMeta, b bool) {
	row := mysql.GetDB().QueryRow(FILE_SELECT_META, fsha1, constant.StatusAvaliable)
	f = &types.FileMeta{}
	err := row.Scan(&f.Sha1, &f.Name, &f.Size, &f.Location, &f.UploadAt)
	if err != nil {
		fmt.Println("[Warning] FileGetMeta:", err)
		return f, false
	}
	return f, true
}

func FileGetMetaByID(id int) (f *types.FileMeta, b bool) {
	row := mysql.GetDB().QueryRow(FILE_SELECT_META_BY_ID, id, constant.StatusAvaliable)
	f = &types.FileMeta{}
	err := row.Scan(&f.Sha1, &f.Name, &f.Size, &f.Location, &f.UploadAt)
	if err != nil {
		fmt.Println("[Warning] FileGetMeta:", err)
		return f, false
	}
	return f, true
}

func FileGetID(fsha1 string) (int, bool) {
	row := mysql.GetDB().QueryRow(FILE_SELECT_ID_BY_SHA1, fsha1, constant.StatusAvaliable)
	var id int
	err := row.Scan(&id)
	if err != nil {
		fmt.Println("[Error] FileGetID:", err)
		return 0, false
	}
	return id, true
}

func FileDeleteMeta(sha1 string) bool {
	ret, err := mysql.GetDB().Exec(FILE_FALSE_DELETE_META, constant.StatusDeleted, sha1)
	if err != nil {
		fmt.Println("[Error] FileDeleteMeta:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil {
		if raf <= 0 {
			fmt.Println("[Warning] FileDeleteMeta: No rows affected")
		}
		return true
	}
	return false
}

func FileGetPagedMetaList(limit int, lastUploadTime time.Time) ([]types.FileMeta, bool) {
	rows, err := mysql.GetDB().Query(FILE_SELECT_META_BY_PAGE, constant.StatusAvaliable, lastUploadTime.Format(constant.TimeFormat), limit)
	if err != nil {
		fmt.Println("[Error] FileGetPagedMetaList:", err)
		return nil, false
	}
	defer rows.Close()
	list := make([]types.FileMeta, limit)
	idx := 0
	for rows.Next() {
		err = rows.Scan(&list[idx].Sha1, &list[idx].Name, &list[idx].Size, &list[idx].Location, &list[idx].UploadAt)
		if err != nil {
			fmt.Println("[Error] FileGetPagedMetaList:", err)
			return nil, false
		}
		idx++
	}
	// fmt.Println(list[:idx])
	return list[:idx], true
}
