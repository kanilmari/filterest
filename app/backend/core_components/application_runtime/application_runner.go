// application_runner.go
// Runs the shared Filterest HTTP application from an importable core package.
// Bridges a thin public or private executable with startup, routes, and shutdown.
// Exists so private extensions can register themselves without patching public main.
package application_runtime

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/administrator_rule"
	appregistry "easelect/backend/core_components/app_registry"
	"easelect/backend/core_components/auth"
	"easelect/backend/core_components/browsing_mode"
	"easelect/backend/core_components/dbutils"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/lang"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/core_components/middlewares/firewall"
	productidentity "easelect/backend/core_components/product_identity"
	"easelect/backend/core_components/rolling_admission"
	"easelect/backend/core_components/router"
	"easelect/backend/core_components/runtime_grants"
	"easelect/backend/core_components/runtimepaths"
	e_sessions "easelect/backend/core_components/sessions"
	"easelect/backend/core_components/startup"
	"easelect/backend/core_components/system_table_tools"
	"easelect/backend/pipeline/rate_limiting"
)

// Options describes the executable-owned values needed by the shared runtime.
// BuildEnvironment preserves the compile-time production lock. InstallationRoot
// identifies mutable operator-owned state, while ApplicationRoot identifies the
// immutable public app. ProductRoot remains the private composition's version,
// identity, and migration root during the staged transition. Relative product
// roots are anchored to InstallationRoot rather than the process working directory.
// AppDBCompatibilityManifest and MigrationDirectories let a private outer
// composition declare its release metadata and merge its migrations explicitly,
// while FrontendExtensions serves disjoint browser modules without placing them
// inside the canonical public source tree. AdditionalLangKeySourceRoots lets
// that composition include its own frontend/backend sources in language-key
// maintenance without teaching public Filterest to discover sibling projects.
// MaterializePublicBootstrapMedia is an explicit public-launcher capability;
// private compositions leave it false so their storage remains untouched.
type Options struct {
	BuildEnvironment                string
	InstallationRoot                string
	ApplicationRoot                 string
	MaterializePublicBootstrapMedia bool
	ProductRoot                     string
	FrontendRoot                    string
	AppDBCompatibilityManifest      string
	MigrationDirectories            []string
	FrontendExtensions              []FrontendExtension
	AdditionalLangKeySourceRoots    []string
}

// FrontendExtension mounts one additional browser-source directory below the
// normal /frontend/ URL space. Public Filterest needs none; private compositions
// can use it for disjoint extension modules during and after the source move.
type FrontendExtension struct {
	URLPrefix string
	Directory string
}

func startRegisteredApps(port string, environmentType string) {
	log.Println("Starting Easelect applications...")

	appregistry.StartAll(port, environmentType)

	// Note: For webhooks to work in development, start ngrok manually.
	// We use a separate HTTP port for ngrok to avoid TLS issues.
	if environmentType == "dev" {
		parsedPort, err := strconv.Atoi(port)
		if err == nil {
			httpPort := parsedPort + 1
			log.Printf("Note: To enable email webhooks, run 'ngrok http %d' manually and configure the URL in Postmark.", httpPort)
		}
	}

	log.Println("All applications started successfully.")
}

func resolveProductRoot(rootHint string, installationRoot string, applicationRoot string) string {
	if rootHint != "" {
		absoluteRoot, err := normalizeRuntimeRoot(rootHint, installationRoot)
		if err != nil {
			log.Fatalf("Filterest product root resolution failed: %v", err)
		}
		return absoluteRoot
	}
	return applicationRoot
}

