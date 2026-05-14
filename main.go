// FOTA 固件升级服务器 —— 兼容 Air724UG update.lua 客户端协议。
// 内嵌 Vue3 管理面板，通过 /admin 访问。
//
// 客户端请求格式 (update.lua 自动拼接):
//
//	GET /api/site/firmware_upgrade?project_key=<p>&imei=<i>&firmware_name=<f>&core_version=<c>&dfota=1&version=<v>[&need_oss_url=1]
//	Range: bytes=<offset>-
//
// 服务器响应约定:
//
//	200/206  → 固件二进制
//	302      → 重定向到 OSS
//	200 + {"code":407}  → 无可用更新
//	403 + {"code":403}  → IMEI 无更新权限
//	xxx + {"code":43}   → 固件未就绪 (客户端 30s 后重试)
// 问题排查
// 错误代码 -96 
// 需要生成差分包 https://iot.openluat.com/tool/dfota
package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed all:admin-dist
var adminDist embed.FS

// FirmwareEntry 表示服务器上的一个可用固件版本。
type FirmwareEntry struct {
	ProjectKey   string   `json:"project_key"`
	CoreName     string   `json:"core_name"`
	CoreVersion  int      `json:"core_version"`
	AppVersion   string   `json:"app_version"`
	Filename     string   `json:"filename"`
	AllowedIMEIs []string `json:"allowed_imeis,omitempty"`
	RedirectURL  string   `json:"redirect_url,omitempty"`
}

// Server 持有配置与运行时状态，所有 HTTP handler 挂载于此。
type Server struct {
	Listen         string          `json:"listen"`
	FirmwareDir    string          `json:"firmware_dir"`
	Firmwares      []FirmwareEntry `json:"firmwares"`
	AdminToken     string          `json:"-"`
	ConfigPath     string          `json:"-"`
	FirmwareAbsDir string          `json:"-"`
	mu             sync.RWMutex
}

type errorResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func main() {
	srv := loadServer()
	srv.AdminToken = os.Getenv("ADMIN_TOKEN")
	if srv.AdminToken == "" {
		srv.AdminToken = generateToken()
		log.Printf("ADMIN_TOKEN not set, generated: %s", srv.AdminToken)
	}

	adminSub, err := fs.Sub(adminDist, "admin-dist")
	if err != nil {
		log.Fatalf("failed to open embedded admin panel: %v", err)
	}

	mux := http.NewServeMux()

	// 固件升级协议
	mux.HandleFunc("/api/site/firmware_upgrade", srv.handleFirmwareUpgrade)

	// 管理 API (需要 Bearer token)
	mux.HandleFunc("/api/admin/login", srv.handleAdminLogin)
	mux.HandleFunc("/api/admin/firmwares", srv.authMiddleware(srv.handleAdminFirmwares))
	mux.HandleFunc("/api/admin/upload", srv.authMiddleware(srv.handleAdminUpload))
	mux.HandleFunc("/api/admin/files", srv.authMiddleware(srv.handleAdminFiles))
	mux.HandleFunc("/api/admin/files/", srv.authMiddleware(srv.handleAdminFileDelete))
	mux.HandleFunc("/api/admin/dfota/generate", srv.authMiddleware(srv.handleDfotaGenerate))

	// 管理面板静态文件
	mux.Handle("/admin/", http.StripPrefix("/admin", http.FileServer(http.FS(adminSub))))
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusMovedPermanently)
	})

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	addr := os.Getenv("FOTA_LISTEN")
	if addr == "" {
		addr = srv.Listen
	}
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "admin123"
	}
	log.Printf("FOTA server listening on %s", addr)
	log.Printf("firmware dir: %s", srv.FirmwareAbsDir)
	log.Printf("admin panel: http://localhost%s/admin", addr)
	log.Printf("admin password: %s (env ADMIN_PASSWORD)", adminPassword)
	log.Printf("registered %d firmware entries", len(srv.Firmwares))
	for _, fw := range srv.Firmwares {
		log.Printf("  - %s/%s core>=%d app>=%s → %s",
			fw.ProjectKey, fw.CoreName, fw.CoreVersion, fw.AppVersion, fw.Filename)
	}
	log.Fatal(http.ListenAndServe(addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[HTTP] %s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		mux.ServeHTTP(w, r)
	})))
}

