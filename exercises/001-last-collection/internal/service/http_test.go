package service

import (
	"strings"
	"testing"
)

func TestBookingInput(t *testing.T) {
	valid := `{"reference":"a_2-3","window_id":42,"parcels":12}`
	req, err := decode(strings.NewReader(valid))
	if err != nil || req.Parcels != 12 || req.Reference != "a_2-3" || req.WindowID != 42 {
		t.Fatal(req, err)
	}
	for _, input := range []string{
		"", "null", "{}", valid + "{}", valid + "x",
		strings.Replace(valid, "12", "13", 1), strings.Replace(valid, "12", "0", 1),
		strings.Replace(valid, "42", "-1", 1), strings.Replace(valid, "42", "2147483648", 1),
		strings.Replace(valid, "a_2-3", "a/b", 1), strings.Replace(valid, "a_2-3", strings.Repeat("a", 65), 1),
		strings.Replace(valid, "}", `,"price":100}`, 1),
	} {
		if _, err := decode(strings.NewReader(input)); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
