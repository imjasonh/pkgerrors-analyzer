package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// sourceText returns the source code for an AST node.
func sourceText(pass *analysis.Pass, start, end token.Pos) string {
	file := pass.Fset.File(start)
	if file == nil {
		return ""
	}
	content, err := pass.ReadFile(file.Name())
	if err != nil {
		return ""
	}
	return string(content[file.Offset(start):file.Offset(end)])
}

// diagSimple handles functions that just need an import swap (New, Unwrap, Is, As).
func diagSimple(pass *analysis.Pass, call *ast.CallExpr, replacement string, funcName string) *analysis.Diagnostic {
	sel := call.Fun.(*ast.SelectorExpr)

	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: fmt.Sprintf("use %s instead of pkg/errors.%s", replacement, funcName),
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: fmt.Sprintf("Replace with %s", replacement),
			TextEdits: []analysis.TextEdit{{
				Pos:     sel.X.Pos(),
				End:     sel.Sel.End(),
				NewText: []byte(replacement),
			}},
		}},
	}
}

// diagErrorf handles errors.Errorf -> fmt.Errorf.
func diagErrorf(pass *analysis.Pass, call *ast.CallExpr) *analysis.Diagnostic {
	sel := call.Fun.(*ast.SelectorExpr)

	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "use fmt.Errorf instead of pkg/errors.Errorf",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Replace with fmt.Errorf",
			TextEdits: []analysis.TextEdit{{
				Pos:     sel.X.Pos(),
				End:     sel.Sel.End(),
				NewText: []byte("fmt.Errorf"),
			}},
		}},
	}
}

// diagWrap handles errors.Wrap(err, msg) -> fmt.Errorf("msg: %w", err).
func diagWrap(pass *analysis.Pass, call *ast.CallExpr) *analysis.Diagnostic {
	if len(call.Args) != 2 {
		return nil
	}

	errArg := sourceText(pass, call.Args[0].Pos(), call.Args[0].End())
	msgArg := call.Args[1]

	var replacement string
	if lit, ok := msgArg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		s, err := strconv.Unquote(lit.Value)
		if err == nil {
			replacement = fmt.Sprintf("fmt.Errorf(%s, %s)", strconv.Quote(s+": %w"), errArg)
		}
	}
	if replacement == "" {
		msgText := sourceText(pass, msgArg.Pos(), msgArg.End())
		replacement = fmt.Sprintf(`fmt.Errorf("%%s: %%w", %s, %s)`, msgText, errArg)
	}

	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "use fmt.Errorf with %w instead of pkg/errors.Wrap",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Replace with fmt.Errorf",
			TextEdits: []analysis.TextEdit{{
				Pos:     call.Pos(),
				End:     call.End(),
				NewText: []byte(replacement),
			}},
		}},
	}
}

// diagWrapf handles errors.Wrapf(err, fmt, args...) -> fmt.Errorf(fmt+": %w", args..., err).
func diagWrapf(pass *analysis.Pass, call *ast.CallExpr) *analysis.Diagnostic {
	if len(call.Args) < 2 {
		return nil
	}

	errArg := sourceText(pass, call.Args[0].Pos(), call.Args[0].End())
	fmtArg := call.Args[1]

	lit, ok := fmtArg.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		// Non-literal format string: report but don't auto-fix.
		return &analysis.Diagnostic{
			Pos:     call.Pos(),
			End:     call.End(),
			Message: "use fmt.Errorf with %w instead of pkg/errors.Wrapf",
		}
	}

	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return nil
	}

	var args []string
	for _, arg := range call.Args[2:] {
		args = append(args, sourceText(pass, arg.Pos(), arg.End()))
	}
	args = append(args, errArg)

	replacement := fmt.Sprintf("fmt.Errorf(%s, %s)", strconv.Quote(s+": %w"), strings.Join(args, ", "))

	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "use fmt.Errorf with %w instead of pkg/errors.Wrapf",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Replace with fmt.Errorf",
			TextEdits: []analysis.TextEdit{{
				Pos:     call.Pos(),
				End:     call.End(),
				NewText: []byte(replacement),
			}},
		}},
	}
}

