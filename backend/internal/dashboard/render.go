package dashboard

// Penulis file ekspor laporan dengan pustaka standar Go (I7-3, dokumen 44): Excel .xlsx (SpreadsheetML minimal,
// sel teks inline sehingga tidak pernah dievaluasi sebagai rumus) dan PDF tabel sederhana dengan font standar PDF
// Helvetica (WinAnsiEncoding, tanpa font tertanam).

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type exportDoc struct {
	def        *reportDef
	res        *reportResult
	filterText []string
}

var idMonths = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// idDate: "2026-11-02" → "02 Nov 2026".
func idDate(s string) string {
	t, err := time.Parse(dateFmt, s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%02d %s %d", t.Day(), idMonths[t.Month()-1], t.Year())
}

// idMonth: "2026-11" → "Nov 2026".
func idMonth(s string) string {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return s
	}
	return idMonths[t.Month()-1] + " " + strconv.Itoa(t.Year())
}

// groupDigits: "1234567" → "1.234.567".
func groupDigits(s string) string {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// idDecimal: "1234567.50" → "1.234.567,50"; bila trim, desimal yang seluruhnya nol dihilangkan.
func idDecimal(s string, trim bool) string {
	ip, fp, _ := strings.Cut(s, ".")
	if trim && strings.Trim(fp, "0") == "" {
		fp = ""
	}
	out := groupDigits(ip)
	if fp != "" {
		out += "," + fp
	}
	return out
}

// display: teks sel untuk PDF.
func display(c column, v any) string {
	if v == nil {
		return "—"
	}
	switch c.Kind {
	case kInt:
		if n, ok := v.(int64); ok {
			return groupDigits(strconv.FormatInt(n, 10))
		}
	case kMoney:
		if s, ok := v.(string); ok {
			return idDecimal(s, true)
		}
	case kNumber:
		if s, ok := v.(string); ok {
			return idDecimal(s, true)
		}
	case kDate:
		if s, ok := v.(string); ok {
			return idDate(s)
		}
	case kMonth:
		if s, ok := v.(string); ok {
			return idMonth(s)
		}
	case kStatus:
		return statusLabel(c, v)
	}
	return fmt.Sprint(v)
}

func numeric(kind string) bool { return kind == kInt || kind == kMoney || kind == kNumber }

func (e *exportDoc) totalLabel() string {
	return "Total (" + groupDigits(strconv.FormatInt(e.res.RowCount, 10)) + " baris)"
}

func (e *exportDoc) generated() string {
	return "Dibuat " + e.res.GeneratedAt.In(time.Local).Format("02-01-2006 15:04")
}

func (e *exportDoc) hasTotals() bool {
	for _, c := range e.def.Columns {
		if c.Total {
			return true
		}
	}
	return false
}

// ---------- XLSX ----------

func xmlText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r != 0xFFFE && r != 0xFFFF && !(r >= 0xD800 && r <= 0xDFFF):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func colName(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// Gaya sel di styles.xml.
const (
	stDefault = iota
	stHeader
	stInt
	stMoney
	stTitle
	stTotalInt
	stTotalMoney
	stDate
	stTotalText
	stNumber
	stTotalNumber
)

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<numFmts count="3"><numFmt numFmtId="164" formatCode="#,##0"/><numFmt numFmtId="165" formatCode="#,##0.00"/><numFmt numFmtId="166" formatCode="dd mmm yyyy"/></numFmts>
<fonts count="3"><font><sz val="10"/><name val="Calibri"/></font><font><b/><sz val="10"/><name val="Calibri"/></font><font><b/><sz val="14"/><name val="Calibri"/></font></fonts>
<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFEFEAE4"/></patternFill></fill></fills>
<borders count="2"><border/><border><top style="thin"/></border></borders>
<cellStyleXfs count="1"><xf/></cellStyleXfs>
<cellXfs count="11">
<xf/>
<xf fontId="1" fillId="2" applyFont="1" applyFill="1"/>
<xf numFmtId="164" applyNumberFormat="1"/>
<xf numFmtId="165" applyNumberFormat="1"/>
<xf fontId="2" applyFont="1"/>
<xf numFmtId="164" fontId="1" borderId="1" applyNumberFormat="1" applyFont="1" applyBorder="1"/>
<xf numFmtId="165" fontId="1" borderId="1" applyNumberFormat="1" applyFont="1" applyBorder="1"/>
<xf numFmtId="166" applyNumberFormat="1"/>
<xf fontId="1" borderId="1" applyFont="1" applyBorder="1"/>
<xf numFmtId="0" applyNumberFormat="1"/>
<xf numFmtId="0" fontId="1" borderId="1" applyNumberFormat="1" applyFont="1" applyBorder="1"/>
</cellXfs>
</styleSheet>`

type sheet struct {
	b   strings.Builder
	row int
}

func (s *sheet) start() { s.row++; fmt.Fprintf(&s.b, `<row r="%d">`, s.row) }
func (s *sheet) end()   { s.b.WriteString(`</row>`) }

func (s *sheet) str(col int, v string, style int) {
	fmt.Fprintf(&s.b, `<c r="%s%d" t="inlineStr" s="%d"><is><t xml:space="preserve">%s</t></is></c>`, colName(col), s.row, style, xmlText(v))
}

func (s *sheet) num(col int, v string, style int) {
	fmt.Fprintf(&s.b, `<c r="%s%d" s="%d"><v>%s</v></c>`, colName(col), s.row, style, v)
}

// excelDate: nomor seri tanggal Excel (sistem 1900).
func excelDate(s string) (string, bool) {
	t, err := time.Parse(dateFmt, s)
	if err != nil {
		return "", false
	}
	return strconv.Itoa(int(t.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24)), true
}

func (s *sheet) cell(col int, c column, v any, total bool) {
	if v == nil {
		return
	}
	pick := func(normal, tot int) int {
		if total {
			return tot
		}
		return normal
	}
	switch c.Kind {
	case kInt:
		if n, ok := v.(int64); ok {
			s.num(col, strconv.FormatInt(n, 10), pick(stInt, stTotalInt))
			return
		}
	case kMoney:
		if x, ok := v.(string); ok {
			s.num(col, x, pick(stMoney, stTotalMoney))
			return
		}
	case kNumber:
		if x, ok := v.(string); ok {
			s.num(col, x, pick(stNumber, stTotalNumber))
			return
		}
	case kDate:
		if x, ok := v.(string); ok {
			if serial, ok := excelDate(x); ok {
				s.num(col, serial, stDate)
				return
			}
		}
	case kMonth:
		if x, ok := v.(string); ok {
			s.str(col, idMonth(x), stDefault)
			return
		}
	case kStatus:
		s.str(col, statusLabel(c, v), stDefault)
		return
	}
	s.str(col, fmt.Sprint(v), stDefault)
}

func sheetName(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return ' '
		}
		return r
	}, s)
	if utf8.RuneCountInString(s) > 31 {
		s = string([]rune(s)[:31])
	}
	return s
}

func (e *exportDoc) xlsx() ([]byte, error) {
	cols := e.def.Columns
	var sh sheet
	sh.start()
	sh.str(0, e.def.Label, stTitle)
	sh.end()
	for _, t := range append(append([]string{}, e.filterText...), e.generated()) {
		sh.start()
		sh.str(0, t, stDefault)
		sh.end()
	}
	sh.row++ // baris kosong
	sh.start()
	header := sh.row
	for i, c := range cols {
		sh.str(i, c.Label, stHeader)
	}
	sh.end()
	widths := make([]int, len(cols))
	for i, c := range cols {
		widths[i] = utf8.RuneCountInString(c.Label)
	}
	for _, r := range e.res.Rows {
		sh.start()
		for i, c := range cols {
			sh.cell(i, c, r[c.Key], false)
			if n := utf8.RuneCountInString(display(c, r[c.Key])); n > widths[i] {
				widths[i] = n
			}
		}
		sh.end()
	}
	if e.hasTotals() {
		sh.start()
		for i, c := range cols {
			switch {
			case i == 0:
				sh.str(0, e.totalLabel(), stTotalText)
			case c.Total:
				sh.cell(i, c, e.res.Totals[c.Key], true)
			default:
				sh.str(i, "", stTotalText)
			}
		}
		sh.end()
	}
	var cw strings.Builder
	cw.WriteString("<cols>")
	for i, w := range widths {
		if w < 8 {
			w = 8
		}
		if w > 50 {
			w = 50
		}
		fmt.Fprintf(&cw, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, i+1, i+1, w+2)
	}
	cw.WriteString("</cols>")
	sheetXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		fmt.Sprintf(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="%d" topLeftCell="A%d" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`, header, header+1) +
		cw.String() + `<sheetData>` + sh.b.String() + `</sheetData></worksheet>`
	files := []struct{ name, body string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="` + xmlText(sheetName(e.def.Label)) + `" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"xl/styles.xml", stylesXML},
		{"xl/worksheets/sheet1.xml", sheetXML},
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := z.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ---------- PDF ----------

// Lebar glyph Helvetica dan Helvetica-Bold (AFM standar, per 1000 unit) untuk karakter 32–126.
var (
	helv = [95]int{278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556,
		556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556,
		833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, 333, 556, 556, 500, 556,
		556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260,
		334, 584}
	helvBold = [95]int{278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556,
		556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611, 975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611,
		833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556, 333, 556, 611, 556, 611,
		556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611, 611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280,
		389, 584}
)

// winAnsi: teks UTF-8 ke byte WinAnsiEncoding; karakter di luar tabel diganti padanan atau '?'.
func winAnsi(s string) []byte {
	special := map[rune]byte{'€': 0x80, '‚': 0x82, '„': 0x84, '…': 0x85, '‘': 0x91, '’': 0x92, '“': 0x93, '”': 0x94,
		'•': 0x95, '–': 0x96, '—': 0x97, '™': 0x99}
	out := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r == '≤':
			out = append(out, '<', '=')
		case r == '≥':
			out = append(out, '>', '=')
		case r >= 32 && r <= 126, r >= 0xA0 && r <= 0xFF:
			out = append(out, byte(r))
		case special[r] != 0:
			out = append(out, special[r])
		default:
			out = append(out, '?')
		}
	}
	return out
}

