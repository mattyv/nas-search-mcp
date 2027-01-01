package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/app"
	"github.com/mattyv/nas-search-mcp/internal/oauth"
	"github.com/mattyv/nas-search-mcp/internal/photos"
	"github.com/mattyv/nas-search-mcp/internal/store"
	"github.com/mattyv/nas-search-mcp/internal/upgrade"
	"github.com/mattyv/nas-search-mcp/internal/uploadwriter"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
func enabled(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return strings.EqualFold(value, "true")
}

type SearchInput struct {
	Query  string `json:"query"`
	Prefix string `json:"prefix,omitempty"`
	Photos bool   `json:"photos,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
type FindInput struct {
	Query  string `json:"query"`
	Prefix string `json:"prefix,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
type FolderInput struct {
	Path  string `json:"path,omitempty"`
	Limit int    `json:"limit,omitempty"`
}
type BrowseInput struct {
	Prefix string `json:"prefix,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
type ReadInput struct {
	Path     string `json:"path"`
	MaxBytes int    `json:"max_bytes,omitempty"`
}
type DocumentInput struct {
	ForceOCR bool   `json:"force_ocr,omitempty"`
	Path     string `json:"path"`
	Offset   int64  `json:"offset,omitempty"`
	MaxChars int    `json:"max_chars,omitempty"`
}
type FetchInput struct {
	Path            string `json:"path"`
	Offset          int64  `json:"offset,omitempty"`
	MaxBytes        int    `json:"max_bytes,omitempty"`
	ExpectedVersion string `json:"expected_version,omitempty"`
}
type LinkInput struct {
	Path string `json:"path"`
}
type PhotosPeopleInput struct {
	Query  string `json:"query,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
type PhotosPersonInput struct {
	PersonID int64 `json:"person_id"`
	Offset   int   `json:"offset,omitempty"`
	Limit    int   `json:"limit,omitempty"`
}
type BrowseOutput struct {
	Files []store.File `json:"files"`
}
type ReadOutput struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "hash-password" {
		hash, err := passwordHash(os.Stdin)
		if err != nil {
			log.Fatal("password must contain 12 to 72 bytes")
		}
		// Setup captures this output directly into the private environment file.
		os.Stdout.Write(hash)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "revoke-oauth" {
		if err := oauth.RevokeAll(env("NAS_OAUTH_DB", env("NAS_DATA", "/data")+"/oauth.sqlite3")); err != nil {
			log.Fatal("OAuth revocation failed")
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "reset-passkeys" {
		if err := oauth.ResetPasskeys(env("NAS_OAUTH_DB", env("NAS_DATA", "/data")+"/oauth.sqlite3")); err != nil {
			log.Fatal("passkey reset failed")
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "passkey-invite" {
		code, err := oauth.CreatePasskeyInvite(env("NAS_OAUTH_DB", env("NAS_DATA", "/data")+"/oauth.sqlite3"), 15)
		if err != nil {
			log.Fatal("passkey invite failed")
		}
		fmt.Printf("Invite code: %s\nIt works once, for 15 minutes, and replaces any earlier invite.\nOn the new device, open %s/passkeys, sign in with your password,\nchoose \"New device without a passkey?\", enter the code, then register the passkey.\n", code, os.Getenv("NAS_OAUTH_ISSUER"))
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "memory-service" {
		if err := runMemoryService(); err != nil {
			log.Fatalf("memory service unavailable: %v", err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "memory-backup" {
		path, err := runMemoryBackup()
		if err != nil {
			log.Fatalf("memory backup failed: %v", err)
		}
		fmt.Println(path)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "memory-health" {
		if err := memoryHealth(); err != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "upload-writer" {
		if err := uploadwriter.Run(env("NAS_UPLOAD_WRITER_SOCKET", "/ipc/upload.sock"), env("NAS_ROOT", "/write"), folderList(os.Getenv("NAS_ALLOWED_FOLDERS")), folderList(os.Getenv("NAS_DENIED_FOLDERS"))); err != nil {
			log.Fatal("upload writer unavailable")
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "upload-writer-health" {
		if err := (uploadwriter.Client{Socket: env("NAS_UPLOAD_WRITER_SOCKET", "/ipc/upload.sock")}).Ping(context.Background()); err != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "health" {
		c := http.Client{Timeout: 3 * time.Second}
		r, err := c.Get("http://127.0.0.1:8080/healthz")
		if err != nil {
			os.Exit(1)
		}
		r.Body.Close()
		if r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	stdio := len(os.Args) > 1 && os.Args[1] == "--stdio"
	if enabled("NAS_UPLOAD_ENABLED", false) && (stdio || os.Getenv("NAS_OAUTH_ISSUER") == "") {
		log.Fatal("document uploads require the OAuth listener")
	}
	token := os.Getenv("NAS_TOKEN")
	if !stdio && len(token) < 24 {
		log.Fatal("NAS_TOKEN must contain at least 24 characters")
	}
	if _, err := configuredPhotos(); err != nil {
		log.Fatal("Synology Photos configuration invalid; set NAS_SYNOLOGY_PHOTOS_SOCKET to an absolute Unix socket path")
	}
	if _, err := configuredVacuum(); err != nil {
		log.Fatal("robot vacuum configuration invalid; NAS_VACUUM_SOCKET must be an absolute Unix socket path")
	}
	a, err := app.New(env("NAS_ROOT", "/files"), env("NAS_DATA", "/data"), env("NAS_PYTHON", "python3"), env("NAS_WORKER", "/app/worker/worker.py"), os.Getenv("NAS_VEC_EXTENSION"), enabled("NAS_SEMANTIC", true), enabled("NAS_PHOTOS", false))
	if err != nil {
		log.Fatal(err)
	}
	defer a.Close()
	if err = a.ConfigureAccess(folderList(os.Getenv("NAS_ALLOWED_FOLDERS")), folderList(os.Getenv("NAS_DENIED_FOLDERS"))); err != nil {
		log.Fatal("invalid folder access configuration")
	}
	fileDelay, err := parseScanFileDelay(env("NAS_SCAN_FILE_DELAY_SECONDS", "0"))
	if err != nil {
		log.Fatal("NAS_SCAN_FILE_DELAY_SECONDS must be a nonnegative integer that fits in a duration")
	}
	a.SetScanFileDelay(fileDelay)
	if !stdio {
		if err = configureLinks(a); err != nil {
			log.Fatal("invalid download link configuration: set NAS_DOWNLOAD_URL to an http(s) origin and NAS_DOWNLOAD_LINK_MINUTES to 1-60")
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	stopClockVacuum, err := serveClockVacuum(stdio)
	if err != nil {
		log.Fatalf("clock vacuum connection failed: %v", err)
	}
	defer stopClockVacuum()
	notifier, err := configuredVacuumNotifier()
	if err != nil {
		log.Fatalf("vacuum notifications invalid: %v", err)
	}
	if notifier != nil {
		go notifier.Run(ctx, 30*time.Second, log.Printf)
	}
	mem, err := configuredMemory()
	if err != nil {
		log.Fatalf("memory configuration invalid: %v", err)
	}
	var approval *upgradeApproval
	var hunchDelete *hunchApproval
	var publicServer *http.Server
	if issuer := os.Getenv("NAS_OAUTH_ISSUER"); issuer != "" && !stdio {
		plannerSocket := os.Getenv("NAS_CLOCK_PLANNER_SOCKET")
		auth, authErr := oauth.New(oauth.Config{ClockPlanner: plannerSocket != "", ServiceUpgrades: os.Getenv("NAS_UPGRADE_DIR") != "", Issuer: issuer, DatabasePath: env("NAS_OAUTH_DB", a.Data+"/oauth.sqlite3"), PasswordHash: os.Getenv("NAS_OAUTH_PASSWORD_HASH"), ClientID: os.Getenv("NAS_OAUTH_CLIENT_ID"), ClientSecretHash: os.Getenv("NAS_OAUTH_CLIENT_SECRET_HASH"), RedirectURIs: folderList(os.Getenv("NAS_OAUTH_LOCAL_REDIRECTS")), ChatGPTRedirectURI: os.Getenv("NAS_OAUTH_CHATGPT_REDIRECT"), PasskeyMode: passkeyMode(issuer)})
		if authErr != nil {
			log.Fatal("OAuth configuration invalid; refusing to start")
		}
		defer auth.Close()
		if directory := os.Getenv("NAS_UPGRADE_DIR"); directory != "" {
			approval = newUpgradeApproval(issuer, directory)
		}
		var uploads *uploadPage
		readTimeout := 15 * time.Second
		if enabled("NAS_UPLOAD_ENABLED", false) {
			indexedDestinations := enabled("NAS_UPLOAD_INDEXED_DESTINATIONS", false)
			if indexedDestinations {
				uploads = newIndexedUploadPage(issuer, &uploadwriter.Client{Socket: env("NAS_UPLOAD_WRITER_SOCKET", "/data/upload-ipc/upload.sock")}, a.ValidateUploadDestination)
			} else {
				info, statErr := os.Lstat("/uploads")
				if statErr != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
					log.Fatal("upload directory must be an existing dedicated mount")
				}
				uploads = newUploadPage(issuer, "/uploads")
			}
			queued := make(chan string, 4)
			uploads.onSaved = func(name string) bool {
				select {
				case queued <- name:
					return true
				default:
					return false
				}
			}
			go func() {
				for {
					select {
					case name := <-queued:
						indexCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
						indexPath := name
						if !indexedDestinations {
							indexPath = env("NAS_DOCUMENTS_LABEL", "Documents") + "/Uploads/" + name
						}
						err := a.IndexUploaded(indexCtx, indexPath)
						cancel()
						if err != nil && ctx.Err() == nil {
							log.Printf("uploaded file not indexed immediately")
						}
					case <-ctx.Done():
						return
					}
				}
			}()
			readTimeout = 120 * time.Second
		}
		publicMCP := buildMCPServer(a, approval, uploads)
		addClockPlanner(publicMCP, plannerSocket)
		extraRoutes := map[string]http.Handler{}
		if mem != nil {
			hunchDelete = newHunchApproval(issuer, mem.editorOrigin, mem.client, mem.roots)
			if hunchDelete != nil {
				extraRoutes["/hunch/approve"] = hardenPublic(auth.BrowserActionHandler(hunchDelete, hunchDelete.known), log.Default())
			}
			registerMemoryTools(publicMCP, mem.client, mem.roots, mem.defaultScope, mem.editorOrigin, hunchDelete)
		}
		publicServer = &http.Server{Addr: env("NAS_OAUTH_LISTEN", "127.0.0.1:8082"), Handler: withRoutes(buildPublicHandler(publicMCP, auth, a, approval, uploads), extraRoutes), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: readTimeout, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
		go func() {
			if e := publicServer.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
				log.Fatal("OAuth listener failed")
			}
		}()
	}
	server := buildMCPServer(a, approval)
	if mem != nil {
		registerMemoryTools(server, mem.client, mem.roots, mem.defaultScope, mem.editorOrigin, hunchDelete)
	}
	interval, err := strconv.Atoi(env("NAS_SCAN_INTERVAL", "300"))
	if err != nil || interval < 30 {
		log.Fatal("NAS_SCAN_INTERVAL must be an integer >=30")
	}
	go func() {
		for {
			if err := a.Scan(ctx); err != nil && ctx.Err() == nil {
				log.Printf("scan failed: %v", err)
			}
			select {
			case <-time.After(time.Duration(interval) * time.Second):
			case <-ctx.Done():
				return
			}
		}
	}()
	if stdio {
		if err = server.Run(ctx, &mcp.StdioTransport{}); err != nil {
			log.Fatal("stdio transport failed")
		}
		return
	}
	mux := buildPrivateHandler(server, token, a)
	httpServer := &http.Server{Addr: env("NAS_LISTEN", "127.0.0.1:8080"), Handler: mux, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpServer.Shutdown(shutdown)
		if publicServer != nil {
			publicServer.Shutdown(shutdown)
		}
	}()
	log.Printf("NAS search listening on %s (bearer authentication required)", httpServer.Addr)
	if err = httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func parseScanFileDelay(value string) (time.Duration, error) {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds < 0 || seconds > int64((1<<63-1)/time.Second) {
		return 0, fmt.Errorf("invalid scan file delay")
	}
	return time.Duration(seconds) * time.Second, nil
}

func buildHTTPHandler(a *app.App, token string) http.Handler {
	return buildPrivateHandler(buildMCPServer(a, nil), token, a)
}

// configureLinks enables download links on NAS_DOWNLOAD_URL, else on the public OAuth origin.
func configureLinks(a *app.App) error {
	base := env("NAS_DOWNLOAD_URL", os.Getenv("NAS_OAUTH_ISSUER"))
	if base == "" {
		return nil
	}
	minutes, err := strconv.Atoi(env("NAS_DOWNLOAD_LINK_MINUTES", "10"))
	if err != nil {
		return err
	}
	return a.ConfigureLinks(base, time.Duration(minutes)*time.Minute)
}

func folderList(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func configuredPhotos() (*photos.Client, error) {
	if socket := os.Getenv("NAS_SYNOLOGY_PHOTOS_SOCKET"); socket != "" {
		return photos.New(socket)
	}
	return nil, nil
}

func buildMCPServer(a *app.App, approval *upgradeApproval, uploads ...*uploadPage) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "nas-search", Version: "0.1.0"}, nil)
	addVacuumTools(server)
	if client, configErr := configuredPhotos(); client != nil || configErr != nil {
		mcp.AddTool(server, &mcp.Tool{Name: "photos_people", Description: "Find named People albums in Synology Photos. query filters the existing labels; omit it to browse. This uses Synology's saved face groups and names, not new face recognition. Results contain person IDs for photos_for_person. offset defaults to 0 (maximum 100000); limit defaults to 20 (maximum 100). Follow next_offset for another page; truncated means more results may exist. Names and recognition can be incomplete or incorrect. Read-only metadata lookup; it does not rename, merge, share, or delete anything.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: boolPointer(false), IdempotentHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in PhotosPeopleInput) (*mcp.CallToolResult, photos.PeopleResult, error) {
			if !a.SynologyPhotosAllowed() {
				return nil, photos.PeopleResult{}, errors.New("current folder restrictions block Synology Photos: require the complete Photos root with no denied Photos subfolders")
			}
			if configErr != nil {
				return nil, photos.PeopleResult{}, errors.New("Synology Photos configuration invalid; check the host broker installation")
			}
			out, err := client.People(ctx, photos.PeopleInput{Query: in.Query, Offset: in.Offset, Limit: in.Limit})
			return nil, out, err
		})
		mcp.AddTool(server, &mcp.Tool{Name: "photos_for_person", Description: "List photo/video metadata in an existing Synology Photos People album. First use photos_people to resolve the name, then pass its person_id. offset defaults to 0 (maximum 100000); limit defaults to 20 (maximum 100). Follow next_offset for another page; truncated means more results may exist. Results are Synology's assigned matches, not independently verified identities. This lookup returns IDs, filenames and capture times. Use photos_preview with the person_id and a returned photo ID to show a small image preview. Original download links and filesystem paths are not returned. Read-only; it does not change photos or albums.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: boolPointer(false), IdempotentHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in PhotosPersonInput) (*mcp.CallToolResult, photos.PhotosResult, error) {
			if !a.SynologyPhotosAllowed() {
				return nil, photos.PhotosResult{}, errors.New("current folder restrictions block Synology Photos: require the complete Photos root with no denied Photos subfolders")
			}
			if configErr != nil {
				return nil, photos.PhotosResult{}, errors.New("Synology Photos configuration invalid; check the host broker installation")
			}
			out, err := client.ForPerson(ctx, photos.PhotosInput{PersonID: in.PersonID, Offset: in.Offset, Limit: in.Limit})
			return nil, out, err
		})
		mcp.AddTool(server, &mcp.Tool{Name: "photos_preview", Description: "Return a small JPEG preview for one photo/video item in a Synology Photos People album. First use photos_people and photos_for_person to obtain person_id and a matching photo_id; a People album cover ID is not a photo ID. The host checks that the item belongs to that person's album. Returns MCP image content that the client may display in chat. This uses Synology's stored album assignment; do not infer or confirm identity from the image. Read-only; no original download, public link, file path, or photo modification.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: boolPointer(false), IdempotentHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in photos.PreviewInput) (*mcp.CallToolResult, any, error) {
			if !a.SynologyPhotosAllowed() {
				return nil, nil, errors.New("current folder restrictions block Synology Photos: require the complete Photos root with no denied Photos subfolders")
			}
			if configErr != nil {
				return nil, nil, errors.New("Synology Photos configuration invalid; check the host broker installation")
			}
			out, err := client.Preview(ctx, in)
			if err != nil {
				return nil, nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: out.Data, MIMEType: out.MIMEType}}}, nil, nil
		})
	}
	searchDescription := "Search indexed NAS files using keywords and meaning. Set photos=true for visual photo search, describing what the photo shows. Results include source paths and page/section locations. If the user names a file or this search misses it, use find_files to match live filename and folder terms. Read-only."
	if a.LinksEnabled() {
		searchDescription = strings.Replace(searchDescription, " Read-only.", " To show the user a result, such as a photo, call download_link with its path. Read-only.", 1)
	}
	if os.Getenv("NAS_SYNOLOGY_PHOTOS_SOCKET") != "" {
		searchDescription += " For photos of a named person, use photos_people and photos_for_person; photos=true is the separate experimental visual-search index."
	}
	mcp.AddTool(server, &mcp.Tool{Name: "search", Description: searchDescription}, func(ctx context.Context, req *mcp.CallToolRequest, in SearchInput) (*mcp.CallToolResult, app.SearchResult, error) {
		if in.Limit == 0 {
			in.Limit = 10
		}
		out, err := a.Search(ctx, in.Query, in.Prefix, in.Photos, in.Limit)
		return nil, out, err
	})

	mcp.AddTool(server, &mcp.Tool{Name: "find_files", Description: "Find files by live filename and relative folder path, independently of indexing, OCR and semantic models. All whitespace-separated query terms must occur literally in the path, ignoring case; no regex. Includes unsupported file formats and failed document extractions. prefix is a relative, case-sensitive path prefix. limit defaults to 20, capped at 100. Searches at most 100000 entries or 5 seconds; truncated/warning explains incomplete searches. Known excluded directories, hidden entries and symlinks are skipped. Use list_folders to discover folder names without a query. Use this when the user names a file or content search misses it. Read-only."}, func(ctx context.Context, req *mcp.CallToolRequest, in FindInput) (*mcp.CallToolResult, app.FindResult, error) {
		out, err := a.FindFiles(ctx, in.Query, in.Prefix, in.Limit)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "list_folders", Description: "List direct child folders from live authorized NAS sources, including empty folders. Start with path omitted to see allowed top-level folders, then pass a returned relative folder path to go one level deeper. Does not list files or expose denied, hidden, excluded, or symlink folders. limit defaults to 20 and is capped at 100; truncated/warning signals incomplete results. Read-only.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in FolderInput) (*mcp.CallToolResult, app.FolderResult, error) {
		out, err := a.ListFolders(ctx, in.Path, in.Limit)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "browse", Description: "List indexed files and metadata. Prefix is a relative source path, such as Documents/Example/. Use list_folders for live folder navigation, including empty folders. Read-only."}, func(ctx context.Context, req *mcp.CallToolRequest, in BrowseInput) (*mcp.CallToolResult, BrowseOutput, error) {
		if in.Limit == 0 {
			in.Limit = 50
		}
		files, err := a.Browse(in.Prefix, in.Limit)
		return nil, BrowseOutput{Files: files}, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "read_file", Description: "Read up to 65536 bytes from a text/code file inside configured NAS shares. Use read_document for full extracted PDF/Office content or fetch_file for original bytes. Read-only."}, func(ctx context.Context, req *mcp.CallToolRequest, in ReadInput) (*mcp.CallToolResult, ReadOutput, error) {
		if in.MaxBytes == 0 {
			in.MaxBytes = 16384
		}
		text, err := a.ReadFile(in.Path, in.MaxBytes)
		return nil, ReadOutput{in.Path, text}, err
	})

	mcp.AddTool(server, &mcp.Tool{Name: "read_document", Description: "Read the full extracted text of a PDF, Office document, or text/code file in character windows, including OCR of scanned PDF pages when enabled. offset is a Unicode character offset; max_chars defaults to 12000, capped at 20000. Follow next_offset until complete. Set force_ocr=true to retry PDF pages with suspect extracted text; use the same flag on every window. Configured OCR enablement and resource limits still apply. Source files are limited to 32 MiB. metadata reports OCR status and source_version. Read-only."}, func(ctx context.Context, req *mcp.CallToolRequest, in DocumentInput) (*mcp.CallToolResult, app.DocumentResult, error) {
		out, err := a.ReadDocumentWithOCR(ctx, in.Path, in.Offset, in.MaxChars, in.ForceOCR)
		return nil, out, err
	})
	fetchDescription := "Fetch exact original file bytes, including binary PDF/Office/image files, as base64 batches. max_bytes defaults to 65536, capped at 262144; source limit 32 MiB. Reassemble decoded data locally, following next_offset until complete. Send the first response's version as expected_version on every subsequent batch to reject changed files. This does not create a chat attachment automatically. Read-only."
	if a.LinksEnabled() {
		fetchDescription = strings.Replace(fetchDescription, "automatically.", "automatically; to let the user see or save the file, use download_link instead.", 1)
	}
	mcp.AddTool(server, &mcp.Tool{Name: "fetch_file", Description: fetchDescription}, func(ctx context.Context, req *mcp.CallToolRequest, in FetchInput) (*mcp.CallToolResult, app.FetchResult, error) {
		out, err := a.FetchFile(in.Path, in.Offset, in.MaxBytes, in.ExpectedVersion)
		return nil, out, err
	})
	if a.LinksEnabled() {
		mcp.AddTool(server, &mcp.Tool{Name: "download_link", Description: "Create a short-lived link that opens an original NAS file (PDF, photo, Office document, any format up to 32 MiB) in the user's own browser. Use this whenever the user wants to see, open, view, or save a file. Reply with the returned url as a clickable markdown link; you cannot open it yourself, and fetch_file is not needed first. PDFs, common images, and plain text open in the browser; other formats download. Public links require fresh browser OAuth sign-in for that file; private links use the URL as their credential. Read-only."}, func(ctx context.Context, req *mcp.CallToolRequest, in LinkInput) (*mcp.CallToolResult, app.LinkResult, error) {
			out, err := a.CreateLink(in.Path)
			if err != nil {
				return nil, out, err
			}
			label := strings.NewReplacer("[", "\\[", "]", "\\]").Replace(out.Name)
			text := fmt.Sprintf("[%s](%s)\n\nShow the user this link. It expires at %s; ask for a new link after that.", label, out.URL, out.ExpiresAt)
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, out, nil
		})
	}
	mcp.AddTool(server, &mcp.Tool{Name: "index_status", Description: "Show the active scan file, stage and start times, indexed file/chunk counts, errors, and whether OCR/semantic/photo indexing is enabled."}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, map[string]any, error) {
		out, err := a.Status()
		return nil, out, err
	})
	if dir := os.Getenv("NAS_UPGRADE_DIR"); dir != "" {
		q := upgrade.Queue{Dir: dir}
		mcp.AddTool(server, &mcp.Tool{Name: "upgrade_from_main", Description: "Request an owner approval link for the latest verified main build. Show the link to the owner, who must complete fresh browser OAuth sign-in and approve before queuing. This applies to private and public clients. Never ask for a password in chat. Follow with upgrade_status after reconnecting.", Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPointer(true), IdempotentHint: false, OpenWorldHint: boolPointer(true)}}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, map[string]any, error) {
			out, err := approval.prepare(ctx)
			return nil, out, err
		})
		mcp.AddTool(server, &mcp.Tool{Name: "upgrade_status", Description: "Read upgrade state, target commit, installed commit after a successful upgrade, and completion time when available. A requested target is not evidence that it is installed; start time is unavailable.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, req *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, map[string]any, error) {
			out, err := q.Status()
			return nil, out, err
		})
	}
	if len(uploads) > 0 && uploads[0] != nil {
		page := uploads[0]
		mcp.AddTool(server, &mcp.Tool{Name: "upload_document", Description: "Get a short-lived page for uploading one file of any type up to 32 MB. In configured destination mode, choose an authorized folder path from browse_folders and supply it as destination; the page locks that destination and shows it before the user selects a file. Legacy mode saves to Documents/Uploads. Show the returned upload_url to the user. The file is saved only after the user opens the page, signs in again, chooses a file, and clicks Upload. Use find_files to locate any saved file by filename; content indexing is limited to supported formats. This tool itself does not write files.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPointer(false), OpenWorldHint: boolPointer(true)}}, func(ctx context.Context, req *mcp.CallToolRequest, in struct {
			Destination string `json:"destination,omitempty"`
		}) (*mcp.CallToolResult, map[string]any, error) {
			out, err := page.prepare(ctx, in.Destination)
			return nil, out, err
		})
	}
	return server
}

func buildPrivateHandler(server *mcp.Server, token string, a *app.App) http.Handler {
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true})
	mux := http.NewServeMux()
	// Set the marker only after bearer authentication. Never put the
	// credential in the request context or grant it browser privileges.
	mux.Handle("/mcp", app.Protect(token, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), privateBearerKey{}, true)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})))
	mux.Handle("/download/", hardenDownloads(http.HandlerFunc(a.ServeLink), a.LinkKnown, log.Default()))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); fmt.Fprint(w, "ok") })
	return mux
}

func boolPointer(value bool) *bool { return &value }
