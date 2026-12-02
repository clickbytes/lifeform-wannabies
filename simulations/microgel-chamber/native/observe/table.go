package observe

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	microgel "github.com/clickbytes/lifeform-wannabies/simulations/microgel-chamber"
)

// embeddedTable parses chen-size.tsv once. The data is compiled into the
// binary, so a malformed file is a build defect and panics on first use.
var embeddedTable = sync.OnceValue(func() map[SizeKey]float64 {
	table, err := parseSizeTable(string(microgel.ChenSizeTSV))
	if err != nil {
		panic("observe: chen-size.tsv: " + err.Error())
	}
	return table
})

// parseSizeTable reads the tab-separated table by column name, as the Python
// csv.DictReader does. A repeated condition keeps its last row.
func parseSizeTable(text string) (map[SizeKey]float64, error) {
	names := [3]string{"temperature_c", "ph", "mean_size_um"}
	var columns [3]int
	table := map[SizeKey]float64{}
	header := true
	for number, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if header {
			header = false
			for i, name := range names {
				columns[i] = -1
				for j, field := range fields {
					if field == name {
						columns[i] = j
					}
				}
				if columns[i] < 0 {
					return nil, fmt.Errorf("missing column %q", name)
				}
			}
			continue
		}
		var row [3]float64
		for i, column := range columns {
			if column >= len(fields) {
				return nil, fmt.Errorf("line %d: missing %s", number+1, names[i])
			}
			value, err := strconv.ParseFloat(strings.TrimSpace(fields[column]), 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: %s: %w", number+1, names[i], err)
			}
			row[i] = value
		}
		table[SizeKey{row[0], row[1]}] = row[2]
	}
	if header {
		return nil, fmt.Errorf("no header row")
	}
	return table, nil
}
