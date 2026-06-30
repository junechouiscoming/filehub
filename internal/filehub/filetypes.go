package filehub

import (
	"os"
	"path/filepath"
	"strings"
)

func fileKind(name string, isDir bool, mode os.FileMode) string {
	if isDir {
		return "dir"
	}
	if mode&0111 != 0 {
		return "exec"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".sh", ".bash", ".zsh", ".fish":
		return "bash"
	case ".md", ".markdown":
		return "markdown"
	case ".log":
		return "log"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".py":
		return "python"
	case ".go":
		return "go"
	case ".zip", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar":
		return "archive"
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".heic":
		return "image"
	case ".xlsx", ".xls", ".csv", ".tsv":
		return "sheet"
	case ".pdf", ".doc", ".docx", ".ppt", ".pptx", ".txt":
		return "doc"
	default:
		return "file"
	}
}

func fileLabel(name string, isDir bool, mode os.FileMode) string {
	return fileLabelForKind(fileKind(name, isDir, mode))
}

func fileLabelForKind(kind string) string {
	switch kind {
	case "dir":
		return "目录"
	case "exec":
		return "可执行"
	case "bash":
		return "Bash"
	case "markdown":
		return "Markdown"
	case "log":
		return "日志"
	case "json":
		return "JSON"
	case "yaml":
		return "YAML"
	case "python":
		return "Python"
	case "go":
		return "Go"
	case "archive":
		return "压缩包"
	case "image":
		return "图片"
	case "sheet":
		return "表格"
	case "doc":
		return "文档"
	default:
		return "文件"
	}
}

func validFileKind(kind string) bool {
	switch kind {
	case "dir", "file", "exec", "archive", "image", "sheet", "doc", "bash", "markdown", "log", "json", "yaml", "python", "go":
		return true
	default:
		return false
	}
}

func entryFromInfo(rel string, info os.FileInfo) entry {
	name := filepath.Base(rel)
	if rel == "" {
		name = info.Name()
	}
	return entry{
		Name:    name,
		Rel:     rel,
		IsDir:   info.IsDir(),
		Mode:    info.Mode(),
		Kind:    fileKind(name, info.IsDir(), info.Mode()),
		Label:   fileLabel(name, info.IsDir(), info.Mode()),
		Size:    info.Size(),
		ModTime: info.ModTime().Format("2006-01-02 15:04:05"),
		ModUnix: info.ModTime().Unix(),
	}
}
