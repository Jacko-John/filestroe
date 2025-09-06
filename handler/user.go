package handler

import (
	"filestore/constant"
	userservice "filestore/service/UserService"
	"filestore/types"
	"filestore/utils"
	"net/http"
)

type User struct{}

var UserHandler = User{}

func (User) Register(w http.ResponseWriter, r *http.Request) {
	var req types.ReqUserRegister
	if err := utils.DecodeJson(r.Body, &req); err != nil {
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "Invalid request"})
		return
	}
	_, code, err := userservice.UserRegister(req.Username, req.Password)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: err.Error()})
		return
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "Register success", Data: types.RespRegister{Username: req.Username}})
}

func (User) Login(w http.ResponseWriter, r *http.Request) {
	var req types.ReqUserLogin
	if err := utils.DecodeJson(r.Body, &req); err != nil {
		respWithJSON(w, types.Message{Code: constant.ErrInvalidParams, Msg: "Invalid request"})
		return
	}
	token, code, err := userservice.UserLogin(req.Username, req.Password)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: "Login failed"})
		return
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "Login success", Data: types.RespLogin{Token: token, Username: req.Username}})
}

func (User) Info(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(constant.CtxUser).(*types.UserClaims)
	if !ok {
		respWithJSON(w, types.Message{Code: constant.ErrInternalError, Msg: "Internal error"})
		return
	}
	info, code, err := userservice.UserInfo(user)
	if err != nil {
		respWithJSON(w, types.Message{Code: code, Msg: "Get user info failed"})
		return
	}
	respWithJSON(w, types.Message{Code: constant.Success, Msg: "Get user info success", Data: info})
}
