package handler

import (
	"filestore/utils"
	"net/http"
	"os"
)

type FrontEnd struct {
	indexHtml    []byte
	registerHtml []byte
	loginHtml    []byte
	uploadHtml   []byte
}

var HtmlHandler FrontEnd

func init() {
	var err error
	HtmlHandler.indexHtml, err = os.ReadFile("./static/view/index.html")
	utils.PanicErr(err)
	HtmlHandler.registerHtml, err = os.ReadFile("./static/view/register.html")
	utils.PanicErr(err)
	HtmlHandler.loginHtml, err = os.ReadFile("./static/view/login.html")
	utils.PanicErr(err)
	HtmlHandler.uploadHtml, err = os.ReadFile("./static/view/upload.html")
	utils.PanicErr(err)
}

func (HtmlHandler FrontEnd) GetIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/" {
		w.Write(HtmlHandler.indexHtml)
	} else {
		handleUnmatchURL(w, r)
	}
}

func (HtmlHandler FrontEnd) GetRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/register" {
		w.Write(HtmlHandler.registerHtml)
	} else {
		handleUnmatchURL(w, r)
	}
}

func (HtmlHandler FrontEnd) GetLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/login" {
		w.Write(HtmlHandler.loginHtml)
	} else {
		handleUnmatchURL(w, r)
	}
}

func (HtmlHandler FrontEnd) GetUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/upload" {
		w.Write(HtmlHandler.uploadHtml)
	} else {
		handleUnmatchURL(w, r)
	}
}