func glyphW(b byte, bold bool) int {
	switch {
	case b >= 32 && b <= 126:
		if bold {
			return helvBold[b-32]
		}
		return helv[b-32]
	case b == 0x97:
		return 1000
	case b == 0x85:
		return 1000
	default:
		return 556
	}
}

func textW(t []byte, size float64, bold bool) float64 {
	n := 0
	for _, b := range t {
		n += glyphW(b, bold)
	}
	return float64(n) * size / 1000
}

// fit memotong teks dengan "..." agar muat di lebar w.
func fit(t []byte, size, w float64, bold bool) []byte {
	if textW(t, size, bold) <= w {
		return t
	}
	dots := textW([]byte("..."), size, bold)
	for len(t) > 0 && textW(t, size, bold)+dots > w {
		t = t[:len(t)-1]
	}
	return append(append([]byte{}, t...), '.', '.', '.')
}

func pdfStr(t []byte) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, c := range t {
		if c == '(' || c == ')' || c == '\\' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	b.WriteByte(')')
	return b.String()
}

const (
	pageW, pageH = 842.0, 595.0 // A4 lanskap
	margin       = 36.0
	fontSize     = 8.0
	rowH         = 14.0
	cellPad      = 4.0
)

type pdfPage struct{ b strings.Builder }

