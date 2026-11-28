//go:build !unix

package main

import "os"

func captureStderr(*os.File) {}
