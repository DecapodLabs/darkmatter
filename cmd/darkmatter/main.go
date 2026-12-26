package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/amnionbridge"
	"github.com/DecapodLabs/darkmatter/internal/bundle"
	"github.com/DecapodLabs/darkmatter/internal/cloudaccount"
	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/eval"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
	"github.com/DecapodLabs/darkmatter/internal/server"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
	"github.com/DecapodLabs/darkmatter/internal/terminal"
	"github.com/DecapodLabs/darkmatter/internal/tui"
	"github.com/DecapodLabs/darkmatter/internal/vaultbridge"
	"github.com/DecapodLabs/darkmatter/internal/workstation"
)

var Version = "5.2.0"

// BuildCommit and BuildTime can be injected at link time via -ldflags.
// When unset, resolveBuildMetadata falls back to Go VCS build info or "dev".
var BuildCommit = ""
var BuildTime = ""

func resolveBuildMetadata() (string, string) {
	commit := strings.TrimSpace(BuildCommit)
	buildTime := strings.TrimSpace(BuildTime)
	if commit == "" || buildTime == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info != nil {
			var vcsRev, vcsTime string
			var vcsModified bool
			for _, setting := range info.Settings {
				switch setting.Key {
				case "vcs.revision":
					vcsRev = strings.TrimSpace(setting.Value)
				case "vcs.time":
					vcsTime = strings.TrimSpace(setting.Value)
				case "vcs.modified":
					vcsModified = strings.EqualFold(strings.TrimSpace(setting.Value), "true")
				}
			}
			if commit == "" && vcsRev != "" {
				if len(vcsRev) > 8 {
					vcsRev = vcsRev[:8]
				}
				if vcsModified {
					vcsRev += "-dirty"
				}
				commit = vcsRev
			}
			if buildTime == "" && vcsTime != "" {
				buildTime = vcsTime
			}
		}
	}
	if commit == "" {
		commit = "dev"
	}
	return commit, buildTime
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	h := strings.TrimSpace(strings.ToLower(host))
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

type manifoldRepoResolverAdapter struct {
	inner server.ManifoldRepoResolver
}

func (a manifoldRepoResolverAdapter) ResolveRepoRoot(repoID string) (string, bool) {
	return a.inner.ResolveRepoRoot(repoID)
}

func (a manifoldRepoResolverAdapter) ListRepoRoots() []amnionbridge.RepoTarget {
	src := a.inner.ListRepoRoots()
	out := make([]amnionbridge.RepoTarget, 0, len(src))
	for _, item := range src {
		out = append(out, amnionbridge.RepoTarget{ID: item.ID, RepoRoot: item.RepoRoot})
	}
	return out
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	return runWithIO(args, os.Stdin, os.Stdout, os.Stderr)
}

func runWithWriters(args []string, stdout, stderr io.Writer) int {
	return runWithIO(args, os.Stdin, stdout, stderr)
}

func runWithIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {

	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "components":
			return runComponentsSubcommand(args[1:], stdout, stderr)
		case "amnion":
			return runAmnionSubcommand(args[1:], stdin, stdout, stderr)
		case "tui":
			return runTUISubcommand(args[1:], stdin, stdout, stderr)
		case "query":
			return runQuerySubcommand(args[1:], stdout, stderr)
		}
	}

	fs := flag.NewFlagSet("darkmatter", flag.ContinueOnError)
	fs.SetOutput(stderr)
	repoPath := fs.String("repo", "", "focus a specific local Decapod repository path")
	reposCSV := fs.String("repos", "", "comma-separated list of local Decapod repository paths")
	scanDir := fs.String("scan", "", "scan immediate child directories for .decapod/data/decapod.db (defaults to the saved Mac project folder or ~/src)")
	scanDirsCSV := fs.String("scan-dirs", strings.TrimSpace(os.Getenv("DARKMATTER_SCAN_DIRS")), "comma-separated directories to scan for local Decapod repositories")
	groupManifestPath := fs.String("group", strings.TrimSpace(os.Getenv("DARKMATTER_GROUP_MANIFEST")), "optional path to a decapod.federation.group.v1 JSON manifest for Company Constellation plane")
	useFixture := fs.Bool("fixture", false, "serve built-in multi-agent demonstration fixture (watermarked FIXTURE)")
	snapshotFile := fs.String("snapshot", strings.TrimSpace(os.Getenv("DARKMATTER_SNAPSHOT")), "path to a read-only JSON snapshot file")
	readOnly := fs.Bool("read-only", false, "disable the scoped local Amnion/Pincher action boundary and serve strictly read-only observation only")
	airGapDefault := strings.EqualFold(strings.TrimSpace(os.Getenv("DARKMATTER_AIR_GAP")), "1") || strings.EqualFold(strings.TrimSpace(os.Getenv("DARKMATTER_AIR_GAP")), "true")
	airGapMode := fs.Bool("air-gap", airGapDefault, "enforce Sovereign Air-Gap mode (zero external network egress, disables online cloud connectors, offline bundle verification)")
	airGapBundle := fs.String("air-gap-bundle", strings.TrimSpace(os.Getenv("DARKMATTER_AIR_GAP_BUNDLE")), "optional path to an offline dactyl_bundle_sync archive/manifest for SHA-256 verification in air-gap mode")
	sovereignRegion := fs.String("sovereign-region", strings.TrimSpace(os.Getenv("DARKMATTER_SOVEREIGN_REGION")), "explicit regional residency badge for Sovereign Air-Gap mode (e.g., eu-sovereign-vpc, us-gov-airgap)")
	remoteViewConfigPath := fs.String("remote-view-config", "", "optional path to a darkmatter.remote_view.v1 JSON config enabling opt-in fail-closed remote authenticated read-only view")
	addr := fs.String("addr", "127.0.0.1:3000", "loopback listen address (host:port)")
	port := fs.Int("port", 0, "optional loopback port override (binds 127.0.0.1:<port>)")
	noOpen := fs.Bool("no-open", false, "serve loopback HTTP only without launching the native desktop window or browser")
	openBrowser := fs.Bool("browser", false, "open the loopback URL in the default browser instead of the native macOS desktop window")
	perfOptInDefault := strings.EqualFold(strings.TrimSpace(os.Getenv("DARKMATTER_PERF_OPT_IN")), "1") || strings.EqualFold(strings.TrimSpace(os.Getenv("DARKMATTER_PERF_OPT_IN")), "true")
	perfOptIn := fs.Bool("perf-opt-in", perfOptInDefault, "enable strictly local opt-in performance latency instrumentation and export at /api/v1/workstation/performance (zero telemetry upload, zero overhead when disabled)")
	exitOnStdinEOF := fs.Bool("exit-on-stdin-eof", false, "exit cleanly when stdin reaches EOF (used by native desktop shell to guarantee zero orphan processes)")
	exportProjection := fs.Bool("export-projection", false, "compute composable structural projection bundle JSON for accepted HEAD to stdout and exit (strictly read-only, no server)")
	exportComprehensionEval := fs.Bool("export-comprehension-eval", false, "export deterministic comparative comprehension evaluation JSON (darkmatter.comprehension_eval.v1) to stdout and exit (strictly read-only, no server)")
	comprehensionPacket := fs.String("comprehension-packet", "suite", "artifact to emit with -export-comprehension-eval: suite | diff_first | capsule_first | snapshot")
	rev := fs.String("rev", "", "optional target accepted Git revision for -export-projection (defaults to accepted default-branch HEAD)")
	showVersion := fs.Bool("version", false, "print Darkmatter version and bundled component provenance, then exit")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		printVersion(stdout)
		return 0
	}
	if *exportProjection {
		prevDiskCache := manifold.DiskCacheEnabled()
		manifold.SetDiskCacheEnabled(false)
		defer manifold.SetDiskCacheEnabled(prevDiskCache)
		targetRepo := strings.TrimSpace(*repoPath)
		if targetRepo == "" {
			targetRepo = "."
		}
		eng := manifold.NewEngine()
		projBundle, err := eng.ExportProjectionBundle(context.Background(), manifold.ExportProjectionOptions{
			RepoRoot:        targetRepo,
			Rev:             strings.TrimSpace(*rev),
			ProducerVersion: "darkmatter/" + Version,
			LayoutRevision:  manifold.DefaultLayoutRevision,
		})
		if err != nil {
			fmt.Fprintf(stderr, "darkmatter: export-projection error: %v\n", err)
			return 1
		}
		raw, err := manifold.MarshalProjectionBundle(projBundle)
		if err != nil {
			fmt.Fprintf(stderr, "darkmatter: marshal projection bundle error: %v\n", err)
			return 1
		}
		if _, err := stdout.Write(append(raw, '\n')); err != nil {
			fmt.Fprintf(stderr, "darkmatter: write projection bundle error: %v\n", err)
			return 1
		}
		return 0
	}
	if *exportComprehensionEval {
		raw, err := eval.ExportComparativeArtifact(*comprehensionPacket)
		if err != nil {
			fmt.Fprintf(stderr, "darkmatter: export-comprehension-eval error: %v\n", err)
			return 2
		}
		if _, err := stdout.Write(append(raw, '\n')); err != nil {
			fmt.Fprintf(stderr, "darkmatter: write comprehension eval error: %v\n", err)
			return 1
		}
		return 0
	}

	var remoteViewAuth *server.RemoteViewAuthorizer
	if cfgPath := strings.TrimSpace(*remoteViewConfigPath); cfgPath != "" {
		rvCfg, cfgErr := server.LoadRemoteViewConfigFile(cfgPath)
		if cfgErr != nil {
			fmt.Fprintf(stderr, "darkmatter: invalid --remote-view-config: %v\n", cfgErr)
			return 2
		}
		auth, authErr := server.NewRemoteViewAuthorizer(rvCfg)
		if authErr != nil {
			fmt.Fprintf(stderr, "darkmatter: remote view initialization failed: %v\n", authErr)
			return 2
		}
		remoteViewAuth = auth
	}

	listenAddr := strings.TrimSpace(*addr)
	if *port < 0 || *port > 65535 {
		fmt.Fprintf(stderr, "darkmatter: invalid --port %d (must be between 1 and 65535)\n", *port)
		return 2
	}
	if *port > 0 {
		listenAddr = fmt.Sprintf("127.0.0.1:%d", *port)
	}
	if !isLoopbackAddr(listenAddr) && (remoteViewAuth == nil || !remoteViewAuth.AllowNonLoopbackBind()) {
		fmt.Fprintf(stderr, "darkmatter: refusing non-loopback bind %q (Darkmatter binds strictly to 127.0.0.1/localhost/::1)\n", listenAddr)
		return 2
	}

	var provider server.SnapshotProvider
	var modeDesc string
	var modeBanner string
	var startupDiscoveryLines []string
	var startupDiscoveryWarnings []string

	scanDirs := append(splitCSV(*scanDir), splitCSV(*scanDirsCSV)...)
	explicitRepos := splitCSV(*reposCSV)
	focusedRepo := strings.TrimSpace(*repoPath)

	switch {
	case *useFixture:
		provider = &server.FixtureProvider{}
		modeDesc = "fixture (demonstration data)"
		modeBanner = "OFFLINE FIXTURE (demonstration data; NOT live repository truth)"
	case strings.TrimSpace(*snapshotFile) != "":
		provider = &server.FileProvider{Path: strings.TrimSpace(*snapshotFile)}
		modeDesc = "snapshot file: " + strings.TrimSpace(*snapshotFile)
		modeBanner = "SAVED SNAPSHOT REPLAY (historical read-only capture; NOT live repository truth)"
	case len(explicitRepos) > 0:
		discovered, err := sqliteadapter.FromPaths(explicitRepos)
		if err != nil {
			fmt.Fprintf(stderr, "darkmatter: --repos error: %v\n", err)
			return 1
		}
		provider = &server.MultiSQLiteProvider{Repos: discovered, ScanDirs: scanDirs}
		modeDesc = fmt.Sprintf("multi-repo read-only (%d explicit repos)", len(discovered))
		modeBanner = "REAL PROJECTION (local read-only observation; zero repository writes)"
	case focusedRepo != "" && len(scanDirs) == 0:
		if discovered, err := sqliteadapter.FromPaths([]string{focusedRepo}); err == nil && len(discovered) > 0 {
			provider = &server.MultiSQLiteProvider{
				Repos:       discovered,
				DefaultRepo: discovered[0].ID,
			}
			modeDesc = "local SQLite read-only: " + discovered[0].Reader.DBPath
		} else {
			reader := sqliteadapter.New(focusedRepo)
			provider = &server.SQLiteProvider{Reader: reader}
			modeDesc = "local SQLite read-only: " + reader.DBPath
		}
		modeBanner = "REAL PROJECTION (local read-only observation; zero repository writes)"
	default:

		if len(scanDirs) == 0 {
			if def := sqliteadapter.DefaultScanDir(); def != "" {
				scanDirs = []string{def}
			}
		}
		var pinned []sqliteadapter.DiscoveredRepo
		defaultRepoID := ""
		if focusedRepo != "" {
			p, err := sqliteadapter.FromPaths([]string{focusedRepo})
			if err != nil || len(p) != 1 {
				fmt.Fprintln(stderr, "darkmatter: --repo must select an existing readable directory when used with a scan.")
				return 2
			}
			pinned = p
			defaultRepoID = p[0].ID
		}
		mp := &server.MultiSQLiteProvider{
			Repos:       pinned,
			ScanDirs:    scanDirs,
			DefaultRepo: defaultRepoID,
		}
		provider = mp
		list, listErr := mp.ListRepositories(context.Background())
		var scanErr *sqliteadapter.ScanError
		var report snapshot.DiscoveryReport
		if errors.As(listErr, &scanErr) {
			report = scanErr.Report
		} else {
			report = mp.DiscoveryReport()
		}
		modeDesc, startupDiscoveryLines, startupDiscoveryWarnings = formatStartupDiscovery(scanDirs, list, report, listErr)
		modeBanner = "REAL PROJECTION (local read-only observation; zero repository writes)"
	}

	var amnionBridge *amnionbridge.Bridge
	var amnionHandler http.Handler
	var cloudConnector *server.CloudConnector
	var decapodBinary string
	var degradedComponents []string
	interactionDegraded := false
	componentsMode := "disabled"
	amnionDesc := "disabled (strictly read-only observation mode)"

	remoteViewEnabled := remoteViewAuth != nil && remoteViewAuth.Enabled()
	allowAmnion := !*useFixture && strings.TrimSpace(*snapshotFile) == "" && !*readOnly && !remoteViewEnabled
	enableDiskCache := !*useFixture && strings.TrimSpace(*snapshotFile) == "" && !*readOnly && !remoteViewEnabled
	prevDiskCache := manifold.DiskCacheEnabled()
	manifold.SetDiskCacheEnabled(enableDiskCache)
	defer manifold.SetDiskCacheEnabled(prevDiskCache)
	if remoteViewEnabled {
		amnionDesc = "disabled (opt-in remote authenticated read-only view)"
	}
	mgr, mgrErr := bundle.DefaultManager()
	if mgrErr == nil && mgr != nil {
		if path, _, rErr := mgr.VerifyAndResolve("decapod"); rErr == nil {
			decapodBinary = path
		}
	}
	if allowAmnion {
		amnionDesc = "unavailable (optional interaction degraded; read-only observation active)"
		componentsMode = "unconfigured"
		if resolver, ok := provider.(server.ManifoldRepoResolver); ok {
			if mgrErr != nil || mgr == nil {
				interactionDegraded = true
				degradedComponents = bundle.ComponentNames()
				fmt.Fprintln(stderr, "darkmatter: local component bundle could not be initialized; continuing in read-only observation mode")
			} else {
				bundleSt := mgr.Status()
				componentsMode = bundleSt.Mode
				for _, name := range bundle.ComponentNames() {
					cs := bundleSt.Components[name]
					if !cs.Available || !cs.Verified {
						degradedComponents = append(degradedComponents, name)
					}
				}
				if !*airGapMode {
					cloudConnector = &server.CloudConnector{
						ResolveDecapodBin: func() (string, error) {
							p, _, err := mgr.VerifyAndResolve("decapod")
							return p, err
						},
						RepoResolver: resolver,
					}
				}
				var onRepoInit func(string) (string, error)
				var onTodoCreated func(string)
				if mp, ok := provider.(*server.MultiSQLiteProvider); ok {
					onRepoInit = mp.RegisterRepoPath
					onTodoCreated = mp.BumpWatermark
				} else if sp, ok := provider.(*server.SQLiteProvider); ok {
					onTodoCreated = sp.BumpWatermark
				}
				resolveDecapod := func() (string, error) {
					p, _, err := mgr.VerifyAndResolve("decapod")
					return p, err
				}
				bridge, bErr := amnionbridge.New(amnionbridge.Options{
					BundleManager:     mgr,
					RepoResolver:      manifoldRepoResolverAdapter{inner: resolver},
					DarkmatterVersion: Version,
					OnRepoInitialized: onRepoInit,
					ResolveDecapodBin: resolveDecapod,
					OnTodoCreated:     onTodoCreated,
				})
				if bErr != nil {
					interactionDegraded = true
					if len(degradedComponents) == 0 {
						degradedComponents = bundle.ComponentNames()
					}
					fmt.Fprintln(stderr, "darkmatter: local interaction bridge could not be initialized; continuing in read-only observation mode")
				} else {
					amnionBridge = bridge
					amnionHandler = bridge
					pincherReady := bundleSt.Components["pincher"].Available && bundleSt.Components["pincher"].Verified
					if !pincherReady {
						interactionDegraded = true
						amnionDesc = fmt.Sprintf("degraded at /api/amnion/v1/* (optional components unavailable: %s; read-only observation active; PATH never substituted)", strings.Join(degradedComponents, ", "))
					} else if mgr.IsBundled() {
						amnionDesc = "enabled at /api/amnion/v1/* (bundled verified Pincher + embedded Decapod)"
					} else {
						amnionDesc = "enabled at /api/amnion/v1/* (loopback-scoped; dev component mode)"
					}
				}
			}
		}
	}
	if amnionBridge != nil {
		defer amnionBridge.Close()
	}

	shutdownCh := make(chan struct{})
	var closeShutdownCh sync.Once
	notifyShutdown := func() {
		closeShutdownCh.Do(func() {
			close(shutdownCh)
		})
	}

	if !*airGapMode && strings.TrimSpace(*remoteViewConfigPath) == "" {
		if cloudConnector == nil {
			cloudConnector = &server.CloudConnector{}
			if resolver, ok := provider.(server.ManifoldRepoResolver); ok {
				cloudConnector.RepoResolver = resolver
			}
		}
		cloudConnector.ReadOnly = *readOnly
		cloudConnector.OpenExternalURL = openCloudSignInURL
		accountResolver := cloudConnector.RepoResolver
		cloudConnector.Account = cloudaccount.New(cloudaccount.Config{
			ClientVersion: Version,
			ImportedRepositories: func() []string {
				if accountResolver == nil {
					return nil
				}
				var slugs []string
				for _, target := range accountResolver.ListRepoRoots() {
					if slug := localgit.ReadGitHubRemoteSlug(target.RepoRoot); slug != "" {
						slugs = append(slugs, slug)
					}
				}
				return slugs
			},
		})
	}

	sdlcHost := sdlc.NewHost(sdlc.HostOptions{})
	connectorReg := connectors.NewRegistry(connectors.RegistryOptions{})
	deliveryPlane := delivery.NewPlane(delivery.PlaneOptions{})
	vbSettings := sdlcHost.Registry().VaultBridgeSettings()
	vBridge := vaultbridge.New(vaultbridge.Config{
		Enabled:          vbSettings.Enabled,
		AllowedProviders: vbSettings.AllowedProviders,
	})

	var termMgr *terminal.Manager
	var workloadRec *workstation.WorkloadReconciler
	if allowAmnion {
		if resolver, ok := provider.(server.ManifoldRepoResolver); ok {
			termMgr = terminal.NewManager(terminal.ManagerOptions{
				Enabled:      true,
				RepoResolver: resolver,
			})
			defer termMgr.Close()
		}
		workloadRec = workstation.NewWorkloadReconciler().WithStatePath(workstation.DefaultWorkloadStatePath())
	}

	buildCommit, buildTime := resolveBuildMetadata()
	handler := server.NewHandler(server.Options{
		Provider:                 provider,
		SDLCHost:                 sdlcHost,
		ConnectorRegistry:        connectorReg,
		DeliveryPlane:            deliveryPlane,
		VaultBridge:              vBridge,
		AmnionHandler:            amnionHandler,
		TerminalManager:          termMgr,
		WorkloadReconciler:       workloadRec,
		AmnionStartupUnavailable: allowAmnion && amnionHandler == nil,
		ComponentsMode:           componentsMode,
		InteractionDegraded:      interactionDegraded,
		DegradedComponents:       degradedComponents,
		CloudConnector:           cloudConnector,
		RemoteView:               remoteViewAuth,
		ReadOnly:                 *readOnly,
		GroupManifestPath:        strings.TrimSpace(*groupManifestPath),
		AirGapMode:               *airGapMode,
		AirGapBundlePath:         strings.TrimSpace(*airGapBundle),
		SovereignRegion:          strings.TrimSpace(*sovereignRegion),
		DecapodBinary:            decapodBinary,
		Version:                  Version,
		BuildCommit:              buildCommit,
		BuildTime:                buildTime,
		PerfOptIn:                *perfOptIn,
		EnableDiskCache:          enableDiskCache,
		ShutdownCh:               shutdownCh,
	})

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          log.New(server.NewRedactingWriter(stderr), "darkmatter: http: ", 0),
	}
	srv.RegisterOnShutdown(notifyShutdown)

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		fmt.Fprint(stderr, formatListenError(listenAddr, err))
		return 1
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithCancel(sigCtx)
	defer cancel()

	var stopPrewarmer func()
	if enableDiskCache {
		if resolver, ok := provider.(server.ManifoldRepoResolver); ok {
			stopPrewarmer = server.StartProjectionPrewarmer(ctx, resolver, server.PrewarmerOptions{
				Enabled: true,
			})
		}
	}
	defer func() {
		if stopPrewarmer != nil {
			stopPrewarmer()
		}
	}()

	if *exitOnStdinEOF {
		go func() {
			_, _ = io.Copy(io.Discard, os.Stdin)
			cancel()
		}()
	}

	var desktopStdinWriter atomic.Pointer[os.File]
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		notifyShutdown()
		if w := desktopStdinWriter.Swap(nil); w != nil {
			_ = w.Close()
		}
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutCancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			_ = srv.Close()
		}
		if amnionBridge != nil {
			_ = amnionBridge.Close()
		}
		if termMgr != nil {
			_ = termMgr.Close()
		}
	}()

	loopbackURL := fmt.Sprintf("http://%s", ln.Addr().String())
	fmt.Fprintf(stdout, "Darkmatter %s (build %s) · Decapod Labs\n", Version, buildCommit)
	fmt.Fprintf(stdout, "  Mode:    %s\n", modeBanner)
	fmt.Fprintf(stdout, "  Observe: %s\n", modeDesc)
	for _, line := range startupDiscoveryLines {
		fmt.Fprintf(stdout, "  %s\n", line)
	}
	for _, warn := range startupDiscoveryWarnings {
		fmt.Fprintln(stderr, warn)
	}
	fmt.Fprintf(stdout, "  Amnion:  %s\n", amnionDesc)
	if remoteViewEnabled {
		fmt.Fprintf(stdout, "  Remote:  enabled (%s, strictly read-only)\n", server.RemoteViewSchemaVersion)
	}
	if desktopCmd, pipeW := startDesktopPresentation(ctx, cancel, loopbackURL, *noOpen, *openBrowser, stdout, desktopResume(fs, *airGapMode)...); desktopCmd != nil {
		desktopStdinWriter.Store(pipeW)
		fmt.Fprintf(stdout, "  Desktop: native macOS window open (close window to stop)\n")
	} else {
		fmt.Fprintf(stdout, "  URL:     %s\n", loopbackURL)
		if isInteractiveTerminal(stdout) {
			fmt.Fprintf(stdout, "  Press Ctrl+C to stop.\n")
		}
	}

	serveErr := srv.Serve(ln)
	cancel()
	<-shutdownDone
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		fmt.Fprintf(stderr, "darkmatter: server error: %v\n", serveErr)
		return 1
	}
	return 0
}

