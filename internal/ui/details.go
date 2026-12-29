package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

// PacketDetails is the widget for the packet details pane.
type PacketDetails struct {
	*tview.TreeView

	// expanded stores whether the node corresponding to subtree index is expanded
	expanded map[int]bool

	// lastFieldName represents the previous field name before focus was lost.
	lastFieldName string
}

// Name returns the UI name of the packet details.
func (pd *PacketDetails) Name() dto.UIName {
	return dto.UINamePacketDetails
}

// CreatePacketDetails returns a new packet details pane.
func CreatePacketDetails(onInputCapture func(event *tcell.EventKey) *tcell.EventKey) *PacketDetails {
	details := &PacketDetails{
		TreeView: tview.NewTreeView(),
		expanded: make(map[int]bool),
	}
	details.SetBorder(true)
	details.SetTitle("Packet Details")
	details.SetTitleAlign(tview.AlignLeft)
	details.SetGraphics(false)
	details.SetInputCapture(onInputCapture)

	// Remembers the last field name to populate with the selected node.
	details.SetBlurFunc(func() {
		ref := details.CurrentReference()
		if ref != nil && ref.FieldName != "" {
			details.lastFieldName = ref.FieldName
		}
	})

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
	ref := pd.CurrentReference()
	if ref == nil {
		return ""
	}
	return ref.Filter
}

// CurrentReference returns the current reference of the selected detail node or
// nil if no detail node is selected.
func (pd *PacketDetails) CurrentReference() *detailReference {
	node := pd.GetCurrentNode()
	if node == nil {
		return nil
	}
	ref, ok := node.GetReference().(*detailReference)
	if !ok {
		return nil
	}
	return ref
}

// Populate fills the packet details pane with the given protocol tree nodes.
func (pd *PacketDetails) Populate(details []sharkd.FrameTreeNode) {
	root := pd.parseDetailsTree(details)

	pd.SetRoot(root)
	// Hide the synthetic root so top-level protocols are the first visible nodes.
	pd.SetTopLevel(1)

	// If a node is already selected, return immediately.
	if pd.GetCurrentNode() != nil {
		return
	}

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
func (pd *PacketDetails) parseDetailsTree(details []sharkd.FrameTreeNode) *tview.TreeNode {
	root := tview.NewTreeNode("")
	root.SetReference(&detailReference{})
	root.SetChildren(pd.processDetailsNodes(details, root))

	return root
}

// processDetailsNodes recursively converts sharkd protocol tree nodes into
// tview nodes, preserving each original node and its parent in the reference.
func (pd *PacketDetails) processDetailsNodes(details []sharkd.FrameTreeNode, parent *tview.TreeNode) []*tview.TreeNode {
	nodes := make([]*tview.TreeNode, 0, len(details))
	for _, detail := range details {
		// tview treats [...] as style tags, so escape labels before rendering.
		label := tview.Escape(detail.Label)
		isParent := len(detail.Nodes) > 0

		node := tview.NewTreeNode(label)

		// Check if the current subtree type node is expanded.
		isNodeExpanded, ok := pd.expanded[detail.Subtree]
		if !ok {
			node.SetExpanded(false)
		} else {
			node.SetExpanded(isNodeExpanded)
		}

		// No prefix is needed, if it is not a parent node.
		if isParent {
			node.SetText(getNodePrefix(node.IsExpanded()) + label)
		}

		// If the subtree index matches from when it lost focus,
		// select the current node.
		if pd.lastFieldName == detail.FieldName {
			pd.SetCurrentNode(node)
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
			node.SetText(getNodePrefix(node.IsExpanded()) + label)

			pd.expanded[detail.Subtree] = node.IsExpanded()
		})

		if isParent {
			node.SetChildren(pd.processDetailsNodes(detail.Nodes, node))
		}

		nodes = append(nodes, node)
	}

	return nodes
}

// getNodePrefix returns the prefix for the parent detail based on its expansion.
func getNodePrefix(isExpanded bool) string {
	prefix := "[+] "
	if isExpanded {
		prefix = "[-] "
	}
	return tview.Escape(prefix)
}
