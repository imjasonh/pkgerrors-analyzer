package main

import (
	analyzer "github.com/imjasonh/pkgerrors-analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