// ========== 配置加载 ==========

func loadServer() *Server {
	srv := &Server{
		Listen:      ":8080",
		FirmwareDir: "firmware",
	}

	cfgPath := resolveConfigPath()
	srv.ConfigPath = cfgPath
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		log.Printf("%s not found, using defaults", cfgPath)
		srv.FirmwareAbsDir = resolveFirmwareDir(filepath.Dir(cfgPath), srv.FirmwareDir)
		return srv
	}
	if err := json.Unmarshal(data, srv); err != nil {
		log.Fatalf("failed to parse %s: %v", cfgPath, err)
	}
	srv.ConfigPath = cfgPath
	if srv.Listen == "" {
		srv.Listen = ":8080"
	}
	if srv.FirmwareDir == "" {
		srv.FirmwareDir = "firmware"
	}
	srv.FirmwareAbsDir = resolveFirmwareDir(filepath.Dir(cfgPath), srv.FirmwareDir)
	return srv
}

func resolveConfigPath() string {
	candidates := []string{
		"firmwares.json",
		filepath.Join("update-server", "firmwares.json"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return candidates[0]
}

func resolveFirmwareDir(configDir string, firmwareDir string) string {
	if filepath.IsAbs(firmwareDir) {
		return firmwareDir
	}
	return filepath.Join(configDir, firmwareDir)
}

func (s *Server) save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	return os.WriteFile(s.ConfigPath, data, 0644)
}

// ========== 固件升级协议 ==========

func (s *Server) handleFirmwareUpgrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
		return
	}

	q := r.URL.Query()
	projectKey := q.Get("project_key")
	imei := normalizeIMEI(q.Get("imei"))
	firmwareName := q.Get("firmware_name")
	coreVerStr := q.Get("core_version")
	appVersion := q.Get("version")
	needOssURL := q.Get("need_oss_url") == "1"

	clientCoreVer := 0
	if coreVerStr != "" {
		var err error
		clientCoreVer, err = strconv.Atoi(coreVerStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, 400, "invalid core_version")
			return
		}
	}

	clientCoreName := extractCoreName(firmwareName, projectKey)
	log.Printf("[REQUEST] project=%s imei=%s fw=%s core_name=%s core_ver=%d app_ver=%s oss=%v",
		projectKey, imei, firmwareName, clientCoreName, clientCoreVer, appVersion, needOssURL)

	entry, result := s.findUpdate(projectKey, imei, clientCoreName, clientCoreVer, appVersion)
	if result == matchForbidden {
		log.Printf("[FORBIDDEN] project=%s imei=%s core=%d app=%s", projectKey, imei, clientCoreVer, appVersion)
		writeError(w, http.StatusForbidden, 403, "imei not allowed")
		return
	}
	if result == matchNone {
		log.Printf("[NO_UPDATE] project=%s imei=%s core=%d app=%s", projectKey, imei, clientCoreVer, appVersion)
		writeError(w, http.StatusOK, 407, "no update available")
		return
	}

	if needOssURL && entry.RedirectURL != "" {
		log.Printf("[REDIRECT] → %s", entry.RedirectURL)
		http.Redirect(w, r, entry.RedirectURL, http.StatusFound)
		return
	}

	fwPath := filepath.Join(s.FirmwareAbsDir, entry.Filename)
	if _, err := os.Stat(fwPath); os.IsNotExist(err) {
		log.Printf("[MISSING] file: %s", fwPath)
		writeError(w, http.StatusOK, 43, "firmware file not found on server")
		return
	}

	log.Printf("[SERVE] %s (range: %q)", entry.Filename, r.Header.Get("Range"))
	http.ServeFile(w, r, fwPath)
}

type matchResult int

const (
	matchNone matchResult = iota
	matchFound
	matchForbidden
)