func resolveFrontendDirectory(
	rootHint string,
	executableDirectory string,
	productRoot string,
) (string, error) {
	isFrontendRoot := func(candidate string) bool {
		info, err := os.Stat(candidate)
		if err != nil || !info.IsDir() {
			return false
		}
		indexInfo, err := os.Stat(filepath.Join(candidate, "index.html"))
		return err == nil && indexInfo.Mode().IsRegular()
	}

	if rootHint != "" {
		absoluteRoot, err := filepath.Abs(rootHint)
		if err != nil {
			return "", fmt.Errorf("resolve configured frontend root: %w", err)
		}
		info, err := os.Stat(absoluteRoot)
		if err != nil {
			return "", fmt.Errorf("configured frontend root %q: %w", absoluteRoot, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("configured frontend root %q is not a directory", absoluteRoot)
		}
		if !isFrontendRoot(absoluteRoot) {
			return "", fmt.Errorf("configured frontend root %q has no index.html", absoluteRoot)
		}
		return validateFrontendComponentsLayout(absoluteRoot)
	}

	for _, candidate := range []string{
		filepath.Join(productRoot, "frontend"),
		filepath.Join(executableDirectory, "frontend"),
		filepath.Join(productRoot, "filterest", "frontend"),
	} {
		if isFrontendRoot(candidate) {
			return validateFrontendComponentsLayout(candidate)
		}
	}
	return "", fmt.Errorf("frontend directory not found beside executable or product root")
}

func validateFrontendComponentsLayout(directory string) (string, error) {
	resolved, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", err
	}
	if _, err := frontendassets.ComponentsDirectory(resolved); err != nil {
		return "", fmt.Errorf("invalid components/frontend sibling layout: %w", err)
	}
	return resolved, nil
}

func effectiveEnvironmentType(
	buildEnvironment string,
	loadedEnvironmentType string,
	runtimeEnvironmentType string,
) string {
	if buildEnvironment == "prod" {
		return "prod"
	}
	if runtimeEnvironmentType != "" {
		return runtimeEnvironmentType
	}
	if loadedEnvironmentType != "" {
		return loadedEnvironmentType
	}
	return "prod"
}

func useInstallationRuntimeLayout(roots runtimeRoots) bool {
	return roots.installationRootExplicit &&
		roots.applicationRoot != roots.installationRoot
}

