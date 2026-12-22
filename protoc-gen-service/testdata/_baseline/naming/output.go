package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// writeSorted writes {"Func":[["in","out"],...],...} with the functions in
// alphabetical order, one pair per line.
func writeSorted(buf *bytes.Buffer, res map[string][][2]string, funcs map[string]func(string) string) error {
	var names []string
	for n := range funcs {
		names = append(names, n)
	}
	sort.Strings(names)
	buf.WriteString("{\n")
	for i, n := range names {
		fmt.Fprintf(buf, "%q: [\n", n)
		for j, p := range res[n] {
			b, err := marshal(p[:])
			if err != nil {
				return err
			}
			sep := ","
			if j == len(res[n])-1 {
				sep = ""
			}
			fmt.Fprintf(buf, "  %s%s\n", b, sep)
		}
		sep := ","
		if i == len(names)-1 {
			sep = ""
		}
		fmt.Fprintf(buf, "]%s\n", sep)
	}
	buf.WriteString("}\n")
	return nil
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(b.Bytes()), nil
}
