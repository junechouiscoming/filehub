package filehub

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"go/format"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxPreviewSize = 2 << 20

func (a *app) preview(w http.ResponseWriter, r *http.Request, s session) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rel := cleanRel(r.URL.Query().Get("p"))
	full, err := a.resolveFor(s, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !a.visibleTo(s, rel) {
		http.NotFound(w, r)
		return
	}
	st, err := os.Stat(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if st.IsDir() {
		http.Error(w, "directory preview is not supported", http.StatusUnsupportedMediaType)
		return
	}
	if st.Size() > maxPreviewSize {
		http.Error(w, "file is too large to preview", http.StatusUnsupportedMediaType)
		return
	}
	content, err := os.ReadFile(full)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if isSpreadsheetPreviewName(st.Name()) {
		rows, message, ok := spreadsheetPreview(st.Name(), content)
		if !ok {
			http.Error(w, message, http.StatusUnsupportedMediaType)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(map[string]any{
			"name":     st.Name(),
			"path":     rel,
			"language": "spreadsheet",
			"rows":     rows,
			"data":     base64.StdEncoding.EncodeToString(content),
			"ext":      strings.TrimPrefix(strings.ToLower(filepath.Ext(st.Name())), "."),
			"content":  message,
		}); err != nil {
			log.Printf("preview encode %s: %v", full, err)
		}
		return
	}
	if !utf8.Valid(content) {
		http.Error(w, "binary file preview is not supported", http.StatusUnsupportedMediaType)
		return
	}
	lang, formatted, ok := a.previewContentFor(s, rel, filepath.Base(full), content)
	if !ok {
		http.Error(w, "file type preview is not supported", http.StatusUnsupportedMediaType)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"name":     st.Name(),
		"path":     rel,
		"language": lang,
		"content":  formatted,
	}); err != nil {
		log.Printf("preview encode %s: %v", full, err)
	}
}

func previewContent(name string, content []byte) (string, string, bool) {
	ext := strings.ToLower(filepath.Ext(name))
	text := string(content)
	switch ext {
	case ".json":
		var buf bytes.Buffer
		if err := json.Indent(&buf, content, "", "  "); err == nil {
			return "json", buf.String(), true
		}
		return "json", text, true
	case ".go":
		if formatted, err := format.Source(content); err == nil {
			return "go", string(formatted), true
		}
		return "go", text, true
	case ".sh", ".bash", ".zsh", ".fish":
		return "bash", text, true
	case ".md", ".markdown":
		return "markdown", text, true
	case ".log":
		return "log", text, true
	case ".yaml", ".yml":
		return "yaml", text, true
	case ".py":
		return "python", text, true
	case ".toml":
		return "toml", text, true
	case ".ini", ".conf", ".cfg", ".env":
		return "config", text, true
	case ".txt", ".csv", ".tsv":
		return "text", text, true
	default:
		if isLikelyPlainText(name, content) {
			return "text", text, true
		}
		return "", "", false
	}
}

func (a *app) previewContentFor(s session, rel, name string, content []byte) (string, string, bool) {
	switch a.typeOverride(s, rel) {
	case "bash":
		return "bash", string(content), true
	case "markdown":
		return "markdown", string(content), true
	case "log":
		return "log", string(content), true
	case "json":
		var buf bytes.Buffer
		if err := json.Indent(&buf, content, "", "  "); err == nil {
			return "json", buf.String(), true
		}
		return "json", string(content), true
	case "yaml":
		return "yaml", string(content), true
	case "python":
		return "python", string(content), true
	case "go":
		if formatted, err := format.Source(content); err == nil {
			return "go", string(formatted), true
		}
		return "go", string(content), true
	}
	return previewContent(name, content)
}

func isSpreadsheetPreviewName(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".xlsx" || ext == ".xls"
}

func spreadsheetPreview(name string, content []byte) ([][]string, string, bool) {
	if strings.EqualFold(filepath.Ext(name), ".xls") {
		return [][]string{{"旧版 .xls 暂不支持直接解析，请转换为 .xlsx 后预览。"}}, "legacy xls", true
	}
	rows, err := parseXLSXRows(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return nil, "spreadsheet preview is not supported", false
	}
	return rows, "xlsx", true
}

func parseXLSXRows(r io.ReaderAt, size int64) ([][]string, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[f.Name] = f
	}
	shared := parseXLSXSharedStrings(files["xl/sharedStrings.xml"])
	sheetName := firstXLSXSheet(files)
	if sheetName == "" {
		sheetName = "xl/worksheets/sheet1.xml"
	}
	f := files[sheetName]
	if f == nil {
		return nil, fmt.Errorf("missing worksheet")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	type cellValue struct {
		Text string `xml:",chardata"`
	}
	type inlineString struct {
		Text string `xml:"t"`
	}
	type cell struct {
		Ref          string       `xml:"r,attr"`
		Type         string       `xml:"t,attr"`
		Value        cellValue    `xml:"v"`
		InlineString inlineString `xml:"is"`
	}
	type row struct {
		Cells []cell `xml:"c"`
	}
	type worksheet struct {
		Rows []row `xml:"sheetData>row"`
	}
	var ws worksheet
	if err := xml.NewDecoder(rc).Decode(&ws); err != nil {
		return nil, err
	}
	rows := make([][]string, 0, minInt(len(ws.Rows), 120))
	for _, row := range ws.Rows {
		if len(rows) >= 120 {
			break
		}
		values := make([]string, 0, minInt(len(row.Cells), 40))
		nextCol := 1
		for _, c := range row.Cells {
			if len(values) >= 40 {
				break
			}
			col := xlsxCellColumn(c.Ref)
			for col > nextCol && len(values) < 40 {
				values = append(values, "")
				nextCol++
			}
			values = append(values, xlsxCellText(c.Type, c.Value.Text, c.InlineString.Text, shared))
			nextCol++
		}
		rows = append(rows, values)
	}
	if len(rows) == 0 {
		rows = [][]string{{"空表格"}}
	}
	return rows, nil
}

func parseXLSXSharedStrings(f *zip.File) []string {
	if f == nil {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	type sharedItem struct {
		Texts []string `xml:"t"`
	}
	type sharedStrings struct {
		Items []sharedItem `xml:"si"`
	}
	var ss sharedStrings
	if err := xml.NewDecoder(rc).Decode(&ss); err != nil {
		return nil
	}
	out := make([]string, 0, len(ss.Items))
	for _, item := range ss.Items {
		out = append(out, strings.Join(item.Texts, ""))
	}
	return out
}

func firstXLSXSheet(files map[string]*zip.File) string {
	type rel struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
	}
	type rels struct {
		Rels []rel `xml:"Relationship"`
	}
	f := files["xl/_rels/workbook.xml.rels"]
	if f == nil {
		return ""
	}
	rc, err := f.Open()
	if err != nil {
		return ""
	}
	defer rc.Close()
	var rs rels
	if err := xml.NewDecoder(rc).Decode(&rs); err != nil {
		return ""
	}
	for _, rel := range rs.Rels {
		if strings.Contains(rel.Target, "worksheets/") {
			target := strings.TrimPrefix(rel.Target, "/")
			if !strings.HasPrefix(target, "xl/") {
				target = "xl/" + target
			}
			return path.Clean(target)
		}
	}
	return ""
}

func xlsxCellText(cellType, rawValue, inlineText string, shared []string) string {
	value := strings.TrimSpace(rawValue)
	switch cellType {
	case "s":
		idx, err := strconv.Atoi(value)
		if err == nil && idx >= 0 && idx < len(shared) {
			return shared[idx]
		}
	case "inlineStr":
		return inlineText
	case "b":
		if value == "1" {
			return "TRUE"
		}
		if value == "0" {
			return "FALSE"
		}
	}
	return value
}

func xlsxCellColumn(ref string) int {
	col := 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		col = col*26 + int(r-'A'+1)
	}
	if col == 0 {
		return 1
	}
	return col
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func isLikelyPlainText(name string, content []byte) bool {
	if strings.Contains(filepath.Base(name), ".") {
		return false
	}
	for _, b := range content {
		if b == 0 {
			return false
		}
	}
	return true
}
