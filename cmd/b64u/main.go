package main

import (
	"bufio"
	"fmt"
	"os"

	"b64u"
)

func main() {
	decode := false
	for _, a := range os.Args[1:] {
		if a == "-d" {
			decode = true
		}
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if decode {
			out, err := b64u.Decode(line)
			if err != nil {
				fmt.Fprintf(os.Stderr, "decode error: %v\n", err)
				continue
			}
			fmt.Println(out)
		} else {
			fmt.Println(b64u.Encode(line))
		}
	}
}
