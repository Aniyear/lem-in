package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"text/template/parse"
)

func main() {

	quiet := flag.Bool("quiet", false, "quiet mode: dont show input values")
	verify := flag.Bool("verify", false, "verify mode: verify results after simulation")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <input-file>\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	inputPath := flag.Arg(0)
	file, err := os.Open(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot open input file %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	defer file.Close()

	given, err := parse.Parse(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot parse input file %s: %v\n", inputPath, err)
		os.Exit(1)
	}

}
