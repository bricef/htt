package cli

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/bricef/htt/docs"
	"github.com/spf13/cobra"
)

// The agent guide (docs/agents.md, htt help agents) keeps to htt as it
// is: every `htt …` command line in it, in a code block or a code span,
// names a real command, with flags that command has, and a number of
// arguments it takes. Nothing runs: cobra finds the command (Find), its
// flags are looked up, and its argument check (ValidateArgs) is given
// the words left, placeholders such as N and LINE among them.
func TestAgentGuide_CommandLinesAreHtts(t *testing.T) {
	lines := guideCommandLines(docs.Agents)
	if len(lines) < 15 {
		t.Fatalf("found %d htt command lines in the guide, want its commands: %q", len(lines), lines)
	}
	for _, line := range lines {
		if err := checkCommandLine(line); err != nil {
			t.Errorf("the guide's %q: %v", line, err)
		}
	}
}

// The check catches what drifts: a command, a flag or an argument htt
// doesn't have.
func TestAgentGuide_CheckCatchesDrift(t *testing.T) {
	for _, line := range []string{
		"htt todo shwo --context work",
		"htt todo show --contxt work",
		"htt todo do --expect LINE",
		"htt todo do --expect LINE N M",
		"htt todo add --context work --under N --expect LINE -- text",
		"htt help agnets",
		"htt todo up -x N",
	} {
		if err := checkCommandLine(line); err == nil {
			t.Errorf("%q passed the check, want it caught", line)
		}
	}
	for _, line := range []string{
		"htt todo - --context work --expect \"a line\" N",
		"htt todo --context work - N",
		"htt todo add --context work -- \"--not a flag\"",
		"htt --no-color todo show --flat --context=work",
		"htt help agents",
		"htt t s",
	} {
		if err := checkCommandLine(line); err != nil {
			t.Errorf("%q: %v, want it to pass", line, err)
		}
	}
}

var (
	codeFence = regexp.MustCompile("(?ms)^```[^\n]*\n(.*?)^```")
	codeSpan  = regexp.MustCompile("`([^`]+)`")
)

// guideCommandLines returns the htt command lines in the Markdown text:
// the lines of its code blocks, and its code spans, that start with
// htt (or "$ htt"), a span's line breaks read as spaces.
func guideCommandLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var candidates []string
	for _, block := range codeFence.FindAllStringSubmatch(text, -1) {
		candidates = append(candidates, strings.Split(block[1], "\n")...)
	}
	for _, span := range codeSpan.FindAllStringSubmatch(codeFence.ReplaceAllString(text, ""), -1) {
		candidates = append(candidates, strings.Join(strings.Fields(span[1]), " "))
	}
	var lines []string
	for _, c := range candidates {
		c = strings.TrimPrefix(strings.TrimSpace(c), "$ ")
		if strings.HasPrefix(c, "htt ") {
			lines = append(lines, c)
		}
	}
	return lines
}

// checkCommandLine checks that line, `htt` and its words, quoted as in a
// shell, names a command htt has, with flags it has and arguments it
// takes, as Execute would read it, running nothing.
func checkCommandLine(line string) error {
	RootCmd.InitDefaultHelpCmd()
	words := minusAsDown(replWords(strings.TrimPrefix(line, "htt ")))
	cmd, rest, err := RootCmd.Find(words)
	if err != nil {
		return err
	}
	cmd.InitDefaultHelpFlag()
	args, err := withoutFlags(cmd, rest)
	if err != nil {
		return err
	}
	if cmd.Name() == "help" { // its argument is a command or a topic
		topic, left, err := RootCmd.Find(args)
		if err != nil || topic == RootCmd || len(left) > 0 {
			return fmt.Errorf("htt help has no topic %q", strings.Join(args, " "))
		}
		return nil
	}
	return cmd.ValidateArgs(args)
}

// withoutFlags returns words, given to cmd, without their flags and the
// flags' values, each flag one cmd has, its own or inherited.
func withoutFlags(cmd *cobra.Command, words []string) ([]string, error) {
	local, inherited := cmd.LocalFlags(), cmd.InheritedFlags()
	var args []string
	for i := 0; i < len(words); i++ {
		w := words[i]
		if w == "--" {
			return append(args, words[i+1:]...), nil
		}
		if len(w) < 2 || w[0] != '-' {
			args = append(args, w)
			continue
		}
		name, _, given := strings.Cut(strings.TrimLeft(w, "-"), "=")
		lookup, orElse := local.Lookup, inherited.Lookup
		if !strings.HasPrefix(w, "--") {
			if len(name) != 1 {
				return nil, fmt.Errorf("%s: shorthands run together, which the guide doesn't use", w)
			}
			lookup, orElse = local.ShorthandLookup, inherited.ShorthandLookup
		}
		f := lookup(name)
		if f == nil {
			f = orElse(name)
		}
		if f == nil {
			return nil, fmt.Errorf("%s has no flag %s", cmd.CommandPath(), w)
		}
		if f.NoOptDefVal == "" && !given {
			i++ // its value
		}
	}
	return args, nil
}
