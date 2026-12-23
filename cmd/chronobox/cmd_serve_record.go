package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/cheranrajamanikam/ChronoBox/internal/api"
	"github.com/cheranrajamanikam/ChronoBox/internal/bundle"
	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
	"github.com/cheranrajamanikam/ChronoBox/internal/sandbox"
	"github.com/cheranrajamanikam/ChronoBox/pkg/types"
)

// extraBundleLoader is populated when embedded bundles are registered (bundles/embed.go).
var extraBundleLoader func(reg *api.BundleRegistry) error

// extraSPAHandler is populated when built web/dist is embedded via go:embed.
var extraSPAHandler http.Handler

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "HTTP API & Studio UI listen address")
	otlpAddr := fs.String("otlp-addr", ":4318", "OTLP/HTTP JSON trace receiver address")
	dataDir := fs.String("data-dir", ".chronobox", "Directory for uploaded/recorded .cbox bundles")
	if err := fs.Parse(args); err != nil {
		return err
	}

	reg := api.NewBundleRegistry(*dataDir)
	defer reg.Close()

	if extraBundleLoader != nil {
		if err := extraBundleLoader(reg); err != nil {
			fmt.Fprintf(os.Stderr, "warning: loading embedded bundles: %v\n", err)
		}
	}
	loadLocalBundles(*dataDir, reg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rec := otel.NewReceiver(otel.ReceiverConfig{Addr: *otlpAddr})
	if err := rec.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "warning: OTLP receiver on %s unavailable: %v\n", *otlpAddr, err)
	} else {
		fmt.Printf("OTLP/HTTP receiver listening on %s/v1/traces\n", rec.Addr())
		defer func() {
			shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = rec.Shutdown(shutCtx)
		}()
	}

	var opts []api.ServerOption
	if extraSPAHandler != nil {
		opts = append(opts, api.WithSPAHandler(extraSPAHandler))
	}
	srv := api.NewServer(reg, opts...)
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("ChronoBox Studio & API listening on http://localhost%s (%d bundles loaded, $0 key mode)\n",
		*addr, len(reg.ListMeta()))

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	err := httpSrv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func cmdRecord(args []string) error {
	fs := flag.NewFlagSet("record", flag.ContinueOnError)
	bundleID := fs.String("id", "recorded-run", "Bundle identifier")
	outPath := fs.String("out", "", "Output .cbox file path (defaults to <id>.cbox)")
	workDir := fs.String("workdir", ".", "Sandbox working directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cmdArgs := fs.Args()
	if len(cmdArgs) == 0 {
		if runtime.GOOS == "windows" {
			cmdArgs = []string{"cmd", "/c", "echo ChronoBox recorded step"}
		} else {
			cmdArgs = []string{"sh", "-c", "echo ChronoBox recorded step"}
		}
	}

	path := *outPath
	if path == "" {
		path = *bundleID + ".cbox"
	}

	tp, err := otel.NewTraceParent()
	if err != nil {
		return err
	}
	runner := sandbox.NewLocalRunner(*workDir)
	res, err := runner.Run(context.Background(), sandbox.RunSpec{
		StepIndex:   1,
		Command:     cmdArgs[0],
		Args:        cmdArgs[1:],
		WorkDir:     *workDir,
		TraceParent: tp,
	})
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	w, err := bundle.Create(path, types.BundleMeta{
		ID:              *bundleID,
		Title:           "Recorded Run: " + *bundleID,
		AgentName:       "cli-recorder",
		Model:           "local-sandbox",
		Provider:        "chronobox",
		FailureCategory: "none",
		Severity:        "info",
		ExitStatus:      fmt.Sprintf("exit %d", res.Record.ExitCode),
		CreatedAt:       now,
	})
	if err != nil {
		return err
	}
	defer w.Close()

	cas := bundle.NewBlobStore(w.DB())
	snap, _ := bundle.SnapshotDirectory(*workDir, 1, cas)
	sp := types.Span{
		TraceID:       tp.TraceID,
		SpanID:        tp.SpanID,
		StepIndex:     1,
		Name:          "execute_tool " + cmdArgs[0],
		OperationName: otel.OpExecuteTool,
		Kind:          "CLIENT",
		StartTime:     res.Record.Timestamp,
		EndTime:       res.Record.Timestamp.Add(time.Duration(res.Record.DurationMS) * time.Millisecond),
		DurationMS:    float64(res.Record.DurationMS),
		StatusCode:    "OK",
		Attributes: map[string]any{
			otel.AttrOperationName:  otel.OpExecuteTool,
			otel.AttrToolType:       otel.ToolTypeCommand,
			otel.AttrCommandName:    cmdArgs[0],
			otel.AttrCommandExitCode: res.Record.ExitCode,
		},
	}
	if res.Record.ExitCode != 0 {
		sp.StatusCode = "ERROR"
	}

	st := types.Step{
		Index:         1,
		Timestamp:     res.Record.Timestamp,
		Operation:     otel.OpExecuteTool,
		AgentName:     "cli-recorder",
		Model:         "local-sandbox",
		PromptHash:    bundle.HashBytes([]byte(cmdArgs[0])),
		InputSummary:  cmdArgs[0],
		OutputSummary: res.Record.Stdout,
		ToolName:      cmdArgs[0],
		ExitCode:      res.Record.ExitCode,
		Status:        "ok",
		DurationMS:    res.Record.DurationMS,
		FSRoot:        snap.RootHash,
		TraceID:       tp.TraceID,
		SpanID:        tp.SpanID,
	}
	if res.Record.ExitCode != 0 {
		st.Status = "error"
	}

	sealed, err := w.AppendStep(st, []types.Span{sp}, []types.ExecRecord{res.Record}, nil, &snap, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Recorded %s (1 step, Merkle head: %s)\n", path, sealed.MerkleHash[:16])
	return nil
}

func loadLocalBundles(dir string, reg *api.BundleRegistry) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".cbox" {
			continue
		}
		if r, err := bundle.Open(filepath.Join(dir, e.Name())); err == nil {
			if err := reg.Register(r); err != nil {
				_ = r.Close()
			}
		}
	}
}