func formatStartupDiscovery(
	scanDirs []string,
	list []snapshot.RepositorySummary,
	report snapshot.DiscoveryReport,
	listErr error,
) (modeDesc string, stdoutLines []string, stderrWarnings []string) {
	paths := report.ScannedPaths
	if len(paths) == 0 {
		paths = scanDirs
	}
	scannedLabel := strings.Join(paths, ", ")
	if scannedLabel == "" {
		scannedLabel = "(no default scan directory configured)"
	}
	recoverLine := `Recover: Choose folder (Darkmatter -> Choose Project Folder...) or launch with darkmatter --repo "/path/to/project" (read-only; nothing is initialized or uploaded)`

	var scanErr *sqliteadapter.ScanError
	if listErr != nil && !errors.As(listErr, &scanErr) {
		modeDesc = fmt.Sprintf("local multi-repo scan (%s -> error: %v, read-only)", scannedLabel, listErr)
		stdoutLines = []string{
			fmt.Sprintf("Notice:  Project directory discovery failed for %s: %v", scannedLabel, listErr),
			recoverLine,
		}
		stderrWarnings = []string{
			fmt.Sprintf("darkmatter: discovery error (%s): %v", scannedLabel, listErr),
		}
		return modeDesc, stdoutLines, stderrWarnings
	}

	switch report.Status {
	case snapshot.DiscoveryStatusMissingRoot:
		modeDesc = fmt.Sprintf("local multi-repo scan (%s -> missing_root: directory does not exist, read-only)", scannedLabel)
		stdoutLines = []string{
			fmt.Sprintf("Notice:  %s", report.Summary),
			recoverLine,
		}
		stderrWarnings = []string{
			fmt.Sprintf("darkmatter: discovery warning (missing_root): %s", report.Summary),
		}
	case snapshot.DiscoveryStatusUnreadableRoot:
		modeDesc = fmt.Sprintf("local multi-repo scan (%s -> unreadable_root: directory cannot be read, read-only)", scannedLabel)
		stdoutLines = []string{
			fmt.Sprintf("Notice:  %s", report.Summary),
			recoverLine,
		}
		stderrWarnings = []string{
			fmt.Sprintf("darkmatter: discovery warning (unreadable_root): %s", report.Summary),
		}
	case snapshot.DiscoveryStatusPartialError:
		modeDesc = fmt.Sprintf("local multi-repo scan (%s -> partial_error: %d readable repos discovered, %d unreadable/broken skipped, read-only)", scannedLabel, len(list), report.IssueCount)
		stdoutLines = []string{
			fmt.Sprintf("Notice:  %s", report.Summary),
		}
		const maxShown = 5
		for i, issue := range report.Issues {
			if i >= maxShown {
				stdoutLines = append(stdoutLines, fmt.Sprintf("Skipped: ... and %d more unreadable/broken entries", len(report.Issues)-maxShown))
				break
			}
			stdoutLines = append(stdoutLines, fmt.Sprintf("Skipped: %s (%s)", issue.Message, issue.Code))
		}
		stdoutLines = append(stdoutLines, recoverLine)
		stderrWarnings = []string{
			fmt.Sprintf("darkmatter: discovery warning (partial_error): %s", report.Summary),
		}
	case snapshot.DiscoveryStatusEmpty:
		modeDesc = fmt.Sprintf("local multi-repo scan (%s -> empty: 0 repos discovered, read-only)", scannedLabel)
		stdoutLines = []string{
			fmt.Sprintf("Notice:  %s", report.Summary),
			recoverLine,
		}
	default:
		modeDesc = fmt.Sprintf("local multi-repo scan (%s -> %d repos discovered, read-only)", scannedLabel, len(list))
	}
	return modeDesc, stdoutLines, stderrWarnings
}