// Run starts Filterest after executable-specific blank imports have registered
// public or private extensions. It owns initialization order, HTTP serving, and
// graceful shutdown while keeping the executable itself as a thin composition root.
func Run(options Options) {
	if err := browsing_mode.Configure(os.Getenv("FILTEREST_BROWSING_MODE")); err != nil {
		log.Fatalf("[BROWSING] invalid startup mode: %v", err)
	}
	browsingHTTPSocket := os.Getenv("FILTEREST_BROWSING_HTTP_SOCKET")
	if err := browsing_mode.ValidateHTTPSocket(browsingHTTPSocket); err != nil {
		log.Fatalf("[BROWSING] HTTP transport refused: %v", err)
	}
	roots, err := resolveRuntimeRoots(
		options.InstallationRoot,
		options.ApplicationRoot,
	)
	if err != nil {
		log.Fatalf("Filterest root resolution failed: %v", err)
	}
	if !roots.installationRootExplicit {
		log.Printf(
			"⚠ FILTEREST_ROOT or --root is not set; using legacy working-directory layout at %s",
			roots.installationRoot,
		)
	}
	runtimePaths, err := runtimepaths.Resolve(
		roots.applicationRoot,
		roots.installationRoot,
		useInstallationRuntimeLayout(roots),
	)
	if err != nil {
		log.Fatalf("Filterest runtime path resolution failed: %v", err)
	}
	if err := runtimepaths.Configure(runtimePaths); err != nil {
		log.Fatalf("Filterest runtime path configuration failed: %v", err)
	}
	// Protected configuration may request rolling mode. Load it before any
	// bootstrap copy or other shared startup effect; a load failure cannot be
	// treated as permission to fall back to ordinary mutating startup.
	environmentType, environmentLoadError := backend.LoadEnvironmentVariablesFromRoot(roots.installationRoot)
	if environmentLoadError != nil {
		// A dotenv parser error can contain a credential-bearing source line.
		log.Fatal("[STARTUP] protected environment could not be loaded; startup refused")
	}
	productRoot := resolveProductRoot(options.ProductRoot, roots.installationRoot, roots.applicationRoot)
	if err := rolling_admission.CheckStartup(productRoot); err != nil {
		log.Fatalf("[ROLLING] startup refused: %v", err)
	}
	if options.MaterializePublicBootstrapMedia && !browsing_mode.Enabled() {
		createdMediaCount, materializeErr := startup.MaterializePublicBootstrapMedia(runtimePaths)
		if materializeErr != nil {
			log.Fatalf("\033[31merror: public bootstrap media materialization failed: %v\033[0m", materializeErr)
		}
		log.Printf(
			"[PUBLIC BOOTSTRAP MEDIA] created %d missing installation storage files; existing operator files were left untouched",
			createdMediaCount,
		)
	}
	additionalLangKeySourceRoots := make([]string, 0, len(options.AdditionalLangKeySourceRoots))
	for _, sourceRoot := range options.AdditionalLangKeySourceRoots {
		resolvedSourceRoot, resolveErr := normalizeRuntimeRoot(
			sourceRoot,
			roots.installationRoot,
		)
		if resolveErr != nil {
			log.Fatalf("Additional language-key source root resolution failed: %v", resolveErr)
		}
		additionalLangKeySourceRoots = append(additionalLangKeySourceRoots, resolvedSourceRoot)
	}
	if err := system_table_tools.ConfigureAdditionalLangKeySourceRoots(additionalLangKeySourceRoots); err != nil {
		log.Fatalf("Additional language-key source root configuration failed: %v", err)
	}
	if err := productidentity.ConfigureApplicationRoot(productRoot); err != nil {
		log.Fatalf("Filterest product identity root configuration failed: %v", err)
	}
	startup.LogApplicationVersion(productRoot)

	port, portError := e_sessions.ResolveHTTPListenPort()
	if portError != nil {
		log.Fatalf("Invalid PORT value %q: must be a number between 1 and 65535", os.Getenv("PORT"))
	}
	if err := e_sessions.SetHTTPListenPort(port); err != nil {
		log.Fatalf("Invalid HTTP listen port %q: %v", port, err)
	}
	portNumber, _ := strconv.Atoi(port)

	environmentType = effectiveEnvironmentType(
		options.BuildEnvironment,
		environmentType,
		backend.EnvironmentType(),
	)
	if options.BuildEnvironment == "prod" {
		log.Println("🔒 Production build detected - running in prod mode (cannot be overridden)")
	} else {
		log.Printf("🔧 Dev build - running in %s mode (ENVIRONMENT_TYPE=%s)", environmentType, os.Getenv("ENVIRONMENT_TYPE"))
	}
	if browsing_mode.Enabled() {
		environmentType = "prod"
	}
	os.Setenv("ENVIRONMENT_TYPE", environmentType)

	if err := backend.ValidateConfig(); err != nil {
		log.Fatalf("Configuration validation failed:\n%v", err)
	}

	e_sessions.InitSessionStore()

	if err := backend.InitDB(); err != nil {
		log.Fatalf("DB-yhteys epäonnistui: %v", err)
	}
	// A stop closes the pools in its own order (shutdown_controller.go);
	// ending.finish closes them only if Run ends without one, and exits with
	// code 1 after a stop that left work unfinished.
	closePools := sync.OnceFunc(backend.CloseDB)
	ending := &runEnding{closePools: closePools, exit: os.Exit}
	defer ending.finish()

	executablePath, err := os.Executable()
	if err != nil {
		log.Fatalf("Executable-polun haku epäonnistui: %v", err)
	}
	executableDirectory := filepath.Dir(executablePath)

	frontendDirectory, err := resolveFrontendDirectory(
		options.FrontendRoot,
		executableDirectory,
		roots.applicationRoot,
	)
	if err != nil {
		log.Fatalf("Frontend directory resolution failed: %v", err)
	}

	auth.InitAuth(frontendDirectory)
	router.RegisterRoutes(frontendDirectory, runtimePaths.StorageRoot)
	for _, extension := range options.FrontendExtensions {
		if err := router.RegisterFrontendDirectory(
			extension.URLPrefix,
			extension.Directory,
		); err != nil {
			log.Fatalf("Frontend extension registration failed: %v", err)
		}
	}
	if browsing_mode.Enabled() {
		if err := browsing_mode.ValidateDatabase(context.Background(), backend.DbAdmin); err != nil {
			log.Fatalf("[BROWSING] source database refused: %v", err)
		}
		// The standby may predate the database's own administrator rule.
		if err := administrator_rule.MatchDatabase(context.Background(), backend.DbAdmin); err != nil {
			log.Fatalf("[BROWSING] administrator rule unavailable: %v", err)
		}
		// The standby may predate the dataset numbers on comments.
		if err := dbutils.MatchRecordIdentity(context.Background(), backend.DbAdmin); err != nil {
			log.Fatalf("[BROWSING] comment dataset identity unavailable: %v", err)
		}
		if err := backend.ValidateRuntimeRolePools(context.Background()); err != nil {
			log.Fatalf("[BROWSING] role pools refused: %v", err)
		}
		if err := router.RegisterStandbyRoutes(backend.Db); err != nil {
			log.Fatalf("[BROWSING] persisted routes unavailable: %v", err)
		}
		backend.EnableRuntimeDatabaseAdmission()
		rate_limiting.InitDevRateLimitingFlag(backend.Db)
		log.Printf("[BROWSING] standby schema %s; administrator rule in the database: %v; comments matched by dataset number: %v; no startup mutations, jobs or integrations", browsing_mode.Schema(), administrator_rule.RuleInDatabase(), dbutils.RecordIdentityInDatabase())
	} else {
		if err := runtime_grants.WithStartupBarrier(context.Background(), backend.DbLifecycle, func() error {
			return runRequiredStartup(requiredStartupSteps(productRoot, options, environmentType))
		}); err != nil {
			log.Fatalf("[STARTUP] required initialization failed; site is not ready: %v", err)
		}
		// A database the K94 migration has not reached keeps the rule written in Go.
		if err := administrator_rule.MatchDatabase(context.Background(), backend.DbAdmin); err != nil {
			log.Fatalf("[STARTUP] administrator rule unavailable: %v", err)
		}
		if !administrator_rule.RuleInDatabase() {
			log.Printf("[STARTUP] warning: the database has no strict administrator rule (migration 20261207009400); using the rule written in Go")
		}
		backend.EnableRuntimeDatabaseAdmission()
		if err := startup.CheckDatabaseVersion(backend.Db, productRoot); err != nil {
			log.Printf("[STARTUP] database version: %v", err)
		}
		rate_limiting.InitDevRateLimitingFlag(backend.Db)
		startRegisteredApps(port, environmentType)
		startup.RunOptionalTasks(productRoot, options.AppDBCompatibilityManifest)

	}

	baseMultiplexer := frontendassets.WithComponentAssetPathGuard(http.DefaultServeMux)
	firewallWrappedHandler := firewall.FirewallHandler(baseMultiplexer)
	securityWrappedHandler := middlewares.WithSecurityHeaders(firewallWrappedHandler)
	wrappedHandler := middlewares.WithCSP(securityWrappedHandler)
	wrappedHandler = router.WithSystemActiveRequestTracking(wrappedHandler)
	wrappedHandler = middlewares.WithStartupRequestBarrier(wrappedHandler)
	wrappedHandler = router.WithSystemAPIDrainGate(wrappedHandler)
	wrappedHandler = middlewares.WithPanicRecovery(wrappedHandler)

	middlewares.InitMaintenanceMode()
	wrappedHandler = middlewares.WithMaintenanceMode(wrappedHandler)
	wrappedHandler = router.WithCustomRootCachePolicy(wrappedHandler)
	if browsing_mode.Enabled() {
		wrappedHandler = browsing_mode.Guard(wrappedHandler, func(ctx context.Context) error { return browsing_mode.ValidateDatabase(ctx, backend.DbAdmin) }, browsing_mode.GuardOptions{Notice: lang.BrowsingUnavailableNotice, Document: router.BrowsingDocumentAllowed})
	}
	if middlewares.IsMaintenanceMode() {
		log.Println("\033[33m⚠ MAINTENANCE MODE ACTIVE — all requests return 503\033[0m")
	}

	if startMillisecondsText := os.Getenv("EASELECT_START_MS"); startMillisecondsText != "" {
		if startMilliseconds, err := strconv.ParseInt(startMillisecondsText, 10, 64); err == nil {
			elapsedMilliseconds := time.Now().UnixMilli() - startMilliseconds
			log.Printf("easelect startup completed in %d ms", elapsedMilliseconds)
		}
	}

	serverAddress := "0.0.0.0:" + port
	// Every request's context derives from requestBase, so a stop that runs
	// out of time can cancel the requests still running.
	requestBase, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()
	server := &http.Server{
		Addr:        serverAddress,
		Handler:     wrappedHandler,
		BaseContext: func(net.Listener) context.Context { return requestBase },
	}

	// The first SIGTERM or SIGINT starts the one ordered stop. Serve returns
	// as soon as it starts, so Run joins it after serving ends; a second
	// signal ends the process at once for a developer who will not wait.
	stop := sync.OnceValue(func() error {
		return stopApplication(processShutdownSteps(server, cancelRequests, closePools), defaultShutdownBudget)
	})
	shutdownChannel := make(chan os.Signal, 2)
	signal.Notify(shutdownChannel, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		signalValue := <-shutdownChannel
		log.Printf("[INFO] Received signal %v — initiating graceful shutdown…", signalValue)
		go func() {
			signalValue := <-shutdownChannel
			log.Printf("[SHUTDOWN] second signal %v: stopping at once without waiting", signalValue)
			os.Exit(1)
		}()
		_ = stop()
	}()

	var serveErr error
	if browsingHTTPSocket != "" {
		listener, cleanup, err := browsing_mode.ListenHTTP(browsingHTTPSocket)
		if err != nil {
			log.Fatalf("[BROWSING] Unix HTTP listener refused: %v", err)
		}
		defer func() {
			if err := cleanup(); err != nil {
				log.Printf("[BROWSING] socket cleanup: %v", err)
			}
		}()
		log.Printf("[BROWSING] HTTP listening on private Unix socket")
		if serveErr = server.Serve(listener); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Printf("[BROWSING] HTTP listener failed: %v", serveErr)
		}
	} else if !backend.ShouldServeWithTLS(environmentType, os.Getenv("FILTEREST_LOCAL_TLS")) {
		log.Printf("[INFO] Server running on port %s (plain HTTP behind nginx TLS-terminator)…", port)
		if externalPort := os.Getenv("APP_PORT"); externalPort != "" && externalPort != port {
			log.Printf("[INFO] External port (Docker mapping): %s", externalPort)
		}
		if serveErr = server.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			fmt.Printf("\033[31mvirhe: %s\033[0m\n", serveErr.Error())
		}
	} else {
		if environmentType != "prod" {
			go func() {
				httpPort := portNumber + 1
				httpAddress := fmt.Sprintf("0.0.0.0:%d", httpPort)
				log.Printf("[INFO] Starting plain HTTP server for webhooks on %s...", httpAddress)
				if err := http.ListenAndServe(httpAddress, wrappedHandler); err != nil {
					log.Printf("Webhook server error: %v", err)
				}
			}()
		}

		certificateFile := os.Getenv("TLS_CERT_FILE")
		if certificateFile == "" {
			certificateFile = "dev-cert.crt"
		}
		keyFile := os.Getenv("TLS_KEY_FILE")
		if keyFile == "" {
			keyFile = "dev-cert.key"
		}

		log.Printf("[INFO] Server running on port %s with direct TLS…", port)
		if externalPort := os.Getenv("APP_PORT"); externalPort != "" && externalPort != port {
			log.Printf("[INFO] External port (Docker mapping): %s → access via https://localhost:%s", externalPort, externalPort)
		}
		if serveErr = server.ListenAndServeTLS(certificateFile, keyFile); serveErr != nil && serveErr != http.ErrServerClosed {
			fmt.Printf("\033[31mvirhe: %s\033[0m\n", serveErr.Error())
		}
	}

	ending.afterServe(serveErr, stop)
	log.Println("[INFO] Server stopped.")
}

