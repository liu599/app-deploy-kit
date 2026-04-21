package utils

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"io/ioutil"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/nfnt/resize"
)

const DEFAULT_MAX_WIDTH float64 = 320
const DEFAULT_MAX_HEIGHT float64 = 240

// 获取指定目录下的所有文件和目录
func GetFilesAndDirs(dirPth string, fileType string) (files []string, dirs []string, err error) {
	dir, err := ioutil.ReadDir(filepath.FromSlash(dirPth))
	if err != nil {
		return nil, nil, err
	}

	// suffix = strings.ToUpper(suffix) //忽略后缀匹配的大小写

	for _, fi := range dir {
		if fi.IsDir() { // 目录, 递归遍历
			dirs = append(dirs, filepath.Join(dirPth, fi.Name()))
			var _, _, _ = GetFilesAndDirs(filepath.Join(dirPth, fi.Name()), fileType) // FIXME: ?
		} else {
			// 过滤指定格式
			if filepath.Ext(strings.ToLower(fi.Name())) == "."+fileType {
				files = append(files, filepath.Join(dirPth, "||"+fi.Name()))
			}
		}
	}

	return files, dirs, nil
}

// 获取指定目录下的所有文件,包含子目录下的文件
func GetAllFiles(dirPth string, fileType string) (files []string, err error) {
	dir, err := ioutil.ReadDir(dirPth)
	if err != nil {
		return nil, err
	}

	// suffix = strings.ToUpper(suffix) //忽略后缀匹配的大小写
	for _, fi := range dir {
		if fi.IsDir() { // 目录, 递归遍历
			// 读取子目录下文件
			sFiles, err := GetAllFiles(filepath.Join(dirPth, fi.Name()), fileType)
			// TODO: 确定是否要在此时退出
			if err != nil {
				return nil, err
			}
			files = append(files, sFiles...)
		} else {
			// 过滤指定格式
			if filepath.Ext(fi.Name()) == "."+fileType {
				files = append(files, filepath.Join(dirPth, "||"+fi.Name()))
			}
		}
	}

	return files, nil
}

func HashFileMd5(filePath string) (string, error) {
	var returnMD5String string
	file, err := os.Open(filePath)
	if err != nil {
		return returnMD5String, err
	}
	defer file.Close()
	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return returnMD5String, err
	}
	hashInBytes := hash.Sum(nil)[:16]
	returnMD5String = hex.EncodeToString(hashInBytes)
	return returnMD5String, nil
}

func calculateRatioFit(srcWidth, srcHeight int) (int, int) {
	ratio := math.Min(DEFAULT_MAX_WIDTH/float64(srcWidth), DEFAULT_MAX_HEIGHT/float64(srcHeight))
	return int(math.Ceil(float64(srcWidth) * ratio)), int(math.Ceil(float64(srcHeight) * ratio))
}

func GenerateThumbnail(phypath, savepath string) (width, height int, err error) {
	file, _ := os.Open(phypath)
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return -1, -1, err
	}

	b := img.Bounds()
	width = b.Max.X
	height = b.Max.Y

	w, h := calculateRatioFit(width, height)

	fmt.Println("width = ", width, " height = ", height)
	// fmt.Println("w = ", w, " h = ", h)

	// 调用resize库进行图片缩放
	m := resize.Resize(uint(w), uint(h), img, resize.Lanczos3)
	// 需要保存的文件
	imgfile, _ := os.Create(savepath)
	defer imgfile.Close()

	// 以PNG格式保存文件
	err = png.Encode(imgfile, m)
	if err != nil {
		return -1, -1, err
	}

	return width, height, nil
}

func SQLEscape(query string) (string, error) {
	return "", nil
}

func Base64Encode(encodeByte []byte) []byte {
	return []byte(base64.StdEncoding.EncodeToString(encodeByte))
}

func Base64Decode(decodeByte []byte) ([]byte, error) {
	return base64.StdEncoding.DecodeString(string(decodeByte))
}

func GenSource(relativepath string, fileid string, sep string, filename string) string {
	return relativepath + fileid + sep + filename
}
