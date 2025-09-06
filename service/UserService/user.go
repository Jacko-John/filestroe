package userservice

import (
	"errors"
	"filestore/constant"
	"filestore/db"
	"filestore/middleware"
	"filestore/types"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func UserRegister(Username, Password string) (string, int, error) {
	// fmt.Println("[Info] register", Username, Password)
	lu, lp := len(Username), len(Password)
	if lu < 5 || lu > 32 || lp < 8 || lp > 64 {
		return "", constant.ErrInvalidParams, errors.New("invalid username or password")
	}
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(Password+constant.PasswordSalt), bcrypt.DefaultCost)
	if err != nil {
		return "", constant.ErrInternalError, errors.New("internal error")
	}
	ok := db.UserRegister(Username, string(hashPassword))
	if !ok {
		return "", constant.ErrUserExists, errors.New("db: user already exists")
	}
	return Username, 0, nil
}

func UserLogin(Username, Password string) (string, int, error) {
	lu, lp := len(Username), len(Password)
	if lu < 5 || lu > 32 || lp < 8 || lp > 64 {
		// respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "Invalid username or password"})
		return "", constant.ErrInvalidParams, errors.New("invalid username or password")
	}
	hashedPassword, userID := db.UserGetPassword(Username)
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(Password+constant.PasswordSalt)); err != nil {
		// respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "Invalid username or password"})
		return "", constant.ErrInvalidParams, errors.New("invalid username or password")
	}
	token, err := middleware.GenerateToken(Username, userID)
	if err != nil {
		// respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return "", constant.ErrInternalError, errors.New("internal error")
	}
	fmt.Println("[Info] user", Username, userID, "login success")
	return token, 0, nil
}

func UserInfo(user *types.UserClaims) (*types.UserInfo, int, error) {
	info := db.UserGetInfo(user.ID)
	if info == nil {
		return nil, constant.ErrInvalidParams, errors.New("invalid user id")
	}
	return info, 0, nil
}
