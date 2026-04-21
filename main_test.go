package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/liu599/FileServer/src/controller"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/model"
	"gopkg.in/mgo.v2/bson"
)

const filesTableCreationQuery = `
CREATE TABLE IF NOT EXISTS files
(
    fid      INT(11) NOT NULL AUTO_INCREMENT PRIMARY KEY,
    fileId   VARCHAR(50) UNIQUE NOT NULL,
    hashId   VARCHAR(50) UNIQUE NOT NULL,
	fileName   VARCHAR(100) UNIQUE NOT NULL,
	createdAt  INT(64)  NOT NULL,
	modifiedAt INT(64) NOT NULL
) character set = utf8`

func TestMain(m *testing.M) {
	if legacyMySQLTestsEnabled() {
		if err := model.InitMySQL(); err != nil {
			panic(err)
		}
		defer model.CloseMySQL()
	}

	code := m.Run()
	os.Exit(code)
}

// 发送请求
func executeRequest(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.GET("/filelist", controller.FileList)
	r.GET("/nekofile", controller.SpFile)
	r.POST("/fix", controller.Fix)
	r.POST("/add-music", controller.CreateMusicItem)
	r.POST("/aiminfile.handle", controller.PhysicalAddFile)
	r.POST("/tag.filelist", controller.FetchFilesByTag)
	r.POST("/filelist.tag", controller.FetchTagsByFile)
	r.POST("/aiminfile.thumb", controller.GenThumbnailAndImageInfo)
	r.ServeHTTP(rr, req)

	return rr
}

func TestUploadFile(t *testing.T) {
	requireLegacyMySQLTests(t)
	return
	filename := "D:/Project/PictureServer/test/QQ图片20180812010356.jpg"
	filenamex := "QQ图片20180812010011.jpg"
	/*
		application/x-www-form-urlencoded	在发送前编码所有字符（默认）
		multipart/form-data	 不对字符编码。在使用包含文件上传控件的表单时，必须使用该值。
		text/plain	空格转换为 "+" 加号，但不对特殊字符编码。
	*/
	bodyBuf := &bytes.Buffer{}
	bodyWriter := multipart.NewWriter(bodyBuf)
	_ = bodyWriter.WriteField("name", "tokei")
	_ = bodyWriter.WriteField("email", "460512944@qq.com")
	_ = bodyWriter.WriteField("relativePath", "blue/red/")
	// 关键的一步操作
	fileWriter, err := bodyWriter.CreateFormFile("files", filenamex)
	if err != nil {
		fmt.Println("error writing to buffer")
	}

	// 打开文件句柄操作
	fh, err := os.Open(filename)
	if err != nil {
		fmt.Println("error opening file")
	}
	defer fh.Close()

	// iocopy
	_, err = io.Copy(fileWriter, fh)

	contentType := bodyWriter.FormDataContentType()
	_ = bodyWriter.Close()
	req, _ := http.NewRequest("POST", "/upload", bodyBuf)
	// req.Header.Add("Content-Type", "multipart/form-data")
	req.Header.Add("Content-Type", contentType)
	response := executeRequest(req)
	fmt.Println(response.Body)
}

func TestFileList(t *testing.T) {
	requireLegacyMySQLTests(t)
	// req, _ := http.NewRequest("GET", "/filelist", nil)
	// req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	// response := executeRequest(req)
	// fmt.Println(response.Body)
	fmt.Println(1)
}

func TestFileCatch(t *testing.T) {
	requireLegacyMySQLTests(t)
	return
	form := url.Values{}
	// form.Add("FileNo", "1")
	form.Add("FileId", "5bddd247421aa966cb625f42")
	// form.Add("fileName", "DkTFZgzUwAEzg1j.jpg")
	// form.Add("fileHash", "58ea7605cf9598bd562bb47a8b5c716a")
	fmt.Println(strings.NewReader(form.Encode()))
	req, _ := http.NewRequest(http.MethodPost, "/nekofile", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	response := executeRequest(req)
	fmt.Println(response)
}

func TestFileListByType(t *testing.T) {
	requireLegacyMySQLTests(t)
	form := url.Values{}
	form.Add("filetype", "mp3")
	req, _ := http.NewRequest("POST", "/filelist", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	response := executeRequest(req)
	fmt.Println(response.Body)
	fmt.Println(1)
}

func TestFileTagList(t *testing.T) {
	requireLegacyMySQLTests(t)
	form := url.Values{}
	form.Add("tagid", "5e50152d58adfe5f36e095f5")
	form.Add("pagenum", "1")
	form.Add("pagesize", "10")
	req, _ := http.NewRequest("POST", "/tag.filelist", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	response := executeRequest(req)
	fmt.Println(response.Body)
}

func TestTagFileList(t *testing.T) {
	requireLegacyMySQLTests(t)
	form := url.Values{}
	form.Add("fileid", "5e5347c8872c892640c61bbd")
	form.Add("pagenum", "1")
	form.Add("pagesize", "10")
	req, _ := http.NewRequest("POST", "/filelist.tag", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	response := executeRequest(req)
	fmt.Println(response.Body)
}

func TestFileFolderFix(t *testing.T) {
	requireLegacyMySQLTests(t)
	form := url.Values{}
	form.Add("userpath", "D:/BaiduNetdiskDownload/AIC/Aimi")
	form.Add("filetype", "jpg")
	req, _ := http.NewRequest("POST", "/aiminfile.handle", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	response := executeRequest(req)
	fmt.Println(response.Body)
}

func TestCreateThumbnail(t *testing.T) {
	requireLegacyMySQLTests(t)
	form := url.Values{}
	form.Add("userpath", "D:/BaiduNetdiskDownload/AIC/Aimi")
	form.Add("filetype", "jpg")
	req, _ := http.NewRequest("POST", "/aiminfile.thumb", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	response := executeRequest(req)
	fmt.Println(response.Body)
}

func TestCreateMusicFile(t *testing.T) {
	requireLegacyMySQLTests(t)
	return
	musicItem := data.Nekomusic{
		SongId:   bson.NewObjectId().Hex(),
		SongName: "PAJPAKDJFAKL",
		AlbumId:  bson.NewObjectId().Hex(),
		Composer: "BLABLABLA",
		Arranger: "BLA",
		Artist:   "akjdlkafdjklasjf",
		Lrc:      "ajkldsjflkajdsfa",
	}
	jsonValue, _ := json.Marshal(musicItem)
	req, _ := http.NewRequest("POST", "/add-music", bytes.NewBuffer(jsonValue))
	req.Header.Add("Content-Type", "application/json")
	response := executeRequest(req)
	fmt.Println(response.Body)
}

// 检查Response
func checkResponseCode(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Errorf("Expected response code %d. Got %d\n", expected, actual)
	}
}
