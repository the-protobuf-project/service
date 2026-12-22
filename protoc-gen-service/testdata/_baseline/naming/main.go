// Command naming prints, for every identifier of the protos named on the
// command line, what protokit v1.4.3's naming functions make of it.
//
//	naming -I DIR... -o naming.json FILE.proto...
//
// The files are paths below the -I directories. Every identifier is a
// package (whole and by segment), file (path, base, stem), message, field,
// enum, enum value, service, method, resource type (whole and by part),
// singular, plural, or pattern (whole and by segment, variables bare).
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/bufbuild/protocompile"
	"github.com/the-protobuf-project/protokit/naming"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(s string) error { *l = append(*l, s); return nil }

func main() {
	var inc list
	flag.Var(&inc, "I", "import directory")
	out := flag.String("o", "naming.json", "output file")
	flag.Parse()
	c := protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{ImportPaths: inc})}
	files, err := c.Compile(context.Background(), flag.Args()...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ids := map[string]bool{}
	add := func(s string) {
		if s != "" {
			ids[s] = true
		}
	}
	for _, f := range files {
		collect(f, add)
	}
	var in []string
	for s := range ids {
		in = append(in, s)
	}
	sort.Strings(in)
	funcs := map[string]func(string) string{
		"SnakeCase": naming.SnakeCase, "PascalGo": naming.PascalGo, "Pluralize": naming.Pluralize,
		"CamelFirst": naming.CamelFirst, "GoPackage": naming.GoPackage,
	}
	res := map[string][][2]string{}
	for name, fn := range funcs {
		seen := map[string]bool{}
		inputs := append([]string(nil), in...)
		if name == "Pluralize" {
			// Pluralize takes a snake name: also give it what SnakeCase makes.
			for _, s := range in {
				inputs = append(inputs, naming.SnakeCase(s))
			}
		}
		pairs := [][2]string{}
		for _, s := range inputs {
			if !seen[s] {
				seen[s] = true
				pairs = append(pairs, [2]string{s, fn(s)})
			}
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i][0] < pairs[j][0] })
		res[name] = pairs
	}
	var buf bytes.Buffer
	if err := writeSorted(&buf, res, funcs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
