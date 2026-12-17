// Copyright 2026 Christopher O'Connell
// SPDX-License-Identifier: Apache-2.0

// Command gpu-export writes a resolved semantic graph as JSON to stdout.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/jwriteclub/prudence/internal/gpuexport"
	"github.com/jwriteclub/prudence/internal/modulegraph"
	"github.com/jwriteclub/prudence/internal/standard"
)

const usage = "usage: gpu-export [-unapplied-overrides] [-lib DIR]... MODULE.tla MODEL.cfg"

// libraryDirs is the repeatable -lib flag: directories searched, in order, for a module that is neither beside the
// root module nor a standard module. A module found in none of them comes from the bundled CommunityModules release
// (internal/community) or the bundled tlapm modules (internal/tlapm); one that is not there either is refused by name.
type libraryDirs []string

func (l *libraryDirs) String() string { return strings.Join(*l, string(os.PathListSeparator)) }

func (l *libraryDirs) Set(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	*l = append(*l, dir)
	return nil
}

// readModule reads name.tla from the first of dirs that has it; fs.ErrNotExist when none does.
func readModule(dirs []string, name string) (modulegraph.Input, error) {
	filename := name + ".tla"
	for _, dir := range dirs {
		data, err := read(filepath.Join(dir, filename), gpuexport.MaxSourceBytes)
		if err == nil {
			return modulegraph.Input{Path: filename, Text: data}, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return modulegraph.Input{}, err
		}
	}
	return modulegraph.Input{}, fmt.Errorf("module %q: %w", name, fs.ErrNotExist)
}

func read(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes", path, limit)
	}
	return data, err
}
func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("gpu-export", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	opts := gpuexport.Options{CommunityModules: true}
	flags.BoolVar(&opts.KeepOverridesUnapplied, "unapplied-overrides", false, "leave the graph as parsed and send cfg overrides only as records")
	var libs libraryDirs
	flags.Var(&libs, "lib", "a library directory searched after the root's directory and the standard modules (repeatable)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%s: %w", usage, err)
	}
	args = flags.Args()
	if len(args) != 2 {
		return errors.New(usage)
	}
	path := args[0]
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	if !strings.EqualFold(ext, ".tla") {
		return fmt.Errorf("expected .tla module file")
	}
	src, err := read(path, gpuexport.MaxSourceBytes)
	if err != nil {
		return err
	}
	cfg, err := read(args[1], gpuexport.MaxConfigBytes)
	if err != nil {
		return err
	}
	root := modulegraph.Input{FileName: strings.TrimSuffix(base, ext), Path: base, Text: src}
	resolve := func(ctx context.Context, name string) (modulegraph.Input, error) {
		if err := ctx.Err(); err != nil {
			return modulegraph.Input{}, err
		}
		filename := name + ".tla"
		if filename != filepath.Base(filename) {
			return modulegraph.Input{}, fmt.Errorf("invalid module name %q", name)
		}
		// TLC's order with the libraries on its class path after tla2tools.jar: the root's directory, the standard
		// modules (ExportWith's fallback), then each -lib directory.
		in, err := readModule([]string{filepath.Dir(path)}, name)
		if !errors.Is(err, fs.ErrNotExist) || standard.Lookup(name) != nil {
			return in, err
		}
		return readModule(libs, name)
	}
	doc, err := gpuexport.ExportWith(ctx, root, resolve, filepath.Base(args[1]), cfg, opts)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(doc)
}
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
