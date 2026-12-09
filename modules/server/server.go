// Copyright © 2026 Harness Inc.
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/harness/cli/v3/pkg/cmdctx"
)

// Local Harness Open Source server lifecycle (flavor=oss).
//
// THIS REPOSITORY CONTAINS NO SERVER. See .planning/PROJECT.md.
//
// The CLI is a client: it speaks to a server. This module gives it the other
// half — the ability to run the free, open-source server (github.com/harness/harness)
// locally, so `harness` is usable without the paid Harness Cloud API.
//
// What this module is NOT: an embedded Harness server. Nothing here listens on
// a port or answers a Harness API call. "server:start" mounts the official
// container (or launches an existing Harness server binary) with a persisted data
// directory, so the server's state survives between invocations — cache saved,
// state recovered. Being "the server of harness/harness" means orchestrating
// that process, not reimplementing it.
//
// Two ways to run the OSS server are supported, in this preference order:
//  1. Docker  — the official image harness/harness (recommended)
//  2. Binary  — an already-built Harness server binary, or HARNESS_SERVER_BIN
//
// We deliberately do NOT embed the server: it is a separate product with its own
// release cycle and would couple two binaries for no benefit.

const (
	defaultPort  = "3000"
	container    = "harness-oss"
	defaultImage = "harness/harness:latest"
	stateDir     = ".harness"
	stateFile    = stateDir + "/server.yaml"
)

// runtime describes how this machine can run the server.
type runtime struct {
	kind string // "docker" | "binary" | ""
	bin  string
}

func detectRuntime() runtime {
	if p, err := exec.LookPath("docker"); err == nil {
		return runtime{kind: "docker", bin: p}
	}
	// HARNESS_SERVER_BIN is the supported name. GITNESS_BIN is still read so an
	// existing script does not break, but nothing in this repository recommends it.
	if env := os.Getenv("HARNESS_SERVER_BIN"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return runtime{kind: "binary", bin: env}
		}
	}
	if env := os.Getenv("GITNESS_BIN"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return runtime{kind: "binary", bin: env}
		}
	}
	for _, cand := range []string{"./harness-server", "./bin/harness-server"} {
		if p, err := exec.LookPath(cand); err == nil {
			return runtime{kind: "binary", bin: p}
		}
	}
	return runtime{}
}

// defaultDataDirFunc returns where the server keeps its state when the caller
// did not choose. It lives under the user's home so it survives `docker rm`,
// `server:stop`, and a reboot — the whole point of a persisted volume.
func defaultDataDirFunc() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".harness/server-data"
	}
	return filepath.Join(home, ".harness", "server-data")
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// startServerHandler implements `execute server:start`.
func startServerHandler(ctx *cmdctx.Ctx) error {
	image := orDefault(cmdctx.GetString(ctx.FlagValues, "image"), defaultImage)
	port := orDefault(cmdctx.GetString(ctx.FlagValues, "port"), defaultPort)
	dataDir := cmdctx.GetString(ctx.FlagValues, "data")

	rt := detectRuntime()
	if rt.kind == "" {
		return fmt.Errorf(`no runtime found to run the Harness Open Source server.

Install one of:
  - Docker (recommended):  https://docs.docker.com/get-docker/
  - a built OSS server:    git clone https://github.com/harness/harness
                           cd harness && go build -o harness-server ./cmd/gitness
                           export HARNESS_SERVER_BIN=$PWD/harness-server

Or point the CLI at an already-running server:
  harness auth login --api-url http://localhost:3000 --api-token <token> --no-validate`)
	}

	fmt.Printf("Runtime: %s (%s)\n", rt.kind, rt.bin)

	if rt.kind == "docker" {
		// Replace a stale container of ours rather than failing on the name clash.
		if _, err := run("docker", "inspect", container); err == nil {
			fmt.Printf("Removendo container existente %s…\n", container)
			_, _ = run("docker", "rm", "-f", container)
		}
		args := []string{"run", "-d", "--name", container, "-p", port + ":3000"}

		// Persistence is not optional. Without a volume the container holds the
		// entire server state in its own filesystem, so removing it (which this
		// command does on every start, to avoid a name clash) silently destroys
		// every space, repository and token. That is the "cache saved" invariant
		// in .planning/PROJECT.md: state must outlive the process.
		if dataDir == "" {
			dataDir = defaultDataDirFunc()
			fmt.Printf("Sem --data: usando o volume %s (o estado sobrevive ao restart)\n", dataDir)
		}
		abs, absErr := filepath.Abs(dataDir)
		if absErr != nil {
			abs = dataDir
		}
		args = append(args, "-v", abs+":/data")
		args = append(args, image)
		fmt.Printf("Subindo %s na porta %s…\n", image, port)
		if out, err := run("docker", args...); err != nil {
			return fmt.Errorf("docker run falhou: %s: %w", out, err)
		}
	} else {
		envFile := cmdctx.GetString(ctx.FlagValues, "env-file")
		if envFile == "" {
			envFile = ".local.env"
		}
		// Detached: the server must outlive this CLI invocation.
		cmd := exec.Command(rt.bin, "server", envFile)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("iniciando %s server %s: %w", rt.bin, envFile, err)
		}
		pid := cmd.Process.Pid
		_ = cmd.Process.Release()
		fmt.Printf("Servidor iniciado (pid %d) com %s\n", pid, envFile)
	}

	url := "http://localhost:" + port
	fmt.Printf("Aguardando %s ficar pronto…\n", url)
	ready := waitReady(url, 90*time.Second)
	if !ready {
		fmt.Printf("Aviso: %s não respondeu em 90s. Veja `harness get server:logs`.\n", url)
	} else {
		fmt.Printf("Pronto: %s\n", url)
	}

	if err := writeState(port, rt.kind, image); err != nil {
		fmt.Printf("Aviso: não consegui gravar %s: %v\n", stateFile, err)
	}
	fmt.Printf(`
Próximos passos:
  harness auth login --api-url %s --api-token <token> --no-validate
  harness list repository

O primeiro token é criado no navegador em %s (cadastro local, sem Cloud).
`, url, url)
	return nil
}

