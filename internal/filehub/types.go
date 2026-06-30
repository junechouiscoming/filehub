package filehub

import (
	"os"
	"sync"
)

type app struct {
	addr         string
	root         string
	user         string
	pass         string
	normalUser   string
	normalPass   string
	guestDirs    []string
	configPath   string
	configMu     sync.Mutex
	cookieKey    []byte
	maxUpload    int64
	maxUploadRaw string
	allowMkdir   bool
	metaPath     string
	newMu        sync.Mutex
	newFiles     map[string]timeMarker
	typeMu       sync.Mutex
	typeKinds    map[string]string
	hidden       map[string]bool
}

type session struct {
	username string
	root     string
	role     string
}

type entry struct {
	Name          string
	Rel           string
	DownloadToken string
	IsDir         bool
	Mode          os.FileMode
	Kind          string
	Label         string
	Size          int64
	ModTime       string
	ModUnix       int64
	IsNew         bool
	Hidden        bool
}

type timeMarker struct{}

type pageData struct {
	Title      string
	Rel        string
	Parent     string
	Username   string
	Guest      bool
	Admin      bool
	Search     string
	Sort       string
	Dir        string
	Page       int
	PageSize   int
	Total      int
	TotalPages int
	HasPrev    bool
	HasNext    bool
	PrevPage   int
	NextPage   int
	Entries    []entry
	Crumbs     []crumb
	MaxUpload  string
	AllowMkdir bool
}

type adminData struct {
	Username      string
	ConfigPath    string
	ConfigLocked  bool
	Addr          string
	Root          string
	AdminUser     string
	NormalUser    string
	AnonymousDirs string
	MaxUpload     string
	AllowMkdir    bool
	Hidden        []string
	Types         []typeMeta
	Message       string
	Error         string
}

type typeMeta struct {
	Path  string
	Kind  string
	Label string
}

type crumb struct {
	Name string
	Rel  string
}
