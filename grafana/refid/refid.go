// Package refid is the rule for naming the queries and expressions of
// dashboards and alert rules.
//
// A ref id reaches whoever reads them: a table's "Value #<ref id>" column, the
// query editor, an alert's ref_id label and its $values. The A, B, C that
// Grafana's editors hand out mean nothing there, so a ref id here is a
// snake_case name for what its query holds: receive and transmit, health and
// unhealthy.
package refid

import (
	"fmt"
	"regexp"
)

var (
	snakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	// A letter, maybe numbered: a, b2. Snake case still, but no better.
	letter = regexp.MustCompile(`^[a-z][0-9]*$`)
)

// Check says what's wrong with ref as a ref id, if anything.
func Check(ref string) error {
	if !snakeCase.MatchString(ref) || letter.MatchString(ref) {
		return fmt.Errorf("ref id %q: name it in snake_case for what it holds "+
			"(e.g. receive, transmit; health, unhealthy), not A, B, C: "+
			"it reaches readers in table columns, the query editor, and alert labels", ref)
	}
	return nil
}
