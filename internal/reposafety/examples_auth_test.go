package reposafety

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The SDK's customer-facing examples teach one way to authenticate: a Helix
// API key with CredentialMode set to types.CredentialModeSTS and no AWS access
// key. Set that way, a missing or empty key is a construction error; set any
// other way, a blank key can quietly leave a half-migrated integration on its
// old AWS access key. These guards keep every Example function (rendered as
// the package examples on pkg.go.dev) and every Go block in a published
// Markdown file on that pattern. The one exemption is the README section that
// documents the legacy AWS-key setup, found by its exact heading, so renaming
// that heading makes its snippets fail here rather than silently pass.

const (
	typesImportPath = "github.com/helix-tools/sdk-go/v2/types"
	legacyHeading   = "Legacy AWS access keys (being retired)"
)

var awsKeyFields = map[string]bool{"AWSAccessKeyID": true, "AWSSecretAccessKey": true}

// typesQualifier returns the name file uses for the SDK's types package: the
// import's alias when it has one, otherwise "types" (also the answer for a
// README fragment, which has no import block).
func typesQualifier(file *ast.File) string {
	for _, imp := range file.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == typesImportPath && imp.Name != nil {
			return imp.Name.Name
		}
	}
	return "types"
}

// isSTSMode reports whether e is types.CredentialModeSTS (under the file's
// qualifier) or the literal "sts".
func isSTSMode(e ast.Expr, qualifier string) bool {
	switch v := e.(type) {
	case *ast.SelectorExpr:
		id, ok := v.X.(*ast.Ident)
		return ok && id.Name == qualifier && v.Sel.Name == "CredentialModeSTS"
	case *ast.BasicLit:
		s, err := strconv.Unquote(v.Value)
		return err == nil && s == "sts"
	}
	return false
}

// configAuthProblems inspects every node under root. It returns one message
// per types.Config literal that does not set APIKey and CredentialMode sts,
// and one per use of an AWS access-key field anywhere (a literal key or an
// assignment such as cfg.AWSAccessKeyID = ...). literals counts the
// types.Config literals seen, so a caller can refuse a scan that saw none.
// lineOffset is added to every reported line, for sources that were wrapped
// before parsing.
func configAuthProblems(fset *token.FileSet, root ast.Node, qualifier string, lineOffset int) (problems []string, literals int) {
	line := func(n ast.Node) int { return fset.Position(n.Pos()).Line + lineOffset }
	ast.Inspect(root, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.CompositeLit:
			sel, ok := v.Type.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Config" {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != qualifier {
				return true
			}
			literals++
			hasKey, hasSTS := false, false
			for _, elt := range v.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := kv.Key.(*ast.Ident)
				if !ok {
					continue
				}
				switch key.Name {
				case "APIKey":
					hasKey = true
				case "CredentialMode":
					hasSTS = isSTSMode(kv.Value, qualifier)
				}
			}
			if !hasKey {
				problems = append(problems, fmt.Sprintf("line %d: %s.Config does not set APIKey", line(v), qualifier))
			}
			if !hasSTS {
				problems = append(problems, fmt.Sprintf("line %d: %s.Config does not set CredentialMode: %s.CredentialModeSTS", line(v), qualifier, qualifier))
			}
		case *ast.KeyValueExpr:
			if key, ok := v.Key.(*ast.Ident); ok && awsKeyFields[key.Name] {
				problems = append(problems, fmt.Sprintf("line %d: sets %s", line(v), key.Name))
			}
		case *ast.SelectorExpr:
			if awsKeyFields[v.Sel.Name] {
				problems = append(problems, fmt.Sprintf("line %d: uses .%s", line(v), v.Sel.Name))
			}
		}
		return true
	})
	return problems, literals
}

// exampleFuncProblems parses one Go test source and checks the body of every
// Example function in it.
func exampleFuncProblems(name string, src []byte) (problems []string, literals int, err error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		return nil, 0, err
	}
	qualifier := typesQualifier(file)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Example") {
			continue
		}
		p, n := configAuthProblems(fset, fn.Body, qualifier, 0)
		for _, msg := range p {
			problems = append(problems, fn.Name.Name+": "+msg)
		}
		literals += n
	}
	return problems, literals, nil
}

// goBlock is one fenced Go block from a Markdown file.
type goBlock struct {
	startLine int    // file line of the first code line
	heading   string // text of the nearest heading above the block
	code      string
}

