package e2e

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	yaml "gopkg.in/yaml.v2"
)

// repoText reads a file of the repository, by its path from the root,
// with Windows' line endings (Git's on a Windows checkout) made Unix's.
func repoText(t *testing.T, rel string) string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// htt help agents prints the agent guide, docs/agents.md, exactly: the
// binary embeds that one file. So does htt agents, and htt help lists
// the topic.
func TestHelpAgents_PrintsTheGuide(t *testing.T) {
	guide := repoText(t, "docs/agents.md")
	if !strings.HasPrefix(guide, "# ") || len(guide) < 2000 {
		t.Fatalf("docs/agents.md doesn't look like the guide:\n%s", guide)
	}
	e := newEnv(t)
	for _, args := range [][]string{{"help", "agents"}, {"agents"}, {"agents", "--help"}} {
		out := strings.ReplaceAll(e.mustRun(args...).stdout, "\r\n", "\n")
		assertEqual(t, "htt "+strings.Join(args, " "), out, guide)
	}
	if help := e.mustRun("help").stdout; !regexp.MustCompile(`Additional help topics:\n  htt agents +\S`).MatchString(help) {
		t.Errorf("htt help doesn't list the agents topic:\n%s", help)
	}
}

// The Claude Code skill: valid frontmatter (a name Claude Code takes,
// htt; a description of when to use it, within the length allowed),
// and a body that sends the agent to the guide of the htt installed.
func TestSkill_SendsTheAgentToTheGuide(t *testing.T) {
	text := repoText(t, "skills/htt/SKILL.md")
	rest, ok := strings.CutPrefix(text, "---\n")
	front, body, closed := strings.Cut(rest, "\n---\n")
	if !ok || !closed {
		t.Fatalf("SKILL.md doesn't start with frontmatter between --- lines:\n%s", text)
	}
	var meta map[string]any
	if err := yaml.UnmarshalStrict([]byte(front), &meta); err != nil {
		t.Fatalf("SKILL.md's frontmatter isn't YAML: %v\n%s", err, front)
	}
	for key := range meta {
		if key != "name" && key != "description" {
			t.Errorf("SKILL.md's frontmatter has %q; want name and description only", key)
		}
	}
	name, _ := meta["name"].(string)
	if name != "htt" || !regexp.MustCompile(`^[a-z0-9-]{1,64}$`).MatchString(name) {
		t.Errorf("name %q, want htt", meta["name"])
	}
	description, _ := meta["description"].(string)
	if len(description) < 50 || len(description) > 1024 || strings.ContainsAny(description, "<>") {
		t.Errorf("description %q: want one of 50 to 1024 characters, without < or >", description)
	}
	for _, word := range []string{"htt", "todo", "review"} {
		if !strings.Contains(description, word) {
			t.Errorf("description %q doesn't mention %s, which should trigger it", description, word)
		}
	}
	if !strings.Contains(body, "htt help agents") {
		t.Errorf("SKILL.md's body doesn't say to run htt help agents:\n%s", body)
	}
}
