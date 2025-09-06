package db

import (
	"filestore/constant"
	"filestore/db/mysql"
	"filestore/types"
	"fmt"
)

func UserRegister(username, password string) bool {
	var dbID int
	err := mysql.GetDB().QueryRow(USER_SELECT_ID_BY_NAME, username).Scan(&dbID)
	if err == nil {
		fmt.Println("[Error] UserRegister: User already exists")
		return false
	}
	ret, err := mysql.GetDB().Exec(USER_INSERT_NAME_PASSWORD, username, password)
	if err != nil {
		fmt.Println("[Error] UserRegister:", err)
		return false
	}
	if raf, err := ret.RowsAffected(); err == nil && raf > 0 {
		return true
	}
	return false
}

func UserGetPassword(username string) (string, int) {
	var dbPassword string
	var dbID int
	err := mysql.GetDB().QueryRow(USER_SELECT_ID_PASSWORD_BY_NAME, username).Scan(&dbID, &dbPassword)
	if err != nil {
		fmt.Println("[Error] UserGetPassword:", err)
		return "", 0
	}
	return dbPassword, dbID
}

func UserGetInfo(userID int) *types.UserInfo {
	var dbName, dbEmail, dbPhone, dbSignUpAt, dbLastActiveAt string
	var dbStatus int8
	err := mysql.GetDB().QueryRow(USER_SELECT_ALL_BY_ID, userID).Scan(&dbName, &dbEmail, &dbPhone, &dbSignUpAt, &dbLastActiveAt, &dbStatus)
	if err != nil {
		fmt.Println("[Error] UserGetInfo:", err, userID)
		return nil
	}
	return &types.UserInfo{
		Name:         dbName,
		Email:        dbEmail,
		Phone:        dbPhone,
		SignUpAt:     dbSignUpAt,
		LastActiveAt: dbLastActiveAt,
		Status:       constant.GetStatusName(dbStatus),
	}
}
