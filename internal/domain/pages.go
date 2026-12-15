package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseRanges convierte "1-3,5-7" en una lista de rangos base 1.
// Acepta rangos invertidos ("5-1") y los normaliza.
func ParseRanges(spec string) ([]PageRange, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, fmt.Errorf("%w: no se indicó ningún rango de páginas", ErrInvalidRequest)
	}

	var ranges []PageRange
	for _, chunk := range strings.Split(spec, ",") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}

		parts := strings.Split(chunk, "-")
		switch len(parts) {
		case 1:
			n, err := strconv.Atoi(parts[0])
			if err != nil || n < 1 {
				return nil, fmt.Errorf("%w: página no válida %q", ErrInvalidRequest, chunk)
			}
			ranges = append(ranges, PageRange{From: n, To: n})
		case 2:
			from, errFrom := strconv.Atoi(strings.TrimSpace(parts[0]))
			to, errTo := strconv.Atoi(strings.TrimSpace(parts[1]))
			if errFrom != nil || errTo != nil || from < 1 || to < 1 {
				return nil, fmt.Errorf("%w: rango no válido %q", ErrInvalidRequest, chunk)
			}
			if from > to {
				from, to = to, from
			}
			ranges = append(ranges, PageRange{From: from, To: to})
		default:
			return nil, fmt.Errorf("%w: rango no válido %q", ErrInvalidRequest, chunk)
		}
	}

	if len(ranges) == 0 {
		return nil, fmt.Errorf("%w: no se indicó ningún rango de páginas", ErrInvalidRequest)
	}
	return ranges, nil
}

// Pages expande los rangos en la lista de páginas (base 1) que cubren,
// recortando los valores fuera del documento.
func (r PageRange) Pages(pageCount int) []int {
	var out []int
	for p := r.From; p <= r.To && p <= pageCount; p++ {
		if p >= 1 {
			out = append(out, p)
		}
	}
	return out
}

// SelectionString convierte los rangos en la sintaxis de selección de pdfcpu.
func SelectionString(ranges []PageRange) string {
	parts := make([]string, 0, len(ranges))
	for _, r := range ranges {
		if r.From == r.To {
			parts = append(parts, strconv.Itoa(r.From))
			continue
		}
		parts = append(parts, strconv.Itoa(r.From)+"-"+strconv.Itoa(r.To))
	}
	return strings.Join(parts, ",")
}

// RangesAsSelection convierte los rangos en la sintaxis de selección de
// pdfcpu (por ejemplo "1-3,7").
func (s SplitSpec) RangesAsSelection() []string {
	if len(s.Ranges) == 0 {
		return nil
	}
	return []string{SelectionString(s.Ranges)}
}

// ParseSelection interpreta "all" o "1-3,5" y devuelve las páginas
// seleccionadas, validadas contra el número de páginas del documento.
func ParseSelection(spec string, pageCount int) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" || strings.EqualFold(spec, "all") || spec == "-" {
		if pageCount <= 0 {
			return nil, ErrInvalidPDF
		}
		pages := make([]int, 0, pageCount)
		for p := 1; p <= pageCount; p++ {
			pages = append(pages, p)
		}
		return pages, nil
	}

	ranges, err := ParseRanges(spec)
	if err != nil {
		return nil, err
	}

	var pages []int
	seen := map[int]bool{}
	for _, r := range ranges {
		if r.From > pageCount || r.To > pageCount {
			return nil, fmt.Errorf("%w: el rango %d-%d supera las %d páginas del documento", ErrInvalidRequest, r.From, r.To, pageCount)
		}
		for _, p := range r.Pages(pageCount) {
			if !seen[p] {
				seen[p] = true
				pages = append(pages, p)
			}
		}
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("%w: la selección no contiene ninguna página válida", ErrInvalidRequest)
	}
	return pages, nil
}

// Spans divide pageCount en bloques consecutivos de tamaño n.
func Spans(pageCount, n int) []PageRange {
	if n < 1 {
		n = 1
	}
	var out []PageRange
	for start := 1; start <= pageCount; start += n {
		end := start + n - 1
		if end > pageCount {
			end = pageCount
		}
		out = append(out, PageRange{From: start, To: end})
	}
	return out
}
