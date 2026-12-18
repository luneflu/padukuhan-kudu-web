package surat

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

const (
	// Half F4: 215 mm x 165 mm, landscape.
	pageW = 215.0
	pageH = 165.0
	ml    = 12.0
	mr    = 12.0
	mt    = 8.0
)

// Officials carries the names printed above the signature lines.
// Empty strings fall back to blank dotted lines.
type Officials struct {
	KetuaRT string
	KetuaRW string
	Dukuh   string
}

// RenderPDF draws the Surat Pengantar on half-F4 (215x165mm) landscape.
func RenderPDF(s Surat, o Officials) ([]byte, error) {
	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           fpdf.SizeType{Wd: pageW, Ht: pageH},
	})
	pdf.SetMargins(ml, mt, mr)
	pdf.SetAutoPageBreak(true, mt)
	pdf.AddPage()

	y := kop(pdf, s, mt)
	y = header(pdf, s, y)
	y = body(pdf, s, y)
	y = closing(pdf, s, y)
	signatures(pdf, s, o, y)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func width() float64 { return pageW - ml - mr }

// kop draws the letterhead, all bold uppercase.
func kop(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "B", 10)
	line := func(text string) {
		pdf.SetXY(ml, y)
		pdf.CellFormat(width(), 4.5, strings.ToUpper(text), "", 1, "C", false, 0, "")
		y += 4.5
	}

	line(fmt.Sprintf("PENGURUS RT %s RW %s PADUKUHAN %s", dot(s.RT), dot(s.RW), dot(s.Padukuhan)))
	line(fmt.Sprintf("DESA %s KECAMATAN %s", dot(s.Desa), dot(s.Kecamatan)))
	line(fmt.Sprintf("KABUPATEN %s", dot(s.Kabupaten)))

	y += 1
	pdf.SetLineWidth(0.6)
	pdf.Line(ml, y, pageW-mr, y)
	y += 1.2
	pdf.SetLineWidth(0.25)
	pdf.Line(ml, y, pageW-mr, y)
	return y + 4
}

func header(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "B", 12)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 5.5, "SURAT PENGANTAR", "", 1, "C", false, 0, "")
	y += 5.5

	pdf.SetFont("Times", "B", 10)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 5, "NO. : "+s.Nomor, "", 1, "C", false, 0, "")
	return y + 6
}

// body draws the narrative paragraph and the label/value rows.
func body(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "", 9.5)

	intro := fmt.Sprintf(
		"Yang bertanda tangan di bawah ini RT %s, RW %s, Padukuhan %s, Desa %s, Kecamatan %s, Kabupaten %s memberikan surat pengantar kepada :",
		dot(s.RT), dot(s.RW), dot(s.Padukuhan), dot(s.Desa), dot(s.Kecamatan), dot(s.Kabupaten),
	)
	pdf.SetXY(ml, y)
	pdf.MultiCell(width(), 4.0, intro, "", "J", false)
	y = pdf.GetY() + 1.5

	rows := [][2]string{
		{"Nama", s.Nama},
		{"Tempat, tgl. lahir", dot(s.TempatLahir) + ", " + tglLahirIndo(s.TanggalLahir)},
		{"Jenis kelamin", s.JenisKelamin},
		{"Status perkawinan", s.StatusPerkawinan},
		{"Agama", s.Agama},
		{"Pendidikan", s.Pendidikan},
		{"Golongan darah", s.GolonganDarah},
		{"Pekerjaan", s.Pekerjaan},
		{"Alamat", s.Alamat},
		{"No. KK", s.NoKK},
		{"NIK", s.NIK},
		{"Keperluan", s.Keperluan},
	}

	const gutter = 2.0
	labelW := 30.0
	valueW := width() - labelW - gutter

	for _, row := range rows {
		pdf.SetXY(ml, y)
		pdf.CellFormat(labelW, 3.6, row[0], "", 0, "L", false, 0, "")
		pdf.SetXY(ml+labelW, y)
		pdf.CellFormat(gutter, 3.6, ":", "", 0, "L", false, 0, "")
		pdf.SetXY(ml+labelW+gutter, y)
		lines := pdf.SplitLines([]byte(row[1]), valueW)
		pdf.MultiCell(valueW, 3.6, row[1], "", "L", false)
		h := float64(len(lines)) * 3.6
		if h < 3.6 {
			h = 3.6
		}
		y += h
	}

	return y + 2
}