// stopServerHandler implements `execute server:stop`.
func stopServerHandler(ctx *cmdctx.Ctx) error {
	rt := detectRuntime()
	switch rt.kind {
	case "docker":
		out, err := run("docker", "rm", "-f", container)
		if err != nil {
			return fmt.Errorf("parando container %s: %s: %w", container, out, err)
		}
		fmt.Printf("Servidor OSS parado (container %s removido).\n", container)
	case "binary":
		out, err := run("pkill", "-f", "harness-server server")
		if err != nil {
			fmt.Printf("Nenhum processo 'harness-server server' encontrado. %s\n", out)
			return nil
		}
		fmt.Println("Servidor OSS parado.")
	default:
		return fmt.Errorf("nenhum runtime encontrado — nada para parar")
	}
	_ = os.Remove(stateFile)
	return nil
}

// statusServerHandler implements `get server:status`.
func statusServerHandler(ctx *cmdctx.Ctx) error {
	port := orDefault(cmdctx.GetString(ctx.FlagValues, "port"), defaultPort)
	url := "http://localhost:" + port
	rt := detectRuntime()

	runtimeState := "não instalado"
	if rt.kind != "" {
		runtimeState = rt.kind + " (" + rt.bin + ")"
	}
	// State the boundary every time, because this is where the confusion starts:
	// "status" of a server this repository does not contain.
	fmt.Println("Papel:     CLIENT (este repositório não contém servidor Harness)")
	fmt.Printf("Servidor:  harness/harness (Docker)%s\n", func() string {
		if rt.kind == "" {
			return " — não instalado"
		}
		return ""
	}())
	fmt.Printf("Runtime:   %s\n", runtimeState)
	fmt.Printf("Endpoint:  %s\n", url)

	if rt.kind == "docker" {
		out, err := run("docker", "inspect", "-f", "{{.State.Status}}", container)
		if err != nil {
			fmt.Println("Container: ausente")
		} else {
			fmt.Printf("Container: %s\n", out)
		}
	}

	api := probeAPI(url)
	fmt.Printf("API OSS:   %s\n", api)
	if strings.Contains(api, "401") || strings.Contains(api, "405") {
		fmt.Println("           (rota existe — server OSS no ar, exige autenticação)")
	}
	return nil
}

// logsServerHandler implements `get server:logs`.
func logsServerHandler(ctx *cmdctx.Ctx) error {
	lines := orDefault(cmdctx.GetString(ctx.FlagValues, "lines"), "100")
	rt := detectRuntime()
	if rt.kind != "docker" {
		return fmt.Errorf("logs só está disponível com Docker (runtime atual: %q)", rt.kind)
	}
	out, err := run("docker", "logs", "--tail", lines, container)
	if err != nil {
		return fmt.Errorf("lendo logs de %s: %w", container, err)
	}
	fmt.Println(out)
	return nil
}

// probeAPI distinguishes a real OSS API route from the frontend catch-all.
//
// Harness OSS serves the SPA for unknown paths (HTTP 200 text/html), so a plain
// status check is misleading. /api/v1/user answers 401 JSON when the API is up.
// Uses net/http directly: no dependency on curl being installed on the host.
func probeAPI(base string) string {
	code, err := statusOf(base + "/api/v1/user")
	if err != nil {
		return "inacessível (" + err.Error() + ")"
	}
	switch code {
	case http.StatusUnauthorized:
		return "no ar (401 Unauthorized — esperado sem token)"
	case http.StatusMethodNotAllowed:
		return "no ar (405 Method Not Allowed — rota existe)"
	default:
		return fmt.Sprintf("respondeu HTTP %d", code)
	}
}

func statusOf(url string) (int, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url) //nolint:noctx // short-lived readiness probe
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, nil
}

func waitReady(base string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if code, err := statusOf(base + "/api/v1/user"); err == nil && code == http.StatusUnauthorized {
			return true
		}
		time.Sleep(2 * time.Second)
	}
	return false
}

func writeState(port, kind, image string) error {
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	body := fmt.Sprintf("port: %q\nruntime: %q\nimage: %q\nurl: %q\nflavor: oss\n",
		port, kind, image, "http://localhost:"+port)
	return os.WriteFile(stateFile, []byte(body), 0o644)
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
