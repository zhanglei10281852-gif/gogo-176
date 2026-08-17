package weave

import (
	"strings"
	"testing"

	"loomcard/internal/draft"
)

const rosepath = `# name: Rosepath
# about: a four-shaft point threading, which makes every pick different from the last
shafts 4
treadles 4
threading 1 2 3 4 3 2
tieup 1 1 2
tieup 2 2 3
tieup 3 3 4
tieup 4 1 4
treadling 1 2 3 4
`

// TestEveryPickKeepsItsOwnCrossings covers the drawdown pick by pick. A drawdown
// is a picture of cloth, and the whole information in it is that the picks differ
// from one another: a twill moves its line along by one end each pick, a point
// threading turns it back on itself, and a cloth in which every pick reads the
// same is not cloth at all but a set of stripes. Every pick therefore has to keep
// the crossings that were worked out for it, from the moment it is worked out
// until the drawdown is read.
func TestEveryPickKeepsItsOwnCrossings(t *testing.T) {
	d, err := draft.ParseString("rosepath.wif", rosepath)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	c, err := Drawdown(d)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}
	if c.Picks() != 4 || c.Ends() != 6 {
		t.Fatalf("%d picks by %d ends, want 4 by 6", c.Picks(), c.Ends())
	}
	want := strings.Join([]string{
		"##...#",
		".##.##",
		"..###.",
		"#..#..",
	}, "\n") + "\n"
	if got := c.Grid(); got != want {
		t.Fatalf("the cloth came out as\n%swant\n%s", got, want)
	}

	// No two picks of this cloth are alike, and none of them is the last one.
	rows := make([]string, 0, c.Picks())
	for pick := 1; pick <= c.Picks(); pick++ {
		rows = append(rows, mark(c.Row(pick)))
	}
	seen := make(map[string]int, len(rows))
	for pick, row := range rows {
		if before, ok := seen[row]; ok {
			t.Fatalf("pick %d reads the same as pick %d: %q", pick+1, before, row)
		}
		seen[row] = pick + 1
	}
	last := rows[len(rows)-1]
	for pick, row := range rows[:len(rows)-1] {
		if row == last {
			t.Fatalf("pick %d has been overwritten with the last pick: %q", pick+1, row)
		}
	}

	// The crossings read the same whichever way they are asked for, so the rows and
	// the columns of the drawdown agree with each other.
	for pick := 1; pick <= c.Picks(); pick++ {
		row := c.Row(pick)
		for end := 1; end <= c.Ends(); end++ {
			if row[end-1] != c.Up(pick, end) {
				t.Fatalf("pick %d end %d reads %v in the row and %v on its own",
					pick, end, row[end-1], c.Up(pick, end))
			}
			if c.Column(end)[pick-1] != c.Up(pick, end) {
				t.Fatalf("pick %d end %d reads %v in the column and %v on its own",
					pick, end, c.Column(end)[pick-1], c.Up(pick, end))
			}
		}
	}

	// Each pick raises exactly the two shafts its treadle is tied to, which is two
	// ends of the four straight ones and one or two of the turn.
	over := make([]int, 0, c.Picks())
	for pick := 1; pick <= c.Picks(); pick++ {
		count := 0
		for _, up := range c.Row(pick) {
			if up {
				count++
			}
		}
		over = append(over, count)
	}
	if got, want := fmtInts(over), "3 4 3 2"; got != want {
		t.Fatalf("the picks cover %s ends, want %s", got, want)
	}

	// A straight twill is the plainer case and shows the same thing: the line walks
	// across and comes back after four picks, never sooner.
	straight, err := draft.ParseString("twill.wif", twill)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	tw, err := Drawdown(straight)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}
	distinct := map[string]bool{}
	for pick := 1; pick <= tw.Picks(); pick++ {
		distinct[mark(tw.Row(pick))] = true
	}
	if len(distinct) != 4 {
		t.Fatalf("the eight picks of a 2/2 twill come to %d different rows, want 4", len(distinct))
	}
	if mark(tw.Row(1)) != "##..##.." || mark(tw.Row(4)) != "#..##..#" {
		t.Fatalf("picks 1 and 4 read %q and %q", mark(tw.Row(1)), mark(tw.Row(4)))
	}
	// And the drawdown is a balanced cloth rather than a set of stripes.
	if got := tw.WarpFaced(); got != 0.5 {
		t.Fatalf("the face is %.4f warp, want a half", got)
	}
}

func mark(row []bool) string {
	var b strings.Builder
	for _, up := range row {
		if up {
			b.WriteByte('#')
		} else {
			b.WriteByte('.')
		}
	}
	return b.String()
}

func fmtInts(values []int) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		parts = append(parts, string(rune('0'+v)))
	}
	return strings.Join(parts, " ")
}