// markdownGoBlocks returns every ```go fenced block in text with the heading
// it sits under. Lines inside any fence are never read as headings.
func markdownGoBlocks(text string) []goBlock {
	var blocks []goBlock
	var cur *goBlock
	var body strings.Builder
	heading := ""
	inFence := false
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for lineNo := 1; sc.Scan(); lineNo++ {
		line := sc.Text()
		trimmed := strings.TrimSpace(line)
		switch {
		case !inFence && strings.HasPrefix(trimmed, "```"):
			inFence = true
			if strings.TrimSpace(strings.TrimPrefix(trimmed, "```")) == "go" {
				cur = &goBlock{startLine: lineNo + 1, heading: heading}
				body.Reset()
			}
		case inFence && trimmed == "```":
			inFence = false
			if cur != nil {
				cur.code = body.String()
				blocks = append(blocks, *cur)
				cur = nil
			}
		case inFence:
			if cur != nil {
				body.WriteString(line + "\n")
			}
		case strings.HasPrefix(trimmed, "#"):
			heading = strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
		}
	}
	return blocks
}

// markdownBlockProblems parses one README-style Go block (a whole file when it
// starts with a package clause, otherwise statements wrapped in a function)
// and checks all of it. Line numbers in the result are Markdown file lines.
func markdownBlockProblems(b goBlock) (problems []string, literals int, err error) {
	src, offset := b.code, b.startLine-1
	if !strings.HasPrefix(strings.TrimSpace(src), "package ") {
		src, offset = "package snippet\nfunc _() {\n"+src+"\n}\n", b.startLine-3
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "snippet.go", src, parser.ParseComments)
	if err != nil {
		return nil, 0, err
	}
	problems, literals = configAuthProblems(fset, file, typesQualifier(file), offset)
	return problems, literals, nil
}

// TestPublishedExamplesUseAPIKeyAndSTS fails if any Example function in a
// published test file builds a types.Config without APIKey and
// CredentialMode sts, or touches an AWS access-key field.
func TestPublishedExamplesUseAPIKeyAndSTS(t *testing.T) {
	root := repoRoot(t)
	total := 0
	for _, f := range publishedFiles(t, root) {
		if !strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatalf("examples_auth: reading %s: %v", f, err)
		}
		problems, n, err := exampleFuncProblems(f, src)
		if err != nil {
			t.Fatalf("examples_auth: parsing %s: %v", f, err)
		}
		total += n
		for _, p := range problems {
			t.Errorf("%s: %s", f, p)
		}
	}
	if total == 0 {
		t.Fatal("examples_auth: found no types.Config literal in any Example function — refusing to run a guard that would trivially pass")
	}
}

// TestPublishedMarkdownSnippetsUseAPIKeyAndSTS applies the same rule to every
// Go block in every published Markdown file, except the blocks directly under
// the legacy AWS-key heading. A Go block that does not parse is a failure, so
// no snippet can drop out of the check unnoticed.
func TestPublishedMarkdownSnippetsUseAPIKeyAndSTS(t *testing.T) {
	root := repoRoot(t)
	total := 0
	for _, f := range publishedFiles(t, root) {
		if !strings.HasSuffix(f, ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatalf("examples_auth: reading %s: %v", f, err)
		}
		for _, b := range markdownGoBlocks(string(data)) {
			if b.heading == legacyHeading {
				continue
			}
			problems, n, err := markdownBlockProblems(b)
			if err != nil {
				t.Errorf("%s:%d: Go block does not parse, so it cannot be checked: %v", f, b.startLine, err)
				continue
			}
			total += n
			for _, p := range problems {
				t.Errorf("%s: %s", f, p)
			}
		}
	}
	if total == 0 {
		t.Fatal("examples_auth: found no types.Config literal in any published Markdown Go block — refusing to run a guard that would trivially pass")
	}
}

