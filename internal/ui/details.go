package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

// PacketDetails is the widget for the packet details pane.
type PacketDetails struct {
	*tview.TreeView
}

// CreatePacketDetails returns a new packet details pane.
func CreatePacketDetails(onInputCapture func(event *tcell.EventKey) *tcell.EventKey) *PacketDetails {
	details := &PacketDetails{
		TreeView: tview.NewTreeView(),
	}
	details.SetBorder(true)
	details.SetTitle("Packet Details")
	details.SetTitleAlign(tview.AlignLeft)
	details.SetGraphics(false)
	details.SetInputCapture(onInputCapture)

	return details
}

// HighlightForNode returns the byte highlight range stored on the given tree
// node, or nil if the node has no detail reference.
func (pd *PacketDetails) HighlightForNode(node *tview.TreeNode) []int {
	ref, ok := node.GetReference().(*detailReference)
	if !ok {
		return nil
	}
	return ref.Highlight
}

// Clear removes all detail nodes and clears the current selection.
func (pd *PacketDetails) Clear() {
	pd.SetRoot(nil)
	pd.SetCurrentNode(nil)
}

// CurrentFilter returns the display filter of the currently selected detail
// node, or an empty string if no detail node is selected.
func (pd *PacketDetails) CurrentFilter() string {
	node := pd.GetCurrentNode()
	if node == nil {
		return ""
	}
	ref, ok := node.GetReference().(*detailReference)
	if !ok {
		return ""
	}
	return ref.Filter
}

// Populate fills the packet details pane with the given protocol tree nodes.
func (pd *PacketDetails) Populate(details []sharkd.FrameTreeNode) {
	root := parseDetailsTree(details)

	pd.SetRoot(root)
	// Hide the synthetic root so top-level protocols are the first visible nodes.
	pd.SetTopLevel(1)

	children := root.GetChildren()
	if len(children) > 0 {
		pd.SetCurrentNode(children[0])
	} else {
		pd.SetCurrentNode(nil)
	}
}

// detailReference stores the original frame tree node and its parent UI node.
type detailReference struct {
	sharkd.FrameTreeNode
	parent *tview.TreeNode
}

// parseDetailsTree builds a tree from sharkd protocol tree nodes.
func parseDetailsTree(details []sharkd.FrameTreeNode) *tview.TreeNode {
	root := tview.NewTreeNode("")
	root.SetReference(&detailReference{})
	root.SetChildren(processDetailsNodes(details, root))

	return root
}

// processDetailsNodes recursively converts sharkd protocol tree nodes into
// tview nodes, preserving each original node and its parent in the reference.
func processDetailsNodes(details []sharkd.FrameTreeNode, parent *tview.TreeNode) []*tview.TreeNode {
	nodes := make([]*tview.TreeNode, 0, len(details))
	for _, detail := range details {
		// tview treats [...] as style tags, so escape labels before rendering.
		label := tview.Escape(detail.Label)
		isParent := len(detail.Nodes) > 0

		node := tview.NewTreeNode(label)
		if isParent {
			node.SetText(tview.Escape("[+] ") + label)
		}

		node.SetReference(&detailReference{
			FrameTreeNode: detail,
			parent:        parent,
		})
		node.SetSelectedFunc(func() {
			if !isParent {
				return
			}
			node.SetExpanded(!node.IsExpanded())
			prefix := "[+] "
			if node.IsExpanded() {
				prefix = "[-] "
			}
			node.SetText(tview.Escape(prefix) + label)
		})
		if len(detail.Nodes) > 0 {
			node.SetExpanded(false)
			node.SetChildren(processDetailsNodes(detail.Nodes, node))
		}

		nodes = append(nodes, node)
	}

	return nodes
}
