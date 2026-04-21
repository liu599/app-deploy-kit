package setting

import (
	"log"
	"os"
	"path/filepath"

	"github.com/go-ini/ini"
)

var (
	Cfg *ini.File

	RunMode string

	HTTPPort    string
	OpsHTTPPort string
	// ReadTimeout time.Duration

	Source                  string
	FileRoot                string
	MaxIdle                 int
	MaxOpen                 int
	DBType                  string
	DBName                  string
	DBUser                  string
	DBPassword              string
	DBHost                  string
	DBConnMaxLifetimeMinute int
	DBConnMaxIdleTimeMinute int
	ALLOWTYPE               string

	PageSize         int
	JwtSecret        string
	JwtTimeoutMinute int
	AimiSecret       string

	// Elastic Search Address
	EsApi string
)

func init() {
	var err error
	Cfg, err = ini.Load(resolveConfigPath())
	if err != nil {
		log.Fatalf("Fail to parse 'conf/my.ini': %v", err)
	}

	LoadBase()
	LoadServer()
	LoadApp()
	LoadDataBase()
}

func resolveConfigPath() string {
	candidates := []string{
		filepath.FromSlash("src/conf/my-config.ini"),
		filepath.FromSlash("src/conf/config-sample.ini"),
		filepath.FromSlash("../../src/conf/my-config.ini"),
		filepath.FromSlash("../../src/conf/config-sample.ini"),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return filepath.FromSlash("src/conf/my-config.ini")
}

func LoadBase() {
	RunMode = Cfg.Section("").Key("RUN_MODE").MustString("debug")
}

func LoadServer() {
	sec, err := Cfg.GetSection("server")
	if err != nil {
		log.Fatalf("Fail to get section 'server': %v", err)
	}

	RunMode = Cfg.Section("").Key("RUN_MODE").MustString("debug")

	HTTPPort = sec.Key("HTTP_PORT").MustString(":17699")
	OpsHTTPPort = sec.Key("OPS_HTTP_PORT").MustString(":17700")

	ALLOWTYPE = sec.Key("Allowtypes").MustString("(mp3|m4v|flac)")
}

func LoadDataBase() {
	sec, err := Cfg.GetSection("database")
	if err != nil {
		log.Fatalf("Fail to get section 'server': %v", err)
	}
	Source = sec.Key("SOURCE").MustString("root:root@tcp(127.0.0.1:3306)/shana?charset=utf8")
	FileRoot = sec.Key("FILEROOT").MustString("/home/wwwroot/shana/data/")
	MaxIdle = sec.Key("MAX_IDLE").MustInt(2)
	MaxOpen = sec.Key("MAX_OPEN").MustInt(5)
	DBType = sec.Key("TYPE").MustString("mysql")
	DBName = sec.Key("NAME").MustString("shana")
	DBUser = sec.Key("USER").MustString("root")
	DBPassword = sec.Key("PASSWORD").MustString("root")
	DBHost = sec.Key("HOST").MustString("127.0.0.1:3306")
	DBConnMaxLifetimeMinute = sec.Key("CONN_MAX_LIFETIME_MINUTE").MustInt(30)
	DBConnMaxIdleTimeMinute = sec.Key("CONN_MAX_IDLE_TIME_MINUTE").MustInt(10)
}

func LoadApp() {
	sec, err := Cfg.GetSection("app")
	if err != nil {
		log.Fatalf("Fail to get section 'app': %v", err)
	}

	JwtSecret = sec.Key("JWT_SECRET").MustString("!@)*#)!@U#@*!@!)")
	JwtTimeoutMinute = sec.Key("JwtTimeoutMinute").MustInt(30)
	AimiSecret = sec.Key("AIMIN_SECRET").MustString("!@)*#)!@U#@*!@!)")
	// PageSize = sec.Key("PAGE_SIZE").MustInt(10)
}
