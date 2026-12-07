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

const version = "0.3.0-mvp"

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

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	rootDir := fs.String("root", "./data", "NetGate runtime root directory")
	listenAddr := fs.String("listen", "127.0.0.1:8080", "HTTP listen address")
	caddyBin := fs.String("caddy-bin", "", "Path to upstream caddy binary (optional)")
	natterBin := fs.String("natter-bin", "", "Path to upstream natter.py script (optional)")
	ddnsBin := fs.String("ddns-bin", "", "Path to upstream ddns-go binary (optional)")
	reloadCaddy := fs.Bool("reload-caddy", false, "Invoke caddy reload after atomic Caddyfile swap")
	zoneName := fs.String("zone", "example.com", "Primary DNS zone name")
	netIface := fs.String("iface", "eth0", "Network interface for local IPv6 DDNS")
	seedDemo := fs.Bool("seed-demo", false, "Seed sanitized demo records if database is empty")
	_ = fs.Parse(args)

	dbPath := filepath.Join(*rootDir, "netgate.db")
	genDir := filepath.Join(*rootDir, "gen")
	caddyDataDir := filepath.Join(*rootDir, "caddy")
	backupDir := filepath.Join(*rootDir, "backup")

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

	cm := caddy.NewManager(genDir, *caddyBin, *zoneName, *reloadCaddy)
	if proxies, err := st.ListProxies(time.Now()); err == nil {
		if _, err := cm.Apply(proxies, time.Now()); err != nil {
			log.Printf("initial caddy render warning: %v", err)
		}
	}

	cfToken := os.Getenv("CF_API_TOKEN")
	cfCli := cloudflare.NewClient(cfToken)
	dm := ddns.NewManager(genDir, ddns.Config{
		NetInterface: *netIface,
		Domains:      []string{"*." + *zoneName, "*.ipv6." + *zoneName},
		CFToken:      cfToken,
	})
	if err := dm.Apply(); err != nil {
		log.Printf("initial ddns-go render warning: %v", err)
	}
	proc := pipeline.NewProcessor(st, cfCli, *zoneName)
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
		ZoneName:     *zoneName,
		AdminToken:   os.Getenv("NETGATE_ADMIN_TOKEN"),
		HookToken:    os.Getenv("NETGATE_HOOK_TOKEN"),
		Store:        st,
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
