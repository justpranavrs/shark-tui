package app

import (
	"fmt"
	"strings"

	"github.com/justpranavrs/tfin/internal/config"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// appColumns holds the packet list columns and the mapping from standard
// format specifiers to sharkd's frames format indexes.
type appColumns struct {
	columns     []sharkd.ColumnInfo
	formatIndex map[string]int
}

// newAppColumns creates the application column state from sharkd's column
// information and available format list. It is only called on a new
// application.
func newAppColumns(columns []sharkd.ColumnInfo, formats []sharkd.InfoColumn, configColumns []config.Column) appColumns {
	formatIndex := make(map[string]int, len(formats))
	for i, format := range formats {
		formatIndex[format.Format] = i
	}

	// If custom configured columns exist, build the columns and return it as appColumns.
	if len(configColumns) > 0 {
		cols := make([]sharkd.ColumnInfo, len(configColumns))
		for i, column := range configColumns {
			cols[i] = sharkd.ColumnInfo{
				Title:   column.Title,
				Format:  "%Cus:" + column.FieldName + ":0",
				Visible: true,
				Display: sharkd.DisplayTypeStrings,
			}
		}
		return appColumns{
			columns:     cols,
			formatIndex: formatIndex,
		}
	}

	return appColumns{
		columns:     columns,
		formatIndex: formatIndex,
	}
}

// toggleCustomColumn appends or removes a custom column for fieldName with fieldName as its
// title. It returns an error when it reaches more columns than sharkd client accepts.
func (c *appColumns) toggleCustomColumn(fieldName string) error {
	format := sharkd.CustomColumnFormatPrefix + fieldName + ":0"

	var newColumns []sharkd.ColumnInfo
	removed := false
	for _, col := range c.columns {
		if col.Format != format {
			newColumns = append(newColumns, col)
		} else {
			removed = true
		}
	}

	if removed {
		c.columns = newColumns
		return nil
	}

	if len(c.columns) < sharkd.MaxFramesColumns {
		c.columns = append(c.columns, sharkd.ColumnInfo{
			Title:   "(" + fieldName + ")",
			Format:  format,
			Visible: true,
		})
		return nil
	}
	return fmt.Errorf("frames supports at most %d columns", sharkd.MaxFramesColumns)
}

// titles returns the packet list column titles in display order.
func (c appColumns) titles() []string {
	var titles []string
	for _, column := range c.columns {
		if column.Visible {
			titles = append(titles, column.Title)
		}
	}

	return titles
}

// frameRequestColumns converts the application columns to frames request columns.
func (c appColumns) frameRequestColumns() ([]sharkd.FrameColumn, error) {
	columns := make([]sharkd.FrameColumn, 0, len(c.columns))
	for _, column := range c.columns {
		if column.Visible {
			if custom, ok := strings.CutPrefix(column.Format, sharkd.CustomColumnFormatPrefix); ok {
				columns = append(columns, sharkd.FrameColumn{Custom: custom})
				continue
			}

			index, ok := c.formatIndex[column.Format]
			if !ok {
				return nil, fmt.Errorf("unknown column format %q", column.Format)
			}
			columns = append(columns, sharkd.FrameColumn{Format: index})
		}
	}

	return columns, nil
}
