package domain

import "testing"

func TestParseRanges(t *testing.T) {
	ranges, err := ParseRanges("1-3, 5, 8-10")
	if err != nil {
		t.Fatalf("ranges: %v", err)
	}
	if len(ranges) != 3 {
		t.Fatalf("se esperaban 3 rangos, se obtuvieron %d", len(ranges))
	}
	if ranges[0] != (PageRange{From: 1, To: 3}) {
		t.Fatalf("primer rango = %+v", ranges[0])
	}
	if ranges[1] != (PageRange{From: 5, To: 5}) {
		t.Fatalf("segundo rango = %+v", ranges[1])
	}
	if ranges[2] != (PageRange{From: 8, To: 10}) {
		t.Fatalf("tercer rango = %+v", ranges[2])
	}
}

func TestParseRangesInverted(t *testing.T) {
	ranges, err := ParseRanges("7-2")
	if err != nil {
		t.Fatalf("ranges: %v", err)
	}
	if ranges[0] != (PageRange{From: 2, To: 7}) {
		t.Fatalf("rango = %+v", ranges[0])
	}
}

func TestParseRangesInvalid(t *testing.T) {
	for _, spec := range []string{"", "abc", "0-3", "3-", "1-2-3"} {
		if _, err := ParseRanges(spec); err == nil {
			t.Fatalf("se esperaba un error para %q", spec)
		}
	}
}

func TestParseSelectionAll(t *testing.T) {
	pages, err := ParseSelection("all", 3)
	if err != nil {
		t.Fatalf("selection: %v", err)
	}
	if len(pages) != 3 || pages[0] != 1 || pages[2] != 3 {
		t.Fatalf("páginas = %v", pages)
	}
}

func TestParseSelectionRanges(t *testing.T) {
	pages, err := ParseSelection("1-3,5", 10)
	if err != nil {
		t.Fatalf("selection: %v", err)
	}
	want := []int{1, 2, 3, 5}
	if len(pages) != len(want) {
		t.Fatalf("páginas = %v", pages)
	}
	for i := range want {
		if pages[i] != want[i] {
			t.Fatalf("páginas = %v, se esperaba %v", pages, want)
		}
	}
}

func TestParseSelectionOutOfRange(t *testing.T) {
	if _, err := ParseSelection("1-20", 10); err == nil {
		t.Fatal("se esperaba un error al seleccionar páginas inexistentes")
	}
}

func TestSpans(t *testing.T) {
	spans := Spans(10, 3)
	if len(spans) != 4 {
		t.Fatalf("bloques = %+v", spans)
	}
	if spans[0] != (PageRange{From: 1, To: 3}) || spans[3] != (PageRange{From: 10, To: 10}) {
		t.Fatalf("bloques = %+v", spans)
	}
}

func TestSelectionString(t *testing.T) {
	got := SelectionString([]PageRange{{From: 1, To: 3}, {From: 5, To: 5}})
	if got != "1-3,5" {
		t.Fatalf("selección = %q", got)
	}
}
