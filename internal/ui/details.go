package ui

import (
	"strings"

	"github.com/rivo/tview"
)

// PacketDetails is the widget for the packet details pane.
type PacketDetails struct {
	*tview.TreeView
}

// CreatePacketDetails returns a new packet details pane.
func CreatePacketDetails() *PacketDetails {
	details := &PacketDetails{
		TreeView: tview.NewTreeView(),
	}
	details.SetBorder(true)
	details.SetTitle("Packet Details")
	details.SetTitleAlign(tview.AlignLeft)
	details.SetGraphics(false)

	return details
}

// Populate fills the packet details pane with the given details text.
func (pd *PacketDetails) Populate(details string) {
	root := parseDetailsTree(details)

	pd.SetRoot(root)
	// Hide the synthetic root so top-level protocols are the first visible nodes.
	pd.SetTopLevel(1)

	children := root.GetChildren()
	if len(children) > 0 {
		pd.SetCurrentNode(children[0])
	}
}

// detailFrame tracks an open node and its children while parsing indentation.
type detailFrame struct {
	indent   int
	node     *tview.TreeNode
	children []*tview.TreeNode
}

// detailReference stores tree metadata for a detail node.
type detailReference struct {
	parent *tview.TreeNode
	indent int
}

// parseDetailsTree builds a tree from indentation-based tshark details text.
// It uses a monotonic stack of open ancestors whose indentation strictly
// increases from bottom to top; each new line pops frames whose indentation is
// greater than or equal to its own before being pushed as the next open frame.
func parseDetailsTree(details string) *tview.TreeNode {
	root := tview.NewTreeNode("")
	root.SetReference(&detailReference{indent: -1})
	stack := []*detailFrame{{indent: -1, node: root}}

	// Closing frames append each node to its parent's children in source order,
	// so the collected children never need to be reversed.
	closeFrame := func() {
		frame := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if len(frame.children) > 0 {
			frame.node.SetText("[+] " + frame.node.GetText())
			frame.node.SetExpanded(false)
		}
		frame.node.SetChildren(frame.children)
		parent := stack[len(stack)-1]
		parent.children = append(parent.children, frame.node)
	}

	for line := range strings.SplitSeq(details, "\n") {
		if line == "" {
			continue
		}

		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}

		for len(stack) > 1 && indent <= stack[len(stack)-1].indent {
			closeFrame()
		}

		parent := stack[len(stack)-1]

		// tview takes [] as style tags, escaping for the details.
		node := tview.NewTreeNode(tview.Escape(strings.TrimLeft(line, " ")))
		node.SetReference(&detailReference{parent: parent.node, indent: indent})
		node.SetSelectedFunc(func() {
			node.SetExpanded(!node.IsExpanded())
		})

		stack = append(stack, &detailFrame{
			indent: indent,
			node:   node,
		})
	}

	for len(stack) > 1 {
		closeFrame()
	}
	root.SetChildren(stack[0].children)

	return root
}
