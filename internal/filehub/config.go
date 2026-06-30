package filehub

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type Config struct {
	ConfigPath     string   `json:"-"`
	Addr           string   `json:"addr"`
	Root           string   `json:"root"`
	User           string   `json:"user"`
	Pass           string   `json:"pass"`
	PassFile       string   `json:"pass_file"`
	NormalUser     string   `json:"normal_user"`
	NormalPass     string   `json:"normal_pass"`
	NormalPassFile string   `json:"normal_pass_file"`
	AnonymousDirs  []string `json:"anonymous_dirs"`
	MaxUpload      string   `json:"max_upload"`
	AllowMkdir     bool     `json:"allow_mkdir"`
}

func DefaultConfig() Config {
	return Config{
		Addr:       ":8080",
		Root:       ".",
		User:       getenv("FILEHUB_USER", ""),
		Pass:       getenv("FILEHUB_PASS", ""),
		NormalUser: getenv("FILEHUB_NORMAL_USER", ""),
		NormalPass: getenv("FILEHUB_NORMAL_PASS", ""),
		MaxUpload:  getenv("FILEHUB_MAX_UPLOAD", "10G"),
		AllowMkdir: true,
	}
}

func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()
	if path == "" {
		return cfg, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

func Run(args []string) error {
	pre := flag.NewFlagSet("filehub-pre", flag.ContinueOnError)
	configPath := pre.String("config", "", "config file path")
	_ = pre.Parse(args)

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet("filehub", flag.ContinueOnError)
	fs.StringVar(configPath, "config", *configPath, "config file path")
	fs.StringVar(&cfg.Addr, "addr", cfg.Addr, "listen address")
	fs.StringVar(&cfg.Root, "root", cfg.Root, "web file root directory")
	fs.StringVar(&cfg.User, "user", cfg.User, "admin username")
	fs.StringVar(&cfg.Pass, "pass", cfg.Pass, "admin password")
	fs.StringVar(&cfg.PassFile, "pass-file", cfg.PassFile, "read admin password from file")
	fs.StringVar(&cfg.NormalUser, "normal-user", cfg.NormalUser, "normal username")
	fs.StringVar(&cfg.NormalPass, "normal-pass", cfg.NormalPass, "normal password")
	fs.StringVar(&cfg.NormalPassFile, "normal-pass-file", cfg.NormalPassFile, "read normal password from file")
	fs.StringVar(&cfg.MaxUpload, "max-upload", cfg.MaxUpload, "max upload size, examples: 512M, 10G")
	fs.BoolVar(&cfg.AllowMkdir, "allow-mkdir", cfg.AllowMkdir, "allow creating directories from web UI")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg.ConfigPath = *configPath
	return RunConfig(cfg)
}
