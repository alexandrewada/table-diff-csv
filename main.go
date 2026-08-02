package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sort"

)

func main() {
	flag.Usage = func() { fmt.Fprintf(os.Stderr, "table-diff-csv — Diff two CSV blobs separated by \n===\n\n") }
	flag.Parse()
	var in string
	if flag.NArg() > 0 { in = strings.Join(flag.Args(), " ") } else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		in = string(b)
	}
	out, err := Process(strings.TrimSpace(in))
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(out)
}

func Process(in string) (string, error) {
	parts:=strings.Split(in,"\n===\n"); if len(parts)!=2{return "",fmt.Errorf("a===b")}
	A:=map[string]struct{}{}; B:=map[string]struct{}{}
	for _,l:=range strings.Split(parts[0],"\n"){ l=strings.TrimSpace(l); if l!=""{A[l]=struct{}{}} }
	for _,l:=range strings.Split(parts[1],"\n"){ l=strings.TrimSpace(l); if l!=""{B[l]=struct{}{}} }
	var onlyA,onlyB []string
	for k:=range A{ if _,ok:=B[k]; !ok{onlyA=append(onlyA,k)} }
	for k:=range B{ if _,ok:=A[k]; !ok{onlyB=append(onlyB,k)} }
	sort.Strings(onlyA); sort.Strings(onlyB)
	return fmt.Sprintf("onlyA=%v\nonlyB=%v", onlyA, onlyB), nil
}
