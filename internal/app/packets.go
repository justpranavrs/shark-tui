package app

import (
	"github.com/justpranavrs/tfin/internal/backend"
	"github.com/justpranavrs/tfin/internal/dto"
)

// ReloadWindow reads the capture and populates the packet list without affecting selections.
func (t *TuiApp) ReloadWindow() {
	t.loadPackets(-1, false)
}

// RefreshWindow reads the capture and populates the packet list requesting a fresh load of the window.
func (t *TuiApp) RefreshWindow() {
	t.loadPackets(-1, true)
}

// loadPackets reads the capture asynchronously and populates the packet list on
// the UI goroutine. The index is the current packet index in the loaded window.
// An index of -1 requests a fresh load of the first window, typically after applying a new display filter.
// Otherwise, a new window is loaded only when the selection enters the prefetch zone at
// either end of the current window. If resetOffset is true, offset is reset.
// It is only applicable when index is -1.
func (t *TuiApp) loadPackets(index int, resetOffset bool) {
	filename := t.client.Filename()
	if filename == "" {
		return
	}

	packetListConfig := t.config.UI.PacketList

	// Window shifts load KeepRows rows on the opposite side of the
	// selection; a fresh load fetches the whole window.
	var skip int
	var scrollDown bool
	limit := packetListConfig.KeepRows

	if index == -1 {
		// Replace the window with the first WindowRows matching frames and invalidate
		// any responses from previously issued loads.
		if resetOffset {
			skip = 0
		} else {
			skip = t.offset
		}
		limit = packetListConfig.WindowRows
		t.filterCount++
	} else {
		if index-packetListConfig.PrefetchRows < 0 {
			// Selection is near the top: load a window above the current one.
			skip = t.offset - packetListConfig.KeepRows
			if skip < 0 {
				// Fewer than KeepRows matching frames precede the window, so
				// fetch all of them starting from the first match.
				skip = 0
				limit = t.offset
			}
			scrollDown = false
		} else if index+packetListConfig.PrefetchRows >= packetListConfig.WindowRows {
			// Selection is near the bottom: load the window directly after
			// the currently cached frames.
			skip = t.offset + len(t.packets)
			scrollDown = true
		} else {
			// Still in the middle of the window; nothing to load yet.
			return
		}
	}

	// There are no matching frames before the first window.
	if limit == 0 {
		return
	}

	// Window shifts are serialized, while a fresh load may supersede one.
	if index != -1 && t.isLoading {
		return
	}

	// Retrieve the columns
	columns, err := t.columns.frameRequestColumns()
	if err != nil {
		t.showErrorModal(err)
		return
	}
	t.isLoading = true

	// Capture the current filter generation; responses from an older load are
	// dropped on the UI goroutine when they arrive.
	currFilterCount := t.filterCount

	backend.ReadPacketsAsync(t.ctx, t.client, t.filter.DisplayFilter(), skip, limit, columns, func(packets []dto.Packet, err error) {
		if err != nil {
			t.QueueUpdateDraw(func() {
				// Ignore errors from a superseded filter or window load; the
				// active load owns isLoading and will clear it.
				if currFilterCount < t.filterCount {
					return
				}
				t.showErrorModal(err)
				t.isLoading = false
			})
			return
		}

		t.QueueUpdateDraw(func() {
			// Do not apply results from a superseded filter or window load.
			if currFilterCount < t.filterCount {
				return
			}
			// Table rows start at 1 because row 0 is the header.
			selectedIndex, _ := t.packetList.GetSelection()

			if index == -1 {
				// The table starts in track-end mode while empty, which would
				// hide the header row once packets are added. Scroll back to
				// the first row on a fresh load.
				if resetOffset {
					t.packetList.ScrollToBeginning()
					t.offset = 0
					selectedIndex = 1
				} else {
					selectedIndex, _ = t.packetList.GetSelection()
				}
				t.packets = packets
			} else {
				// Shift the cached window by the number of frames actually
				// returned, and move the selection in the opposite direction
				// so it stays on the same packet.
				numPackets := len(t.packets)
				shiftPackets := len(packets)

				if scrollDown {
					// Drop the top rows and append the newly loaded rows.
					copy(t.packets, t.packets[shiftPackets:])
					copy(t.packets[numPackets-shiftPackets:], packets)
					t.offset += shiftPackets
					selectedIndex -= shiftPackets
				} else {
					// Prepend the newly loaded rows and drop the bottom rows.
					copy(t.packets[shiftPackets:], t.packets[:numPackets-shiftPackets])
					copy(t.packets[:shiftPackets], packets)
					t.offset -= shiftPackets
					selectedIndex += shiftPackets
				}
			}

			t.packetList.Populate(t.packets, t.columns.titles())
			if len(t.packets) > 0 {
				// Restore the selection, adjusted for the window shift.
				t.packetList.Select(selectedIndex, 0)
			} else {
				t.details.Clear()
				t.packetBytes.Clear()
			}
			t.isLoading = false
		})
	})
}

// onSelectChange updates the packet details and bytes panes for the selected
// packet.
func (t *TuiApp) onSelectChange(index int) {
	if index < 0 || index >= len(t.packets) {
		return
	}

	// Load another window if the selection entered the prefetch zone.
	t.loadPackets(index, false)

	packet := t.packets[index]
	t.details.Populate(packet.Details)
	t.packetBytes.Populate(packet.Bytes)
}
