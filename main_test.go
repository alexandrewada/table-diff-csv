package main

import (
	"os"
	"strings"
	"testing"
)

func init() { _ = os.DevNull; _ = strings.TrimSpace }

func TestProcess(t *testing.T){ out,_:=Process("a\nb\n===\nb\nc"); if !strings.Contains(out,"onlyA"){t.Fatal(out)} }
