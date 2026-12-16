package hasavshevet

import "testing"

// TestBuildIMOVEIN_LineComment verifies each line's comment reaches its stockMove,
// cleaned like the header remarks: Hashavshevet's MLAYIN puts the value inside a
// quoted SQL string, so single quotes are removed and newlines become ". ".
// A line without a comment stays blank.
func TestBuildIMOVEIN_LineComment(t *testing.T) {
	req := OrderRequest{
		DocumentType: "ORDER",
		Currency:     `ש"ח`,
		Details: []OrderLineItem{
			{SKU: "A1", Title: "Item A", Quantity: 1, Comment: "don't\ncut"},
			{SKU: "B2", Title: "Item B", Quantity: 2},
		},
	}

	_, moves := buildIMOVEIN(1, accountInfo{AccountKey: "C1"}, req, 1)

	if len(moves) != 2 {
		t.Fatalf("moves = %d, want 2", len(moves))
	}
	if got, want := moves[0].Comment, "dont. cut"; got != want {
		t.Errorf("moves[0].Comment = %q, want %q", got, want)
	}
	if got := moves[1].Comment; got != "" {
		t.Errorf("moves[1].Comment = %q, want empty", got)
	}
}
