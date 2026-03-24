package analyzer_test

import (
	"testing"

	analyzer "github.com/imjasonh/pkgerrors-analyzer"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestBasic(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "basic")
}

func TestErrorf(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "errorf")
}

func TestWrap(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "wrap")
}

func TestWithMessage(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "withmessage")
}

func TestWithStack(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "withstack")
}

func TestCause(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "cause")
}

func TestMixed(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "mixed")
}

func TestRenamed(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "renamed")
}

func TestNonLiteral(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.RunWithSuggestedFixes(t, testdata, analyzer.Analyzer, "nonliteral")
}
