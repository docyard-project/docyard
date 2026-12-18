//go:build cgo

package main

// CGO ABI shim for the in-process bindings (Python ctypes, Node koffi, Rust).
//
// docyard_extract takes a NUL-terminated path to a docyard.toml and returns a
// NUL-terminated JSON string ([]schema.File on success, {"error":"..."} on
// failure). The caller owns the returned pointer and must release it with
// docyard_free.
//
// docyard_run runs the docyard command line with argc arguments (without a
// program name), writing to the process's standard streams, and returns the
// exit status.

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"os"
	"unsafe"

	"github.com/docyard-project/docyard/packages/docyard/internal/cli"
	"github.com/docyard-project/docyard/packages/docyard/internal/proc"
	"github.com/docyard-project/docyard/packages/docyard/internal/run"
)

//export docyard_extract
func docyard_extract(configPath *C.char) *C.char {
	if configPath == nil {
		return C.CString(`{"error":"docyard_extract: nil configPath"}`)
	}
	files, err := run.ExtractAll(C.GoString(configPath))
	if err != nil {
		b, _ := json.Marshal(map[string]string{"error": err.Error()})
		return C.CString(string(b))
	}
	b, err := json.Marshal(files)
	if err != nil {
		return C.CString(`{"error":"docyard_extract: marshal failed"}`)
	}
	return C.CString(string(b))
}

//export docyard_free
func docyard_free(p *C.char) { C.free(unsafe.Pointer(p)) }

//export docyard_run
func docyard_run(argc C.int, argv **C.char) C.int {
	// The command line, run from another program's binary: its programs end
	// with it as they do for the docyard binary. Afterwards, and in
	// docyard_extract, signals are left to the program that loads the
	// library.
	proc.Supervise()
	defer proc.Unsupervise()
	var args []string
	if argc > 0 && argv != nil {
		for _, arg := range unsafe.Slice(argv, int(argc)) {
			args = append(args, C.GoString(arg))
		}
	}
	return C.int(cli.Run(args, os.Stdout, os.Stderr))
}