func formatListenError(listenAddr string, err error) string {
	if errors.Is(err, syscall.EADDRINUSE) {
		_, portStr, splitErr := net.SplitHostPort(listenAddr)
		suggested := 3001
		if splitErr == nil {
			if p, pErr := strconv.Atoi(portStr); pErr == nil && p > 0 && p < 65535 {
				suggested = p + 1
			}
		}
		if portStr == "" {
			portStr = listenAddr
		}
		return fmt.Sprintf(
			"darkmatter: port %s on %s is already in use (EADDRINUSE).\n  Hint: stop the process listening on %s or start Darkmatter on another loopback port, e.g. `darkmatter --port %d` (or `--addr 127.0.0.1:0`).\n",
			portStr, listenAddr, listenAddr, suggested,
		)
	}
	return fmt.Sprintf("darkmatter: listen %s failed: %v\n", listenAddr, err)
}

func resolveDesktopAppExecutable() string {
	if envPath := strings.TrimSpace(os.Getenv("DARKMATTER_DESKTOP_BIN")); envPath != "" {
		if info, err := os.Stat(envPath); err == nil && !info.IsDir() {
			return envPath
		}
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil && exe != "" {
		resolved, rErr := filepath.EvalSymlinks(exe)
		if rErr != nil {
			resolved = exe
		}
		exeDir := filepath.Dir(resolved)
		candidates = append(candidates,
			filepath.Join(exeDir, "..", "libexec", "Darkmatter.app", "Contents", "MacOS", "DarkmatterDesktop"),
			filepath.Join(exeDir, "Darkmatter.app", "Contents", "MacOS", "DarkmatterDesktop"),
		)
	}
	candidates = append(candidates, "/Applications/Darkmatter.app/Contents/MacOS/DarkmatterDesktop")
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}

func isInteractiveTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

// Pass only replayable workspace options. Unknown flags (including fixed
// listeners and authentication options) disable in-app replacement.
func desktopResume(fs *flag.FlagSet, airGap bool) []string {
	if airGap || fs.NArg() != 0 {
		return nil
	}
	result := []string{"--workspace-resume"}
	allowed := true
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "repo", "repos", "scan", "scan-dirs", "snapshot", "group", "fixture", "read-only":
			result = append(result, "--"+f.Name+"="+f.Value.String())
		default:
			allowed = false
		}
	})
	if !allowed {
		return nil
	}
	return result
}