func (s *Server) findUpdate(projectKey, imei, coreName string, coreVer int, appVer string) (*FirmwareEntry, matchResult) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	blockedByIMEI := false
	for i := range s.Firmwares {
		fw := &s.Firmwares[i]
		if fw.ProjectKey != projectKey {
			continue
		}
		if !strings.EqualFold(fw.CoreName, coreName) {
			continue
		}
		if fw.CoreVersion < coreVer {
			continue
		}
		if fw.CoreVersion == coreVer && !versionGT(fw.AppVersion, appVer) {
			continue
		}
		if !imeiAllowed(imei, fw.AllowedIMEIs) {
			blockedByIMEI = true
			continue
		}
		return fw, matchFound
	}
	if blockedByIMEI {
		return nil, matchForbidden
	}
	return nil, matchNone
}

// ========== 管理 API ==========

func (s *Server) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+s.AdminToken || s.AdminToken == "" {
			log.Printf("[AUTH] rejected %s %s (token mismatch)", r.Method, r.URL.Path)
			writeError(w, http.StatusUnauthorized, 401, "unauthorized")
			return
		}
		next(w, r)
	}
}

type loginRequest struct {
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
		return
	}
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, 400, "invalid body")
		return
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "admin123"
	}
	if req.Password != adminPassword {
		writeError(w, http.StatusUnauthorized, 401, "wrong password")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(loginResponse{Token: s.AdminToken})
}

type firmwaresResponse struct {
	Firmwares []FirmwareEntry `json:"firmwares"`
}