// TestConfigAuthDetector feeds the checker one compliant snippet and the
// shapes most likely to slip past it.
func TestConfigAuthDetector(t *testing.T) {
	const header = "package x_test\n\nimport (\n\t\"os\"\n\n\t%s\"github.com/helix-tools/sdk-go/v2/types\"\n)\n\nfunc Example() {\n"
	wrap := func(alias, body string) []byte {
		return []byte(fmt.Sprintf(header, alias) + body + "\n}\n")
	}

	cases := []struct {
		name  string
		src   []byte
		clean bool
	}{
		{"api key and sts", wrap("", `_ = types.Config{APIKey: os.Getenv("HELIX_API_KEY"), CredentialMode: types.CredentialModeSTS}`), true},
		{"sts as a string literal", wrap("", `_ = types.Config{APIKey: os.Getenv("HELIX_API_KEY"), CredentialMode: "sts"}`), true},
		{"aws key pair", wrap("", `_ = types.Config{AWSAccessKeyID: os.Getenv("A"), AWSSecretAccessKey: os.Getenv("B")}`), false},
		{"api key without a mode", wrap("", `_ = types.Config{APIKey: os.Getenv("HELIX_API_KEY")}`), false},
		{"static mode", wrap("", `_ = types.Config{APIKey: os.Getenv("HELIX_API_KEY"), CredentialMode: types.CredentialModeStatic}`), false},
		{"mode only in a comment", wrap("", "_ = types.Config{\n\t\tAPIKey: os.Getenv(\"HELIX_API_KEY\"),\n\t\t// CredentialMode: types.CredentialModeSTS,\n\t}"), false},
		{"api key next to an aws pair", wrap("", `_ = types.Config{APIKey: os.Getenv("HELIX_API_KEY"), CredentialMode: types.CredentialModeSTS, AWSAccessKeyID: os.Getenv("A"), AWSSecretAccessKey: os.Getenv("B")}`), false},
		{"aws key set by assignment", wrap("", "cfg := types.Config{APIKey: os.Getenv(\"HELIX_API_KEY\"), CredentialMode: types.CredentialModeSTS}\n\tcfg.AWSAccessKeyID = os.Getenv(\"A\")\n\t_ = cfg"), false},
		{"aliased import", wrap("sdk ", `_ = sdk.Config{AWSAccessKeyID: os.Getenv("A"), AWSSecretAccessKey: os.Getenv("B")}`), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems, n, err := exampleFuncProblems("x_test.go", tc.src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if n != 1 {
				t.Fatalf("saw %d Config literals, want 1", n)
			}
			if tc.clean && len(problems) != 0 {
				t.Errorf("compliant snippet flagged: %v", problems)
			}
			if !tc.clean && len(problems) == 0 {
				t.Error("non-compliant snippet passed the check")
			}
		})
	}

	// A Config built outside an Example function is test code, not a
	// published example, and is left alone.
	helper := []byte(fmt.Sprintf(header, "") + "}\n\nfunc helper() {\n_ = types.Config{AWSAccessKeyID: os.Getenv(\"A\")}\n}\n")
	if problems, n, err := exampleFuncProblems("x_test.go", helper); err != nil || n != 0 || len(problems) != 0 {
		t.Errorf("non-Example function: problems=%v literals=%d err=%v, want none", problems, n, err)
	}
}

// TestMarkdownGoBlocks checks the heading tracking and fence handling the
// Markdown guard relies on, including that the exemption is by exact heading.
func TestMarkdownGoBlocks(t *testing.T) {
	md := strings.Join([]string{
		"# Title",
		"## " + legacyHeading,
		"```go",
		`p, err := producer.NewProducer(types.Config{AWSAccessKeyID: os.Getenv("A"), AWSSecretAccessKey: os.Getenv("B")})`,
		"```",
		"## Quickstart",
		"```bash",
		"# not a heading: this line is inside a fence",
		"```",
		"```go",
		`c, err := consumer.NewConsumer(types.Config{AWSAccessKeyID: os.Getenv("A"), AWSSecretAccessKey: os.Getenv("B")})`,
		"```",
		"",
	}, "\n")

	blocks := markdownGoBlocks(md)
	if len(blocks) != 2 {
		t.Fatalf("found %d go blocks, want 2: %+v", len(blocks), blocks)
	}
	if blocks[0].heading != legacyHeading || blocks[0].startLine != 4 {
		t.Errorf("first block: heading %q line %d, want %q line 4", blocks[0].heading, blocks[0].startLine, legacyHeading)
	}
	if blocks[1].heading != "Quickstart" || blocks[1].startLine != 11 {
		t.Errorf("second block: heading %q line %d, want %q line 11 (a # line inside a fence is not a heading)", blocks[1].heading, blocks[1].startLine, "Quickstart")
	}

	problems, n, err := markdownBlockProblems(blocks[1])
	if err != nil || n != 1 || len(problems) == 0 {
		t.Fatalf("AWS-key block outside the legacy section: problems=%v literals=%d err=%v, want it flagged", problems, n, err)
	}
	if !strings.HasPrefix(problems[0], "line 11:") {
		t.Errorf("problem %q should name Markdown line 11", problems[0])
	}

	renamed := strings.Replace(md, legacyHeading, "Legacy AWS access keys", 1)
	if got := markdownGoBlocks(renamed)[0].heading; got == legacyHeading {
		t.Errorf("a renamed heading %q must not match the exemption", got)
	}
}
