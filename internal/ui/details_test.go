package ui

import (
	"testing"

	"github.com/rivo/tview"
)

func nodeTexts(nodes []*tview.TreeNode) []string {
	texts := make([]string, len(nodes))
	for i, node := range nodes {
		texts[i] = node.GetText()
	}
	return texts
}

func assertChildTexts(t *testing.T, node *tview.TreeNode, want []string) {
	t.Helper()

	got := nodeTexts(node.GetChildren())
	if len(got) != len(want) {
		t.Fatalf("node %q has children %v, want %v", node.GetText(), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("node %q child %d = %q, want %q", node.GetText(), i, got[i], want[i])
		}
	}
}

func TestParseDetailsTree(t *testing.T) {
	t.Parallel()

	details := "Frame 1: Packet\n" +
		"    Parent A\n" +
		"        Child A1\n" +
		"        Child A2\n" +
		"    Parent B\n" +
		"Next Protocol\n" +
		"  Indented Two Spaces\n"

	root := parseDetailsTree(details)

	assertChildTexts(t, root, []string{"[+] Frame 1: Packet", "[+] Next Protocol"})

	frame := root.GetChildren()[0]
	assertChildTexts(t, frame, []string{"[+] Parent A", "Parent B"})

	parentA := frame.GetChildren()[0]
	assertChildTexts(t, parentA, []string{"Child A1", "Child A2"})
	assertChildTexts(t, parentA.GetChildren()[0], nil)
	assertChildTexts(t, parentA.GetChildren()[1], nil)

	parentB := frame.GetChildren()[1]
	assertChildTexts(t, parentB, nil)

	nextProtocol := root.GetChildren()[1]
	assertChildTexts(t, nextProtocol, []string{"Indented Two Spaces"})
}

func assertReference(t *testing.T, node, wantParent *tview.TreeNode, wantIndent int) {
	t.Helper()

	ref, ok := node.GetReference().(*detailReference)
	if !ok {
		t.Fatalf("node %q reference = %#v, want *detailReference", node.GetText(), node.GetReference())
	}
	if ref.parent != wantParent {
		t.Fatalf("node %q parent = %v, want %v", node.GetText(), ref.parent, wantParent)
	}
	if ref.indent != wantIndent {
		t.Fatalf("node %q indent = %d, want %d", node.GetText(), ref.indent, wantIndent)
	}
}

func TestParseDetailsTreeReferencesParent(t *testing.T) {
	t.Parallel()

	details := "Frame 1: Packet\n" +
		"    Parent A\n" +
		"        Child A1\n" +
		"    Parent B\n" +
		"Next Protocol\n"

	root := parseDetailsTree(details)

	assertReference(t, root, nil, -1)

	frame := root.GetChildren()[0]
	assertReference(t, frame, root, 0)

	parentA := frame.GetChildren()[0]
	assertReference(t, parentA, frame, 4)
	assertReference(t, parentA.GetChildren()[0], parentA, 8)
	assertReference(t, frame.GetChildren()[1], frame, 4)

	nextProtocol := root.GetChildren()[1]
	assertReference(t, nextProtocol, root, 0)
}

func TestParseDetailsTreeEmpty(t *testing.T) {
	t.Parallel()

	root := parseDetailsTree("")
	assertChildTexts(t, root, nil)
}

func TestParseDetailsTreeEscapesTags(t *testing.T) {
	t.Parallel()

	root := parseDetailsTree("[Timestamps]\n    [Time since: 1]\n")

	timestamps := root.GetChildren()[0]
	if got, want := timestamps.GetText(), "[+] "+tview.Escape("[Timestamps]"); got != want {
		t.Fatalf("timestamps text = %q, want %q", got, want)
	}

	child := timestamps.GetChildren()[0]
	if got, want := child.GetText(), tview.Escape("[Time since: 1]"); got != want {
		t.Fatalf("child text = %q, want %q", got, want)
	}
}
