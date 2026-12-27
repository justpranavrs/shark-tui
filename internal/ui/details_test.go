package ui

import (
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/pkg/sharkd"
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
		if got[i] != tview.Escape(want[i]) {
			t.Fatalf("node %q child %d = %q, want %q", node.GetText(), i, got[i], want[i])
		}
	}
}

func newTestPacketDetails(t *testing.T, details []sharkd.FrameTreeNode) *PacketDetails {
	t.Helper()

	tree := CreatePacketDetails(nil)
	root := tree.parseDetailsTree(details)
	tree.SetRoot(root)

	return tree
}

func TestParseDetailsTree(t *testing.T) {
	t.Parallel()

	details := []sharkd.FrameTreeNode{
		{
			Label: "Frame 1: Packet",
			Nodes: []sharkd.FrameTreeNode{
				{
					Label: "Parent A",
					Nodes: []sharkd.FrameTreeNode{
						{Label: "Child A1"},
						{Label: "Child A2"},
					},
				},
				{Label: "Parent B"},
			},
		},
		{
			Label: "Next Protocol",
			Nodes: []sharkd.FrameTreeNode{
				{Label: "Indented Two Spaces"},
			},
		},
	}

	tree := newTestPacketDetails(t, details)
	root := tree.GetRoot()

	assertChildTexts(t, root, []string{"[+] Frame 1: Packet", "[+] Next Protocol"})

	frame := root.GetChildren()[0]
	assertChildTexts(t, frame, []string{"[+] Parent A", "Parent B"})

	tree.SetCurrentNode(frame)
	key := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	tree.InputHandler()(key, func(tview.Primitive) {})
	assertChildTexts(t, root, []string{"[-] Frame 1: Packet", "[+] Next Protocol"})

	parentA := frame.GetChildren()[0]
	assertChildTexts(t, parentA, []string{"Child A1", "Child A2"})
	assertChildTexts(t, parentA.GetChildren()[0], nil)
	assertChildTexts(t, parentA.GetChildren()[1], nil)

	parentB := frame.GetChildren()[1]
	assertChildTexts(t, parentB, nil)

	nextProtocol := root.GetChildren()[1]
	assertChildTexts(t, nextProtocol, []string{"Indented Two Spaces"})
}

func assertReference(t *testing.T, node, wantParent *tview.TreeNode, want sharkd.FrameTreeNode) {
	t.Helper()

	ref, ok := node.GetReference().(*detailReference)
	if !ok {
		t.Fatalf("node %q reference = %#v, want *detailReference", node.GetText(), node.GetReference())
	}
	if ref.parent != wantParent {
		t.Fatalf("node %q parent = %v, want %v", node.GetText(), ref.parent, wantParent)
	}
	if !reflect.DeepEqual(ref.FrameTreeNode, want) {
		t.Fatalf("node %q frame tree node = %#v, want %#v", node.GetText(), ref.FrameTreeNode, want)
	}
}

func TestParseDetailsTreeReferencesParent(t *testing.T) {
	t.Parallel()

	frameNode := sharkd.FrameTreeNode{
		Label: "Frame 1: Packet",
		Nodes: []sharkd.FrameTreeNode{
			{
				Label: "Parent A",
				Nodes: []sharkd.FrameTreeNode{
					{Label: "Child A1"},
				},
			},
			{Label: "Parent B"},
		},
	}
	parentANode := frameNode.Nodes[0]
	childA1Node := parentANode.Nodes[0]
	parentBNode := frameNode.Nodes[1]
	nextProtocolNode := sharkd.FrameTreeNode{Label: "Next Protocol"}

	tree := newTestPacketDetails(t, []sharkd.FrameTreeNode{frameNode, nextProtocolNode})
	root := tree.GetRoot()

	assertReference(t, root, nil, sharkd.FrameTreeNode{})

	frame := root.GetChildren()[0]
	assertReference(t, frame, root, frameNode)

	parentA := frame.GetChildren()[0]
	assertReference(t, parentA, frame, parentANode)
	assertReference(t, parentA.GetChildren()[0], parentA, childA1Node)
	assertReference(t, frame.GetChildren()[1], frame, parentBNode)

	nextProtocol := root.GetChildren()[1]
	assertReference(t, nextProtocol, root, nextProtocolNode)
}

func TestParseDetailsTreeEmpty(t *testing.T) {
	t.Parallel()

	tree := newTestPacketDetails(t, nil)
	root := tree.GetRoot()

	assertChildTexts(t, root, nil)
}

func TestPacketDetailsCurrentFilter(t *testing.T) {
	t.Parallel()

	details := CreatePacketDetails(nil)
	if got := details.CurrentFilter(); got != "" {
		t.Fatalf("CurrentFilter() = %q, want empty before populate", got)
	}

	details.Populate([]sharkd.FrameTreeNode{
		{Label: "Frame 1", Filter: "frame.number == 1"},
	})

	if got, want := details.CurrentFilter(), "frame.number == 1"; got != want {
		t.Fatalf("CurrentFilter() = %q, want %q", got, want)
	}

	details.Clear()
	if got := details.CurrentFilter(); got != "" {
		t.Fatalf("CurrentFilter() = %q, want empty after clearing", got)
	}
	if root := details.GetRoot(); root != nil {
		t.Fatalf("GetRoot() = %#v, want nil after clearing", root)
	}
}

func TestParseDetailsTreeEscapesTags(t *testing.T) {
	t.Parallel()

	tree := newTestPacketDetails(t, []sharkd.FrameTreeNode{
		{
			Label: "[Timestamps]",
			Nodes: []sharkd.FrameTreeNode{
				{Label: "[Time since: 1]"},
			},
		},
	})
	root := tree.GetRoot()

	timestamps := root.GetChildren()[0]
	if got, want := timestamps.GetText(), "[+] "+tview.Escape("[Timestamps]"); got != want {
		t.Fatalf("timestamps text = %q, want %q", got, want)
	}

	child := timestamps.GetChildren()[0]
	if got, want := child.GetText(), tview.Escape("[Time since: 1]"); got != want {
		t.Fatalf("child text = %q, want %q", got, want)
	}
}
