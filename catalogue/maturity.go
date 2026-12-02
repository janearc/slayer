package catalogue

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/janearc/slayer/manufacture"
)

// Maturity is catalogue maturity: the report as a table on the output.
func Maturity(call Call) error {
	return reportMaturity(call.Out(), manufacture.MaturityReport,
		call.Value("family"), call.On("numbers"), call.Args())
}

// reportMaturity makes the report with report, keeps the family and the
// kinds asked for and prints them as a table to out. Nothing is printed
// if the report cannot be made or a family or kind is not in it.
func reportMaturity(out io.Writer,
	report func() ([]manufacture.Maturity, error),
	family string, listed bool, kinds []string) error {
	rows, err := report()
	if err != nil {
		return fmt.Errorf("catalogue maturity: %w", err)
	}
	kept, err := keepMaturity(rows, family, kinds)
	if err != nil {
		return fmt.Errorf("catalogue maturity: %w", err)
	}
	writeMaturity(out, kept, listed)
	return nil
}

// keepMaturity is the rows of one family, if a family is named, and of
// the kinds named, if any are. A family or a kind the report does not
// hold is refused, with the ones it does hold.
func keepMaturity(rows []manufacture.Maturity, family string,
	kinds []string) ([]manufacture.Maturity, error) {
	var names, families []string
	for _, row := range rows {
		names = append(names, row.Name)
		if !slices.Contains(families, row.Family) {
			families = append(families, row.Family)
		}
	}
	slices.Sort(families)
	if family != "" && !slices.Contains(families, family) {
		return nil, fmt.Errorf("no family %q; there are %s", family,
			strings.Join(families, ", "))
	}
	for _, kind := range kinds {
		if !slices.Contains(names, kind) {
			return nil, fmt.Errorf("no kind %q; there are %s", kind,
				strings.Join(names, ", "))
		}
	}
	var kept []manufacture.Maturity
	for _, row := range rows {
		if (family == "" || row.Family == family) &&
			(len(kinds) == 0 || slices.Contains(kinds, row.Name)) {
			kept = append(kept, row)
		}
	}
	return kept, nil
}

// maturityColumns are the table's heading, tab apart.
const maturityColumns = "kind\tfamily\tparts\tpieces\tmesh faces\tlooks\t" +
	"lights\tdetails\tsize, metres\tmeasured\tpicked"

// columnPadding is the spaces the table puts after each column's widest
// cell.
const columnPadding = 2

// writeMaturity prints one line a kind, in columns, and with listed the
// names of its numbers beneath it.
func writeMaturity(out io.Writer, rows []manufacture.Maturity, listed bool) {
	table := tabwriter.NewWriter(out, 0, 0, columnPadding, ' ', 0)
	fmt.Fprintln(table, maturityColumns)
	for _, row := range rows {
		fmt.Fprintf(table,
			"%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\t%.1f x %.1f x %.1f\t%d\t%d\n",
			row.Name, row.Family, row.Parts, row.Pieces, row.MeshFaces,
			row.Looks, row.Lights, strings.Join(row.Details, " "),
			row.Size[0], row.Size[1], row.Size[2],
			len(row.Measured), len(row.Picked))
		if listed {
			for _, name := range row.Measured {
				fmt.Fprintf(table, "\tmeasured: %s\n", name)
			}
			for _, name := range row.Picked {
				fmt.Fprintf(table, "\tpicked: %s\n", name)
			}
		}
	}
	table.Flush()
}
