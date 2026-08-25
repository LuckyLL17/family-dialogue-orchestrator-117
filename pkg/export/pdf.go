package export

import (
	"fmt"
	"strings"
)

func BuildPDF(text string) []byte {
	clean := strings.ReplaceAll(strings.ReplaceAll(text, "\\", "\\\\"), "(", "\\(")
	clean = strings.ReplaceAll(clean, ")", "\\)")
	stream := fmt.Sprintf("BT /F1 11 Tf 50 760 Td 14 TL (%s) Tj ET", strings.ReplaceAll(clean, "\n", ") Tj T* ("))
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>", fmt.Sprintf("<< /Length %d >>\\nstream\\n%s\\nendstream", len(stream), stream)}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for i, o := range objects {
		offsets = append(offsets, b.Len())
		b.WriteString(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", i+1, o))
	}
	xref := b.Len()
	b.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(objects)+1))
	for _, off := range offsets[1:] {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", off))
	}
	b.WriteString(fmt.Sprintf("trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(objects)+1, xref))
	return []byte(b.String())
}