func startDesktopPresentation(
	ctx context.Context,
	cancel context.CancelFunc,
	loopbackURL string,
	noOpen bool,
	openBrowser bool,
	stdout io.Writer,
	resume ...string,
) (*exec.Cmd, *os.File) {
	if runtime.GOOS != "darwin" || noOpen {
		return nil, nil
	}
	if strings.TrimSpace(os.Getenv("CI")) != "" || strings.TrimSpace(os.Getenv("DARKMATTER_NO_DESKTOP")) != "" {
		return nil, nil
	}
	if !isInteractiveTerminal(stdout) {
		return nil, nil
	}
	if openBrowser {
		_ = exec.Command("open", loopbackURL).Start()
		return nil, nil
	}
	desktopExe := resolveDesktopAppExecutable()
	if desktopExe == "" {
		return nil, nil
	}
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, nil
	}
	cmd := exec.CommandContext(ctx, desktopExe, "--url", loopbackURL, "--parent-pid", strconv.Itoa(os.Getpid()))
	cmd.Args = append(cmd.Args, resume...)
	cmd.Stdin = pr
	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return nil, nil
	}
	_ = pr.Close()
	go func() {
		_ = cmd.Wait()
		_ = pw.Close()
		cancel()
	}()
	return cmd, pw
}

