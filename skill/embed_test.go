package skill

import (
	"io/fs"
	"strings"
	"testing"
)

func TestTextReturnsSkillMarkdown(t *testing.T) {
	content, err := Text()
	if err != nil {
		t.Fatalf("read embedded SKILL.md: %v", err)
	}
	if !strings.Contains(content, "name: unui") {
		t.Fatalf("unexpected skill text:\n%s", content)
	}
	if !strings.Contains(content, "unui theme show --json") {
		t.Fatalf("skill must retrieve the local theme through the CLI:\n%s", content)
	}
	if strings.Contains(content, "https://unui.cc/ref/base-theme.css") {
		t.Fatalf("skill must not retrieve the default theme over HTTP:\n%s", content)
	}
}

func TestBundleContainsOnlySkillMarkdown(t *testing.T) {
	bundle, err := Bundle()
	if err != nil {
		t.Fatalf("open skill bundle: %v", err)
	}
	entries, err := fs.ReadDir(bundle, ".")
	if err != nil {
		t.Fatalf("read skill bundle: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "SKILL.md" || entries[0].IsDir() {
		t.Fatalf("skill bundle must contain only SKILL.md: %v", entries)
	}
}