func (p *pdfPage) text(x, y float64, t []byte, size float64, bold bool) {
	f := "F1"
	if bold {
		f = "F2"
	}
	fmt.Fprintf(&p.b, "BT /%s %.1f Tf %.2f %.2f Td %s Tj ET\n", f, size, x, y, pdfStr(t))
}

func (p *pdfPage) rect(x, y, w, h float64, gray float64) {
	fmt.Fprintf(&p.b, "%.3f g %.2f %.2f %.2f %.2f re f 0 g\n", gray, x, y, w, h)
}

func (p *pdfPage) line(x1, y1, x2, y2 float64) {
	fmt.Fprintf(&p.b, "0.6 G 0.5 w %.2f %.2f m %.2f %.2f l S 0 G\n", x1, y1, x2, y2)
}

func (e *exportDoc) pdf() ([]byte, error) {
	cols := e.def.Columns
	cells := make([][][]byte, len(e.res.Rows))
	avail := pageW - 2*margin
	widths := make([]float64, len(cols))
	for i, c := range cols {
		widths[i] = textW(winAnsi(c.Label), fontSize, true)
	}
	for ri, r := range e.res.Rows {
		cells[ri] = make([][]byte, len(cols))
		for i, c := range cols {
			t := winAnsi(display(c, r[c.Key]))
			cells[ri][i] = t
			if w := textW(t, fontSize, false); w > widths[i] {
				widths[i] = w
			}
		}
	}
	var totals [][]byte
	if e.hasTotals() {
		totals = make([][]byte, len(cols))
		for i, c := range cols {
			switch {
			case i == 0:
				totals[i] = winAnsi(e.totalLabel())
			case c.Total:
				totals[i] = winAnsi(display(c, e.res.Totals[c.Key]))
				if w := textW(totals[i], fontSize, true); w > widths[i] {
					widths[i] = w
				}
			}
		}
	}
	sum := 0.0
	for i := range widths {
		widths[i] = minF(widths[i], 220) + 2*cellPad
		sum += widths[i]
	}
	for i := range widths {
		widths[i] *= avail / sum
	}
	headerTop := pageH - margin - 18 - float64(len(e.filterText)+1)*11 - 8
	perFirst := int((headerTop-margin-20)/rowH) - 1
	avH := pageH - 2*margin - 20
	perNext := int(avH/rowH) - 1
	body := len(cells)
	if totals != nil {
		body++
	}
	pages := 1
	if body > perFirst {
		pages += (body - perFirst + perNext - 1) / perNext
	}
	var streams []string
	idx := 0
	for pg := 0; pg < pages; pg++ {
		p := &pdfPage{}
		top := pageH - margin
		n := perNext
		if pg == 0 {
			p.text(margin, top-14, winAnsi(e.def.Label), 14, true)
			y := top - 30
			for _, t := range append(append([]string{}, e.filterText...), e.generated()) {
				p.text(margin, y, winAnsi(t), 9, false)
				y -= 11
			}
			top = headerTop
			n = perFirst
		}
		// Kepala tabel di setiap halaman.
		p.rect(margin, top-rowH, avail, rowH, 0.92)
		x := margin
		for i, c := range cols {
			t := fit(winAnsi(c.Label), fontSize, widths[i]-2*cellPad, true)
			tx := x + cellPad
			if numeric(c.Kind) {
				tx = x + widths[i] - cellPad - textW(t, fontSize, true)
			}
			p.text(tx, top-rowH+4, t, fontSize, true)
			x += widths[i]
		}
		y := top - rowH
		for k := 0; k < n && idx < body; k, idx = k+1, idx+1 {
			row, bold := totals, true
			if idx < len(cells) {
				row, bold = cells[idx], false
			} else {
				p.line(margin, y, margin+avail, y)
			}
			x = margin
			for i, c := range cols {
				t := fit(row[i], fontSize, widths[i]-2*cellPad, bold)
				tx := x + cellPad
				if numeric(c.Kind) {
					tx = x + widths[i] - cellPad - textW(t, fontSize, bold)
				}
				p.text(tx, y-rowH+4, t, fontSize, bold)
				x += widths[i]
			}
			y -= rowH
			if idx < len(cells) {
				p.line(margin, y, margin+avail, y)
			}
		}
		foot := winAnsi(fmt.Sprintf("Halaman %d dari %d", pg+1, pages))
		p.text(pageW-margin-textW(foot, 8, false), margin-16, foot, 8, false)
		streams = append(streams, p.b.String())
	}
	return assemblePDF(streams), nil
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// assemblePDF: katalog (1), daftar halaman (2), font (3, 4), lalu pasangan halaman + isi.
func assemblePDF(streams []string) []byte {
	var buf bytes.Buffer
	offsets := []int{0}
	obj := func(body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets)-1, body)
	}
	buf.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	kids := make([]string, len(streams))
	for i := range streams {
		kids[i] = strconv.Itoa(5+2*i) + " 0 R"
	}
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(streams)))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, s := range streams {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			pageW, pageH, 6+2*i))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(s), s))
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, o := range offsets[1:] {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return buf.Bytes()
}