func (s *Server) handleAdminFirmwares(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		defer s.mu.RUnlock()
		writeJSON(w, http.StatusOK, firmwaresResponse{Firmwares: s.Firmwares})

	case http.MethodPost:
		var entry FirmwareEntry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			writeError(w, http.StatusBadRequest, 400, "invalid body")
			return
		}
		if entry.ProjectKey == "" || entry.CoreName == "" || entry.AppVersion == "" || entry.Filename == "" {
			writeError(w, http.StatusBadRequest, 400, "project_key, core_name, app_version, filename are required")
			return
		}
		s.mu.Lock()
		s.Firmwares = append(s.Firmwares, entry)
		s.mu.Unlock()
		if err := s.save(); err != nil {
			writeError(w, http.StatusInternalServerError, 500, "save failed")
			return
		}
		log.Printf("[ADMIN] created firmware: %s/%s v%s core=%d → %s",
			entry.ProjectKey, entry.CoreName, entry.AppVersion, entry.CoreVersion, entry.Filename)
		writeJSON(w, http.StatusOK, map[string]interface{}{"status": "ok", "entry": entry})

	case http.MethodPut:
		var payload struct {
			Old FirmwareEntry `json:"old"`
			New FirmwareEntry `json:"new"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeError(w, http.StatusBadRequest, 400, "invalid body")
			return
		}
		s.mu.Lock()
		found := false
		for i := range s.Firmwares {
			if firmwareEqual(&s.Firmwares[i], &payload.Old) {
				s.Firmwares[i] = payload.New
				found = true
				break
			}
		}
		s.mu.Unlock()
		if !found {
			writeError(w, http.StatusNotFound, 404, "firmware not found")
			return
		}
		if err := s.save(); err != nil {
			writeError(w, http.StatusInternalServerError, 500, "save failed")
			return
		}
		log.Printf("[ADMIN] updated firmware: %s/%s v%s", payload.New.ProjectKey, payload.New.CoreName, payload.New.AppVersion)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})

	case http.MethodDelete:
		var entry FirmwareEntry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			writeError(w, http.StatusBadRequest, 400, "invalid body")
			return
		}
		s.mu.Lock()
		idx := -1
		for i := range s.Firmwares {
			if firmwareEqual(&s.Firmwares[i], &entry) {
				idx = i
				break
			}
		}
		if idx < 0 {
			s.mu.Unlock()
			writeError(w, http.StatusNotFound, 404, "firmware not found")
			return
		}
		removed := s.Firmwares[idx]
		shouldDeleteFile := removed.Filename != ""
		if shouldDeleteFile {
			for i := range s.Firmwares {
				if i != idx && s.Firmwares[i].Filename == removed.Filename {
					shouldDeleteFile = false
					break
				}
			}
		}
		s.Firmwares = append(s.Firmwares[:idx], s.Firmwares[idx+1:]...)
		s.mu.Unlock()
		if err := s.save(); err != nil {
			writeError(w, http.StatusInternalServerError, 500, "save failed")
			return
		}
		deletedFile := ""
		if shouldDeleteFile {
			if strings.Contains(removed.Filename, "/") || strings.Contains(removed.Filename, "\\") || strings.Contains(removed.Filename, "..") {
				log.Printf("[ADMIN] skipped deleting invalid firmware filename: %s", removed.Filename)
			} else {
				fwPath := filepath.Join(s.FirmwareAbsDir, removed.Filename)
				if err := os.Remove(fwPath); err != nil && !os.IsNotExist(err) {
					writeError(w, http.StatusInternalServerError, 500, "delete firmware file failed: "+err.Error())
					return
				}
				deletedFile = removed.Filename
				log.Printf("[ADMIN] deleted firmware file: %s", removed.Filename)
			}
		}
		log.Printf("[ADMIN] deleted firmware: %s/%s v%s", entry.ProjectKey, entry.CoreName, entry.AppVersion)
		resp := map[string]string{"status": "ok"}
		if deletedFile != "" {
			resp["deleted_file"] = deletedFile
		}
		writeJSON(w, http.StatusOK, resp)

	default:
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
	}
}

func firmwareEqual(a, b *FirmwareEntry) bool {
	return a.ProjectKey == b.ProjectKey &&
		strings.EqualFold(a.CoreName, b.CoreName) &&
		a.CoreVersion == b.CoreVersion &&
		a.AppVersion == b.AppVersion
}

type fileInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type filesResponse struct {
	Files []fileInfo `json:"files"`
}

func (s *Server) handleAdminFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
		return
	}
	dirEntries, err := os.ReadDir(s.FirmwareAbsDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, 500, "cannot read firmware dir")
		return
	}
	var files []fileInfo
	for _, de := range dirEntries {
		name := de.Name()
		if de.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		files = append(files, fileInfo{Name: name, Size: info.Size()})
	}
	writeJSON(w, http.StatusOK, filesResponse{Files: files})
}

func (s *Server) handleAdminFileDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/api/admin/files/")
	if name == "" {
		writeError(w, http.StatusBadRequest, 400, "missing filename")
		return
	}
	if strings.Contains(name, "/") || strings.Contains(name, "..") {
		writeError(w, http.StatusBadRequest, 400, "invalid filename")
		return
	}
	fwPath := filepath.Join(s.FirmwareAbsDir, name)
	if err := os.Remove(fwPath); err != nil {
		writeError(w, http.StatusInternalServerError, 500, "delete failed: "+err.Error())
		return
	}
	log.Printf("[ADMIN] deleted file: %s", name)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleAdminUpload(w http.ResponseWriter, r *http.Request) {
	log.Printf("[ADMIN] upload request: method=%s content-length=%d", r.Method, r.ContentLength)
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("[ADMIN] upload parse form error: %v", err)
		writeError(w, http.StatusBadRequest, 400, "file too large or invalid form")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		log.Printf("[ADMIN] upload FormFile error: %v", err)
		writeError(w, http.StatusBadRequest, 400, "missing file")
		return
	}
	defer file.Close()

	if strings.Contains(header.Filename, "/") || strings.Contains(header.Filename, "..") {
		writeError(w, http.StatusBadRequest, 400, "invalid filename")
		return
	}

	log.Printf("[ADMIN] upload file: %s (%d bytes)", header.Filename, header.Size)
	dstPath := filepath.Join(s.FirmwareAbsDir, header.Filename)
	if err := os.MkdirAll(s.FirmwareAbsDir, 0755); err != nil {
		log.Printf("[ADMIN] upload MkdirAll error: %v", err)
		writeError(w, http.StatusInternalServerError, 500, "cannot create firmware dir")
		return
	}
	dst, err := os.Create(dstPath)
	if err != nil {
		log.Printf("[ADMIN] upload Create error: %v", err)
		writeError(w, http.StatusInternalServerError, 500, "cannot create file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		log.Printf("[ADMIN] upload write error: %v", err)
		writeError(w, http.StatusInternalServerError, 500, "write failed")
		return
	}
	log.Printf("[ADMIN] uploaded: %s", header.Filename)

	resp := map[string]interface{}{"status": "ok", "filename": header.Filename}

	// 尝试自动解析文件名创建 FirmwareEntry
	var autoEntry *FirmwareEntry
	if strings.HasSuffix(header.Filename, ".dfota.bin") || strings.HasSuffix(header.Filename, ".bin") {
		entry, err := parseDfotaFilename(header.Filename)
		if err == nil {
			if v := r.FormValue("project_key"); v != "" {
				entry.ProjectKey = v
			}
			autoEntry = entry
		} else {
			log.Printf("[ADMIN] filename auto-parse failed %q: %v", header.Filename, err)
		}
	}

	// 文件名解析失败时，允许通过表单字段手动指定版本信息
	if autoEntry == nil {
		pk := r.FormValue("project_key")
		cn := r.FormValue("core_name")
		cvStr := r.FormValue("core_version")
		av := r.FormValue("app_version")
		if pk != "" && cn != "" && cvStr != "" && av != "" {
			cv, err := strconv.Atoi(cvStr)
			if err == nil {
				autoEntry = &FirmwareEntry{
					ProjectKey:  pk,
					CoreName:    cn,
					CoreVersion: cv,
					AppVersion:  av,
					Filename:    header.Filename,
				}
				log.Printf("[ADMIN] manual entry from form fields: %s/%s v%s core=%d",
					pk, cn, av, cv)
			}
		}
	}

	if autoEntry != nil {
		autoEntry.Filename = header.Filename
		s.mu.Lock()
		s.Firmwares = append(s.Firmwares, *autoEntry)
		s.mu.Unlock()
		if err := s.save(); err != nil {
			log.Printf("[ADMIN] auto-add firmware failed: %v", err)
		} else {
			log.Printf("[ADMIN] added firmware entry: %s/%s v%s core=%d → %s",
				autoEntry.ProjectKey, autoEntry.CoreName, autoEntry.AppVersion, autoEntry.CoreVersion, autoEntry.Filename)
			resp["auto_entry"] = autoEntry
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// ========== 差分包生成 ==========

const dfotaAPIURL = "https://iot.openluat.com/api/site/v2/get_dfota_diff_image"

func (s *Server) handleDfotaGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, 400, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, 400, "file too large or invalid form")
		return
	}

	f1, h1, err := r.FormFile("f1")
	if err != nil {
		writeError(w, http.StatusBadRequest, 400, "missing f1 (old firmware)")
		return
	}
	defer f1.Close()

	f2, h2, err := r.FormFile("f2")
	if err != nil {
		writeError(w, http.StatusBadRequest, 400, "missing f2 (new firmware)")
		return
	}
	defer f2.Close()

	log.Printf("[DFOTA] generating diff: f1=%s (%d bytes), f2=%s (%d bytes)",
		h1.Filename, h1.Size, h2.Filename, h2.Size)

	result, err := s.callDfotaAPI(f1, h1.Filename, f2, h2.Filename)
	if err != nil {
		log.Printf("[DFOTA] generation failed: %v", err)
		writeError(w, http.StatusBadGateway, 502, "dfota generation failed: "+err.Error())
		return
	}

	if err := os.MkdirAll(s.FirmwareAbsDir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, 500, "cannot create firmware dir")
		return
	}
	dstPath := filepath.Join(s.FirmwareAbsDir, result.Filename)
	if err := os.WriteFile(dstPath, result.Data, 0644); err != nil {
		writeError(w, http.StatusInternalServerError, 500, "write failed: "+err.Error())
		return
	}

	log.Printf("[DFOTA] saved: %s (%d bytes)", result.Filename, len(result.Data))

	resp := map[string]interface{}{
		"status":           "ok",
		"filename":         result.Filename,
		"size":             len(result.Data),
		"api_status":       result.APIStatus,
		"api_content_type": result.APIContentType,
	}

	if entry, err := parseDfotaFilename(result.Filename); err == nil {
		if v := r.FormValue("project_key"); v != "" {
			entry.ProjectKey = v
		}
		entry.Filename = result.Filename
		s.mu.Lock()
		s.Firmwares = append(s.Firmwares, *entry)
		s.mu.Unlock()
		if err := s.save(); err != nil {
			log.Printf("[DFOTA] auto-add firmware failed: %v", err)
		} else {
			log.Printf("[DFOTA] added firmware entry: %s/%s v%s core=%d",
				entry.ProjectKey, entry.CoreName, entry.AppVersion, entry.CoreVersion)
			resp["auto_entry"] = entry
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

type dfotaResult struct {
	Filename    string
	Data        []byte
	APIStatus   int
	APIContentType string
}

func (s *Server) callDfotaAPI(f1 io.Reader, name1 string, f2 io.Reader, name2 string) (*dfotaResult, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part1, err := writer.CreateFormFile("f1", name1)
	if err != nil {
		return nil, fmt.Errorf("create form f1: %w", err)
	}
	if _, err := io.Copy(part1, f1); err != nil {
		return nil, fmt.Errorf("copy f1: %w", err)
	}

	part2, err := writer.CreateFormFile("f2", name2)
	if err != nil {
		return nil, fmt.Errorf("create form f2: %w", err)
	}
	if _, err := io.Copy(part2, f2); err != nil {
		return nil, fmt.Errorf("copy f2: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, dfotaAPIURL, &body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Referer", "https://iot.openluat.com/tool/dfota")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	ct := resp.Header.Get("Content-Type")
	log.Printf("[DFOTA] upstream response: status=%d, content-type=%s, body=%d bytes, body=%s", resp.StatusCode, ct, len(respData), string(respData))

	if strings.Contains(ct, "text/html") || strings.Contains(ct, "application/json") {
		var urlResp struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal(respData, &urlResp); err != nil {
			return nil, fmt.Errorf("parse upstream response: %w, body: %s", err, string(respData))
		}
		if urlResp.URL == "" {
			return nil, fmt.Errorf("upstream returned empty url, body: %s", string(respData))
		}

		log.Printf("[DFOTA] downloading from: %s", urlResp.URL)
		binData, binFilename, err := s.downloadDfotaBin(urlResp.URL)
		if err != nil {
			return nil, fmt.Errorf("download dfota bin: %w", err)
		}
		if binFilename == "" {
			binFilename = extractFilenameFromResponse(resp)
		}
		if binFilename == "" {
			parts := strings.Split(strings.TrimRight(urlResp.URL, "/"), "/")
			last := parts[len(parts)-1]
			if idx := strings.Index(last, "?"); idx > 0 {
				last = last[:idx]
			}
			binFilename = last
		}
		return &dfotaResult{Filename: binFilename, Data: binData, APIStatus: resp.StatusCode, APIContentType: ct}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	filename := extractFilenameFromResponse(resp)
	if filename == "" {
		filename = fmt.Sprintf("dfota_final_%d.bin", time.Now().UnixMilli())
	}

	return &dfotaResult{Filename: filename, Data: respData, APIStatus: resp.StatusCode, APIContentType: ct}, nil
}

func (s *Server) downloadDfotaBin(url string) ([]byte, string, error) {
	log.Printf("[DFOTA] downloading bin from: %s", url)
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, "", fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("read download body: %w", err)
	}

	filename := extractFilenameFromResponse(resp)
	if filename == "" {
		parts := strings.Split(strings.TrimRight(url, "/"), "/")
		last := parts[len(parts)-1]
		if idx := strings.Index(last, "?"); idx > 0 {
			last = last[:idx]
		}
		if strings.HasSuffix(last, ".bin") {
			filename = last
		}
	}

	log.Printf("[DFOTA] downloaded: %s (%d bytes)", filename, len(data))
	return data, filename, nil
}

func extractFilenameFromResponse(resp *http.Response) string {
	cd := resp.Header.Get("Content-Disposition")
	if cd == "" {
		return ""
	}
	parts := strings.Split(cd, "filename=")
	if len(parts) < 2 {
		return ""
	}
	name := strings.Trim(parts[1], "\" ")
	name = filepath.Base(name)
	if strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		return ""
	}
	return name
}

// ========== 工具函数 ==========

// parseDfotaFilename 从 Luatools 生成的 dfota.bin 文件名中提取固件元数据。
// 文件名格式: {PROJECT}_{VERSION}_{coreVer}.dfota.bin
// 其中 coreVer 包含 _V{coreVersion}，例如 LuatOS-Air_V4032_RDA8910_BT_TTS_FLOAT
func parseDfotaFilename(filename string) (*FirmwareEntry, error) {
	name := strings.TrimSuffix(filename, ".dfota.bin")

	// 在文件名中定位 _V{digits}
	reCV := regexp.MustCompile(`_V(\d+)`)
	locCV := reCV.FindStringSubmatchIndex(name)
	if locCV == nil {
		return nil, errors.New("filename 中未找到 core version (_V数字)")
	}
	coreVersion, err := strconv.Atoi(name[locCV[2]:locCV[3]])
	if err != nil {
		return nil, errors.New("core version 解析失败")
	}

	// 按 _V{digits} 拆分：前半段包含 PROJECT + VERSION + core 名前缀，
	// 后半段是 core 名后缀
	coreName := name[:locCV[0]] + name[locCV[1]:]

	// 在前半段中定位 dotted 版本号 _X.Y.Z_
	reVer := regexp.MustCompile(`_(\d+\.\d+\.\d+)_`)
	locVer := reVer.FindStringSubmatchIndex(name[:locCV[0]])
	if locVer == nil {
		return nil, errors.New("filename 中未找到应用版本 (X.Y.Z)")
	}

	projectKey := name[:locVer[0]]
	appVersion := name[locVer[2]:locVer[3]]

	// coreName 需要剥离 {PROJECT}_{VERSION}_ 前缀，只保留平台标识
	// 与设备端 extractCoreName 的结果一致
	coreNamePrefix := projectKey + "_" + appVersion + "_"
	finalCoreName := coreName
	if strings.HasPrefix(coreName, coreNamePrefix) {
		finalCoreName = coreName[len(coreNamePrefix):]
	}

	return &FirmwareEntry{
		ProjectKey:  projectKey,
		CoreName:    finalCoreName,
		CoreVersion: coreVersion,
		AppVersion:  appVersion,
		Filename:    filename,
	}, nil
}

func extractCoreName(firmwareName, projectKey string) string {
	// firmware_name 由设备端拼接: {PROJECT}_{coreName1}{coreName2}
	// 其中 coreName1 + coreName2 = rtos.get_version() 去掉 _V{数字} 部分
	// 例: "ANTBMS_REMOTE_LuatOS-Air_RDA8910_BT_TTS_FLOAT"
	//   → 剥离 "ANTBMS_REMOTE_" 前缀 → "LuatOS-Air_RDA8910_BT_TTS_FLOAT"
	prefix := projectKey + "_"
	if strings.HasPrefix(firmwareName, prefix) {
		return firmwareName[len(prefix):]
	}
	return firmwareName
}

func normalizeIMEI(value string) string {
	return strings.TrimSpace(value)
}

func imeiAllowed(imei string, allowedIMEIs []string) bool {
	if len(allowedIMEIs) == 0 {
		return true
	}
	for _, allowed := range allowedIMEIs {
		if normalizeIMEI(allowed) == imei && imei != "" {
			return true
		}
	}
	return false
}

func versionGT(a, b string) bool {
	return compareVersions(a, b) > 0
}

func compareVersions(a, b string) int {
	partsA := strings.Split(a, ".")
	partsB := strings.Split(b, ".")
	n := len(partsA)
	if len(partsB) > n {
		n = len(partsB)
	}
	for i := 0; i < n; i++ {
		va, vb := 0, 0
		if i < len(partsA) {
			va, _ = strconv.Atoi(partsA[i])
		}
		if i < len(partsB) {
			vb, _ = strconv.Atoi(partsB[i])
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

func writeError(w http.ResponseWriter, status int, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if code == 407 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Code: code, Msg: msg})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