func closing(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "", 9.5)
	pdf.SetXY(ml, y)
	pdf.MultiCell(width(), 4.2,
		"Demikian surat pengantar ini diberikan kepada yang bersangkutan untuk dapat digunakan sebagaimana mestinya.",
		"", "J", false)
	y = pdf.GetY() + 1

	pdf.SetFont("Times", "I", 8)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 4, "* Coret yang tidak perlu", "", 1, "L", false, 0, "")
	y = pdf.GetY() + 4

	pdf.SetFont("Times", "", 9.5)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 4.5, fmt.Sprintf("%s, %s", dot(s.Padukuhan), tanggalIndo(s.CreatedAt)), "", 0, "R", false, 0, "")
	return y + 16
}

func signatures(pdf *fpdf.Fpdf, s Surat, o Officials, y float64) {
	colW3 := width() / 3
	const dots = "(...........................................)"
	const dotsGap = 8.0

	pdf.SetFont("Times", "", 9.5)

	// How far above "Mengetahui" the Ketua RT block sits. 0 = aligned.
	const ketuaRTUp = 0.0

	// Dukuh and Ketua RW share this baseline.
	mengetahuiY := y

	// Ketua RT: same baseline as Mengetahui, minus the tuning offset.
	ketuaY := mengetahuiY - ketuaRTUp
	pdf.SetXY(ml+colW3, ketuaY)
	pdf.MultiCell(colW3, 4.2, "Ketua RT", "", "C", false)
	if o.KetuaRT != "" {
		pdf.SetXY(ml+colW3, ketuaY+4.2+1)
		pdf.CellFormat(colW3, 4, o.KetuaRT, "", 0, "C", false, 0, "")
		pdf.SetXY(ml+colW3, ketuaY+4.2+5)
		pdf.CellFormat(colW3, 4, dots, "", 0, "C", false, 0, "")
	} else {
		pdf.SetXY(ml+colW3, ketuaY+4.2+4.2+dotsGap)
		pdf.CellFormat(colW3, 4, dots, "", 0, "C", false, 0, "")
	}

	for _, c := range []struct {
		label string
		x     float64
	}{
		{"Mengetahui :\nDukuh", ml},
		{"Mengetahui :\nKetua RW", ml + colW3*2},
	} {
		pdf.SetXY(c.x, mengetahuiY)
		pdf.MultiCell(colW3, 4.2, c.label, "", "C", false)
		name := ""
		switch c.x {
		case ml:
			name = o.Dukuh
		default:
			name = o.KetuaRW
		}
		if name != "" {
			pdf.SetXY(c.x, mengetahuiY+4.2+3)
			pdf.CellFormat(colW3, 4, name, "", 0, "C", false, 0, "")
			pdf.SetXY(c.x, mengetahuiY+4.2+7)
			pdf.CellFormat(colW3, 4, dots, "", 0, "C", false, 0, "")
		} else {
			pdf.SetXY(c.x, mengetahuiY+4.2+4.2+dotsGap)
			pdf.CellFormat(colW3, 4, dots, "", 0, "C", false, 0, "")
		}
	}

	// Pinned to the bottom margin (inside the auto page-break guard).
	pdf.SetFont("Times", "", 8)
	pdf.SetXY(ml, pageH-mt-5)
	pdf.CellFormat(width(), 4,
		"Dinas Kependudukan dan Pencatatan Sipil Kabupaten "+dot(s.Kabupaten),
		"", 0, "C", false, 0, "")
}

// tglLahirIndo turns "1990-05-12" into "12 Mei 1990".
func tglLahirIndo(v string) string {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(v))
	if err != nil {
		return dot(v)
	}
	return tanggalIndo(t)
}

func dot(s string) string {
	if s == "" {
		return "...................."
	}
	return s
}

var bulanIndo = [...]string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

// tanggalIndo renders "17 Desember 2026" from a timestamp.
func tanggalIndo(t time.Time) string {
	if t.IsZero() {
		t = time.Now()
	}
	return fmt.Sprintf("%d %s %d", t.Day(), bulanIndo[int(t.Month())-1], t.Year())
}