// diagWithMessage handles errors.WithMessage(err, msg) -> fmt.Errorf("msg: %w", err).
func diagWithMessage(pass *analysis.Pass, call *ast.CallExpr) *analysis.Diagnostic {
	if len(call.Args) != 2 {
		return nil
	}

	errArg := sourceText(pass, call.Args[0].Pos(), call.Args[0].End())
	msgArg := call.Args[1]

	var replacement string
	if lit, ok := msgArg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		s, err := strconv.Unquote(lit.Value)
		if err == nil {
			replacement = fmt.Sprintf("fmt.Errorf(%s, %s)", strconv.Quote(s+": %w"), errArg)
		}
	}
	if replacement == "" {
		msgText := sourceText(pass, msgArg.Pos(), msgArg.End())
		replacement = fmt.Sprintf(`fmt.Errorf("%%s: %%w", %s, %s)`, msgText, errArg)
	}

	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "use fmt.Errorf with %w instead of pkg/errors.WithMessage",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Replace with fmt.Errorf",
			TextEdits: []analysis.TextEdit{{
				Pos:     call.Pos(),
				End:     call.End(),
				NewText: []byte(replacement),
			}},
		}},
	}
}

// diagWithMessagef handles errors.WithMessagef(err, fmt, args...) -> fmt.Errorf(fmt+": %w", args..., err).
func diagWithMessagef(pass *analysis.Pass, call *ast.CallExpr) *analysis.Diagnostic {
	if len(call.Args) < 2 {
		return nil
	}

	errArg := sourceText(pass, call.Args[0].Pos(), call.Args[0].End())
	fmtArg := call.Args[1]

	lit, ok := fmtArg.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return &analysis.Diagnostic{
			Pos:     call.Pos(),
			End:     call.End(),
			Message: "use fmt.Errorf with %w instead of pkg/errors.WithMessagef",
		}
	}

	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return nil
	}

	var args []string
	for _, arg := range call.Args[2:] {
		args = append(args, sourceText(pass, arg.Pos(), arg.End()))
	}
	args = append(args, errArg)

	replacement := fmt.Sprintf("fmt.Errorf(%s, %s)", strconv.Quote(s+": %w"), strings.Join(args, ", "))

	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "use fmt.Errorf with %w instead of pkg/errors.WithMessagef",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Replace with fmt.Errorf",
			TextEdits: []analysis.TextEdit{{
				Pos:     call.Pos(),
				End:     call.End(),
				NewText: []byte(replacement),
			}},
		}},
	}
}

// diagWithStack handles errors.WithStack(err). There is no stdlib equivalent
// (stack traces are lost), so we report without an auto-fix.
func diagWithStack(pass *analysis.Pass, call *ast.CallExpr) *analysis.Diagnostic {
	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "pkg/errors.WithStack has no stdlib equivalent; stack trace will be lost if removed",
	}
}

// diagCause handles errors.Cause(err).
func diagCause(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node, fc *fileContext) *analysis.Diagnostic {
	if len(call.Args) != 1 {
		return nil
	}

	// Look at the parent node to detect comparison patterns.
	if len(stack) >= 2 {
		parent := stack[len(stack)-2]
		if binExpr, ok := parent.(*ast.BinaryExpr); ok {
			if binExpr.Op == token.EQL || binExpr.Op == token.NEQ {
				return diagCauseComparison(pass, call, binExpr, fc)
			}
		}
	}

	// No auto-fix for other patterns.
	return &analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "use errors.Is or errors.As instead of pkg/errors.Cause",
	}
}

// diagCauseComparison rewrites `errors.Cause(err) == target` to `errors.Is(err, target)`.
func diagCauseComparison(pass *analysis.Pass, call *ast.CallExpr, binExpr *ast.BinaryExpr, fc *fileContext) *analysis.Diagnostic {
	fc.needsErrors = true

	errArg := sourceText(pass, call.Args[0].Pos(), call.Args[0].End())

	var targetExpr ast.Expr
	if binExpr.X == call {
		targetExpr = binExpr.Y
	} else {
		targetExpr = binExpr.X
	}
	targetText := sourceText(pass, targetExpr.Pos(), targetExpr.End())

	var replacement string
	if binExpr.Op == token.EQL {
		replacement = fmt.Sprintf("errors.Is(%s, %s)", errArg, targetText)
	} else {
		replacement = fmt.Sprintf("!errors.Is(%s, %s)", errArg, targetText)
	}

	return &analysis.Diagnostic{
		Pos:     binExpr.Pos(),
		End:     binExpr.End(),
		Message: "use errors.Is instead of pkg/errors.Cause comparison",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message: "Replace with errors.Is",
			TextEdits: []analysis.TextEdit{{
				Pos:     binExpr.Pos(),
				End:     binExpr.End(),
				NewText: []byte(replacement),
			}},
		}},
	}
}
