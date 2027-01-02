// Command serve shows the website and the docs of this working tree at one local address: go run ./scripts/serve
//
// Both follow the files. The browser shows a change to the docs by itself, and one to the website after a
// reload. Only this computer can open the address.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// settings are what docs/hugo/build.sh adds to hugo.yaml for a version, here for the working tree alone.
const settings = `menu:
  main:
    - {name: Docs, pageRef: /, weight: 1}
    - {name: Search, weight: 2, params: {type: search}}
    - {name: Theme, weight: 3, params: {type: theme-toggle}}
    - {name: GitHub, weight: 4, url: "https://github.com/carlisia/rex-proj", params: {icon: github}}
cascade:
  type: docs
params:
  versions: [/docs/]
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "serve:", err)
		os.Exit(1)
	}
}

func run() error {
	build, err := os.ReadFile("docs/hugo/build.sh")
	if err != nil {
		return fmt.Errorf("run it in the main folder of the repository: %w", err)
	}
	hugo := regexp.MustCompile(`(?m)^hugo=(\S+)$`).FindSubmatch(build) // the one place that has its version
	if hugo == nil {
		return errors.New("docs/hugo/build.sh names no version of Hugo")
	}
	out, err := net.Listen("tcp", "127.0.0.1:8000")
	if err != nil { // another program has it
		if out, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return err
		}
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	docs := free.Addr().String()
	_ = free.Close()
	_, port, _ := net.SplitHostPort(docs)
	_, own, _ := net.SplitHostPort(out.Addr().String())
	address := "http://localhost:" + own

	tmp, err := os.MkdirTemp("", "rex-proj-serve")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	config := filepath.Join(tmp, "serve.yaml")
	if err := os.WriteFile(config, []byte(settings), 0o600); err != nil {
		return err
	}

	stop, done := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer done()
	fmt.Println("Building the docs. The first time, Go also downloads and builds Hugo, which takes longer.")
	cmd := exec.Command("go", "run", string(hugo[1]), "server", "--noBuildLock", "--renderToMemory",
		"--config", "hugo.yaml,"+config, "--contentDir", "../guide",
		"--baseURL", address+"/docs/", "--appendPort=false", "--port", port, "--liveReloadPort", port)
	cmd.Dir, cmd.Stderr = "docs/hugo", os.Stderr // its errors, without what it says of each build
	// "go run" passes no signal on, so Hugo ends with the group that it shares with it.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 2)
	go func() { ended <- fmt.Errorf("the docs stopped: %v", cmd.Wait()) }()
	defer func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }()

	server := &http.Server{Handler: handler("site", docs), ReadHeaderTimeout: time.Minute}
	go func() { ended <- server.Serve(out) }()
	go func() {
		for stop.Err() == nil {
			if page, err := http.Get("http://" + docs + "/docs/"); err == nil {
				_ = page.Body.Close()
				fmt.Printf("\n  Website  %s\n  Docs     %s/docs/\n\nPress Ctrl+C to stop.\n", address, address)
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
	select {
	case err := <-ended:
		return err
	case <-stop.Done():
		return nil
	}
}

// handler serves the files of the website, and the docs from the address of Hugo. There is one version of
// the docs here, which the links to main find too.
func handler(site, docs string) http.Handler {
	files := http.FileServer(http.Dir(site))
	hugo := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: docs})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // or a reload could show the last version
		switch path := r.URL.Path; {
		case strings.HasPrefix(path, "/docs/main/"):
			http.Redirect(w, r, "/docs/"+strings.TrimPrefix(path, "/docs/main/"), http.StatusFound)
		case path == "/docs" || strings.HasPrefix(path, "/docs/"):
			hugo.ServeHTTP(w, r)
		default:
			files.ServeHTTP(w, r)
		}
	})
}
