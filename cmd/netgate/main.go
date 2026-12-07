package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/yyhoworks/netgate/internal/api"
	"github.com/yyhoworks/netgate/internal/caddy"
	"github.com/yyhoworks/netgate/internal/ddns"
	"github.com/yyhoworks/netgate/internal/integration/cloudflare"
	"github.com/yyhoworks/netgate/internal/pipeline"
	"github.com/yyhoworks/netgate/internal/store"
	"github.com/yyhoworks/netgate/internal/updater"
	webui "github.com/yyhoworks/netgate/web"
)

var version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		runServe(os.Args[2:])
		return
	}

	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Printf("netgate %s\n", version)
		return
	}
	runServe(os.Args[1:])
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	rootDir := fs.String("root", envOrDefault("NETGATE_ROOT", "./data"), "NetGate runtime root directory")
	listenAddr := fs.String("listen", envOrDefault("NETGATE_LISTEN", "127.0.0.1:8080"), "HTTP listen address")
	caddyBin := fs.String("caddy-bin", envOrDefault("NETGATE_CADDY_BIN", ""), "Path to upstream caddy binary (optional)")
	natterBin := fs.String("natter-bin", envOrDefault("NETGATE_NATTER_BIN", ""), "Path to upstream natter.py script (optional)")
	ddnsBin := fs.String("ddns-bin", envOrDefault("NETGATE_DDNS_BIN", ""), "Path to upstream ddns-go binary (optional)")
	reloadCaddy := fs.Bool("reload-caddy", os.Getenv("NETGATE_RELOAD_CADDY") == "true", "Invoke caddy reload after atomic Caddyfile swap")
	zoneName := fs.String("zone", envOrDefault("NETGATE_ZONE", "example.com"), "Primary DNS zone name")
	netIface := fs.String("iface", envOrDefault("NETGATE_IFACE", "eth0"), "Network interface for local IPv6 DDNS")
	seedDemo := fs.Bool("seed-demo", os.Getenv("NETGATE_SEED_DEMO") == "true", "Seed sanitized demo records if database is empty")
	_ = fs.Parse(args)

	dbPath := filepath.Join(*rootDir, "netgate.db")
	genDir := filepath.Join(*rootDir, "gen")
	caddyDataDir := filepath.Join(*rootDir, "caddy")
	backupDir := filepath.Join(*rootDir, "backup")
	vault := store.OpenSecretVault(filepath.Join(*rootDir, "secrets.env"))

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	if *seedDemo {
		if err := st.SeedDemoIfEmpty(time.Now()); err != nil {
			log.Fatalf("seed demo: %v", err)
		}
	}

	// Prefer UI-saved settings in SQLite if user configured them in WebUI
	effectiveZone := *zoneName
	effectiveIface := *netIface
	savedCfg, savedErr := st.GetSettings()
	if savedErr == nil {
		if savedCfg.ZoneName != "" && savedCfg.ZoneName != "example.com" {
			effectiveZone = savedCfg.ZoneName
		}
		if savedCfg.NetInterface != "" && savedCfg.NetInterface != "eth0" {
			effectiveIface = savedCfg.NetInterface
		}
	}

	cm := caddy.NewManager(genDir, *caddyBin, effectiveZone, *reloadCaddy)
	if savedErr == nil {
		cm.UpdateOptions(caddy.RenderOptions{
			AcmeEmail:     savedCfg.AcmeEmail,
			WildcardHosts: savedCfg.CertDomains,
			Ports:         savedCfg.ListenPorts,
		})
	}
	if proxies, err := st.ListProxies(time.Now()); err == nil {
		if _, err := cm.Apply(proxies, time.Now()); err != nil {
			log.Printf("initial caddy render warning: %v", err)
		}
	}

	cfToken := vault.Get("CF_API_TOKEN")
	cfCli := cloudflare.NewClient(cfToken)
	ddnsCfg := ddns.Config{
		NetInterface: effectiveIface,
		Domains:      []string{"*." + effectiveZone, "*.ipv6." + effectiveZone},
		CFToken:      cfToken,
	}
	if savedErr == nil {
		ddnsCfg = ddns.Config{
			NetInterface: effectiveIface,
			CFToken:      cfToken,
			TTL:          savedCfg.DdnsTtl,
			IPv6Enabled:  savedCfg.DdnsIpv6Enabled,
			IPv6GetType:  savedCfg.DdnsIpv6GetType,
			IPv6URL:      savedCfg.DdnsIpv6Url,
			IPv6Reg:      savedCfg.DdnsIpv6Reg,
			IPv6Domains:  savedCfg.DdnsIpv6Domains,
			IPv4Enabled:  savedCfg.DdnsIpv4Enabled,
			IPv4GetType:  savedCfg.DdnsIpv4GetType,
			IPv4URL:      savedCfg.DdnsIpv4Url,
			IPv4Domains:  savedCfg.DdnsIpv4Domains,
		}
	}
	dm := ddns.NewManager(genDir, ddnsCfg)
	if err := dm.Apply(); err != nil {
		log.Printf("initial ddns-go render warning: %v", err)
	}
	proc := pipeline.NewProcessor(st, cfCli, effectiveZone)
	bm := updater.NewBackupManager(backupDir, genDir, version, st)
	em := updater.NewEngineManager(updater.EnginePaths{
		Caddy:  *caddyBin,
		Natter: *natterBin,
		DdnsGo: *ddnsBin,
	}, backupDir)

	staticFS, err := webui.DistFS()
	if err != nil {
		log.Fatalf("load embedded webui: %v", err)
	}

	srv := api.NewServer(api.ServerOptions{
		Version:      version,
		ZoneName:     effectiveZone,
		AdminToken:   os.Getenv("NETGATE_ADMIN_TOKEN"),
		HookToken:    os.Getenv("NETGATE_HOOK_TOKEN"),
		Store:        st,
		Secrets:      vault,
		Caddy:        cm,
		Ddns:         dm,
		Cloudflare:   cfCli,
		Pipeline:     proc,
		Backups:      bm,
		Engines:      em,
		CaddyDataDir: caddyDataDir,
		StaticFS:     staticFS,
	})
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go srv.StartExpiryWatcher(ctx)

	httpSrv := &http.Server{
		Addr:              *listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutCancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	log.Printf("NetGate %s listening on http://%s (root=%s)", version, *listenAddr, *rootDir)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server error: %v", err)
	}
}