// permissionCleanupApprovedByOperator reports whether this start was asked to
// apply the permission cleanup rather than only report on them.
func permissionCleanupApprovedByOperator() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("FILTEREST_APPLY_PERMISSION_CLEANUP"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// runEnding decides how Run ends once its server stops serving.
type runEnding struct {
	closePools func()
	exit       func(code int)
	stopped    bool // a stop ran and closed the pools, or gave up on them
	failed     bool
}

// afterServe joins the stop a signal started, or runs it when serving ended
// for another reason, so admitted work is never left without one. Returning
// before the stop ends would end the process under it, as releases up to
// 9.6.25 did. Serving that ended unexpectedly is a failure too.
func (e *runEnding) afterServe(serveErr error, stop func() error) {
	if !errors.Is(serveErr, http.ErrServerClosed) {
		log.Printf("[SHUTDOWN] serving ended unexpectedly: %v", serveErr)
		e.failed = true
	}
	if err := stop(); err != nil {
		e.failed = true
	}
	e.stopped = true
}

// finish runs last in Run. It closes the pools only when no stop has: a stop
// that gave up on a pool close must not be waited for again here.
func (e *runEnding) finish() {
	if !e.stopped {
		e.closePools()
	}
	if e.failed {
		e.exit(1)
	}
}
