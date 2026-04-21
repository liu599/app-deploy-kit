package setting

import (
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/go-ini/ini"
)

var (
	mu sync.Mutex

	Cfg        *ini.File
	ConfigPath string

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
	OpsSQLiteEnabled        bool
	OpsSQLitePath           string
	OpsSQLiteAutoMigrate    bool
	OpsSQLiteLogRoot        string

	PageSize         int
	JwtSecret        string
	JwtTimeoutMinute int
	AimiSecret       string

	// Elastic Search Address
	EsApi string
)

func init() {
	MustInitDefault()
}

func MustInitDefault() {
	if err := Init(resolveConfigPath("")); err != nil {
		log.Fatalf("Fail to parse 'conf/my.ini': %v", err)
	}
}

func MustInitForLegacy() {
	if err := Init(resolveConfigPath("legacy")); err != nil {
		log.Fatalf("Fail to parse legacy config: %v", err)
	}
}

func MustInitForOps() {
	if err := Init(resolveConfigPath("ops")); err != nil {
		log.Fatalf("Fail to parse ops config: %v", err)
	}
}

func Init(configPath string) error {
	mu.Lock()
	defer mu.Unlock()

	cfg, err := ini.Load(configPath)
	if err != nil {
		return err
	}

	Cfg = cfg
	ConfigPath = configPath

	LoadBase()
	LoadServer()
	LoadApp()
	LoadDataBase()
	LoadOpsSQLite()

	return nil
}

func resolveConfigPath(target string) string {
	candidates := configCandidates(target)

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return filepath.FromSlash("src/conf/my-config.ini")
}

func configCandidates(target string) []string {
	base := []string{
		filepath.FromSlash("src/conf/my-config.ini"),
		filepath.FromSlash("src/conf/config-sample.ini"),
		filepath.FromSlash("../../src/conf/my-config.ini"),
		filepath.FromSlash("../../src/conf/config-sample.ini"),
	}

	var envCandidates []string
	switch target {
	case "legacy":
		envCandidates = append(envCandidates,
			os.Getenv("LEGACY_SERVER_CONFIG"),
			os.Getenv("FILESERVER_CONFIG"),
		)
	case "ops":
		envCandidates = append(envCandidates,
			os.Getenv("OPS_SERVER_CONFIG"),
			os.Getenv("FILESERVER_CONFIG"),
		)
	default:
		envCandidates = append(envCandidates, os.Getenv("FILESERVER_CONFIG"))
	}

	var candidates []string
	for _, candidate := range envCandidates {
		if candidate != "" {
			candidates = append(candidates, candidate)
		}
	}

	return append(candidates, base...)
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

func LoadOpsSQLite() {
	sec, err := Cfg.GetSection("ops_sqlite")
	if err != nil {
		OpsSQLiteEnabled = false
		OpsSQLitePath = filepath.FromSlash("./data/ops.db")
		OpsSQLiteAutoMigrate = true
		OpsSQLiteLogRoot = filepath.FromSlash("./data/task-logs")
		return
	}

	OpsSQLiteEnabled = sec.Key("ENABLE").MustBool(true)
	OpsSQLitePath = sec.Key("PATH").MustString(filepath.FromSlash("./data/ops.db"))
	OpsSQLiteAutoMigrate = sec.Key("AUTO_MIGRATE").MustBool(true)
	OpsSQLiteLogRoot = sec.Key("LOG_ROOT").MustString(filepath.FromSlash("./data/task-logs"))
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