func printVersion(w io.Writer) {
	buildCommit, buildTime := resolveBuildMetadata()
	if buildTime != "" {
		fmt.Fprintf(w, "darkmatter %s (build %s, %s, DecapodLabs)\n", Version, buildCommit, buildTime)
	} else {
		fmt.Fprintf(w, "darkmatter %s (build %s, DecapodLabs)\n", Version, buildCommit)
	}
	mgr, err := bundle.DefaultManager()
	if err != nil {
		fmt.Fprintf(w, "runtime: error (%v)\n", err)
		return
	}
	st := mgr.Status()
	if st.Bundled {
		parts := make([]string, 0, 3)
		for _, name := range bundle.ComponentNames() {
			cs := st.Components[name]
			entry := fmt.Sprintf("%s=%s", name, cs.Version)
			if cs.EmbeddedDecapod != "" {
				entry += "(decapod:" + cs.EmbeddedDecapod + ")"
			}
			parts = append(parts, entry)
		}
		fmt.Fprintf(w, "runtime: bundled (%s/%s, manifest=%s) [%s]\n",
			st.TargetOS, st.TargetArch, shortDigest(st.ManifestDigest), strings.Join(parts, ", "))
	} else if st.DevDir != "" {
		fmt.Fprintf(w, "runtime: dev (%s/%s, dir=%s)\n", st.TargetOS, st.TargetArch, st.DevDir)
	} else {
		fmt.Fprintf(w, "runtime: unbundled dev build (%s/%s)\n", st.TargetOS, st.TargetArch)
	}
}

func runComponentsSubcommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("darkmatter components", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "output component bundle provenance and verification status as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	mgr, err := bundle.DefaultManager()
	if err != nil {
		fmt.Fprintf(stderr, "darkmatter components: %v\n", err)
		return 1
	}
	st := mgr.Status()

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(st); err != nil {
			fmt.Fprintf(stderr, "darkmatter components: encode json: %v\n", err)
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "Darkmatter %s - Component Runtime Provenance\n", Version)
	fmt.Fprintf(stdout, "  Schema:   %s\n", st.SchemaVersion)
	fmt.Fprintf(stdout, "  Mode:     %s (%s/%s; host=%s/%s; supported=%v)\n", st.Mode, st.TargetOS, st.TargetArch, st.HostOS, st.HostArch, st.PlatformSupported)
	if st.ManifestDigest != "" {
		fmt.Fprintf(stdout, "  Manifest: sha256:%s\n", st.ManifestDigest)
	}
	if st.NoticesAvailable {
		fmt.Fprintf(stdout, "  Notices:  available (sha256:%s)\n", shortDigest(st.NoticesSHA256))
	} else {
		fmt.Fprintf(stdout, "  Notices:  unavailable (embedded only in bundled release builds)\n")
	}
	fmt.Fprintf(stdout, "  Handoff:  external-agent handoff qualified separately (auto_substitute_path=%v)\n", st.ExternalAgentHandoff.AutoSubstitutePATH)
	if st.CacheDir != "" {
		fmt.Fprintf(stdout, "  Cache:    %s\n", st.CacheDir)
	}
	if st.DevDir != "" {
		fmt.Fprintf(stdout, "  DevDir:   %s\n", st.DevDir)
	}
	for _, name := range bundle.ComponentNames() {
		cs := st.Components[name]
		stateStr := "unavailable"
		if cs.Verified && cs.Available {
			stateStr = "verified"
		}
		extra := ""
		if cs.Protocol != "" {
			extra += " protocol=" + cs.Protocol
		}
		if cs.EmbeddedDecapod != "" {
			extra += " embedded_decapod=" + cs.EmbeddedDecapod
		}
		if cs.EmbeddedMemoria != "" {
			extra += " embedded_memoria=" + cs.EmbeddedMemoria
		}
		fmt.Fprintf(stdout, "  - %-8s %-11s version=%-10s license=%-4s sha256=%s%s\n",
			name, stateStr, valueOrDash(cs.Version), valueOrDash(cs.License), shortDigest(cs.SHA256), extra)
		if cs.Error != "" {
			fmt.Fprintf(stdout, "      note: %s\n", cs.Error)
		}
	}
	return 0
}

func runAmnionSubcommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("darkmatter amnion", flag.ContinueOnError)
	fs.SetOutput(stderr)
	repoPath := fs.String("repo", "", "target local repository path for Amnion TUI")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	mgr, err := bundle.DefaultManager()
	if err != nil {
		fmt.Fprintf(stderr, "darkmatter amnion: runtime manager error: %v\n", err)
		return 1
	}

	amnionPath, _, err := mgr.VerifyAndResolve("amnion")
	if err != nil {
		fmt.Fprintf(stderr, "darkmatter amnion: %v\n", err)
		return 1
	}

	childArgs := make([]string, 0, len(fs.Args())+2)
	env := os.Environ()
	if targetRepo := strings.TrimSpace(*repoPath); targetRepo != "" {
		absRepo, absErr := filepath.Abs(targetRepo)
		if absErr != nil {
			fmt.Fprintf(stderr, "darkmatter amnion: invalid --repo path: %v\n", absErr)
			return 2
		}
		info, statErr := os.Stat(absRepo)
		if statErr != nil || !info.IsDir() {
			fmt.Fprintf(stderr, "darkmatter amnion: --repo is not a readable directory: %s\n", absRepo)
			return 2
		}
		childArgs = append(childArgs, "--repo", absRepo)
		env = append(env, "DARKMATTER_REPO="+absRepo)
	}
	childArgs = append(childArgs, fs.Args()...)

	if pincherPath, _, pErr := mgr.VerifyAndResolve("pincher"); pErr == nil && pincherPath != "" {
		env = append(env, "DARKMATTER_PINCHER_BIN="+pincherPath)
	}
	if decapodPath, _, dErr := mgr.VerifyAndResolve("decapod"); dErr == nil && decapodPath != "" {
		env = append(env, "DARKMATTER_DECAPOD_BIN="+decapodPath)
	}

	cmd := exec.Command(amnionPath, childArgs...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = env

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(stderr, "darkmatter amnion: launch failed: %v\n", err)
		return 1
	}
	return 0
}

type providerTUISource struct {
	provider server.SnapshotProvider
}

func (s providerTUISource) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return s.provider.ReadSnapshot(ctx)
}

func runTUISubcommand(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("darkmatter tui", flag.ContinueOnError)
	fs.SetOutput(stderr)
	useFixture := fs.Bool("fixture", false, "display built-in offline demonstration fixture (watermarked OFFLINE FIXTURE)")
	repoPath := fs.String("repo", "", "inspect a local Decapod repository strictly read-only (defaults to current directory when no source flag is passed)")
	snapshotFile := fs.String("snapshot", "", "replay a saved read-only JSON snapshot file")
	once := fs.Bool("once", false, "render a single deterministic snapshot frame to stdout and exit")
	viewFlag := fs.String("view", "overview", "initial cockpit view (1-6 or overview|capsules|agents|blockers|specs|proofs)")
	width := fs.Int("width", 0, "optional terminal width override for deterministic rendering")
	height := fs.Int("height", 0, "optional terminal height override for deterministic rendering")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "darkmatter tui: unexpected positional argument(s): %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	repo := strings.TrimSpace(*repoPath)
	snapPath := strings.TrimSpace(*snapshotFile)
	selectedSources := 0
	if *useFixture {
		selectedSources++
	}
	if repo != "" {
		selectedSources++
	}
	if snapPath != "" {
		selectedSources++
	}
	if selectedSources > 1 {
		fmt.Fprintln(stderr, "darkmatter tui: specify at most one source flag (--fixture, --repo, or --snapshot)")
		return 2
	}

	initialView, ok := tui.ParseView(*viewFlag)
	if !ok {
		fmt.Fprintf(stderr, "darkmatter tui: unknown --view %q (use 1-6 or overview|capsules|agents|blockers|specs|proofs)\n", *viewFlag)
		return 2
	}

	var source tui.SnapshotSource
	switch {
	case *useFixture:
		source = tui.FixtureSource{}
	case snapPath != "":
		source = providerTUISource{provider: &server.FileProvider{Path: snapPath}}
	default:
		if repo == "" {
			repo = "."
		}
		source = tui.NewSQLiteSource(repo)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := tui.Run(ctx, tui.RunOptions{
		Source:      source,
		In:          stdin,
		Out:         stdout,
		InitialView: initialView,
		Once:        *once,
		Width:       *width,
		Height:      *height,
		Version:     Version,
	}); err != nil {
		fmt.Fprintf(stderr, "darkmatter tui: %v\n", err)
		return 1
	}
	return 0
}

func shortDigest(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	if len(s) > 16 {
		return s[:16] + "..."
	}
	return s
}

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// openCloudSignInURL opens only server-generated Decapod Cloud authorization
// URLs in the default browser. DARKMATTER_DISABLE_HOST_BROWSER=1 disables it
// for headless qualification, leaving the page to open the URL itself.
func openCloudSignInURL(raw string) error {
	if os.Getenv("DARKMATTER_DISABLE_HOST_BROWSER") == "1" {
		return errors.New("host browser disabled")
	}
	if !strings.HasPrefix(raw, cloudaccount.DefaultAPIOrigin+"/auth/v1/authorize?") {
		return errors.New("refusing to open unexpected URL")
	}
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", raw).Start()
	case "linux":
		return exec.Command("xdg-open", raw).Start()
	default:
		return errors.New("unsupported platform")
	}
}
