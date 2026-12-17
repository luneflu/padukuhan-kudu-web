package surat

import (
	"bytes"
	"fmt"
	"strings"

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

// RenderPDF draws the Surat Pengantar on half-F4 (215x165mm) landscape.
func RenderPDF(s Surat) ([]byte, error) {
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
	signatures(pdf, s, y)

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
		{"Tempat, tgl. lahir", s.TempatLahir + ", " + s.TanggalLahir},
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

	// Two columns keep the form short enough for half-F4 landscape.
	const gutter = 3.0
	labelW := 26.0
	colGap := 8.0
	colW := (width() - colGap) / 2
	valueW := colW - labelW - gutter

	half := (len(rows) + 1) / 2
	for i := 0; i < half; i++ {
		for col := 0; col < 2; col++ {
			idx := i + col*half
			if idx >= len(rows) {
				continue
			}
			x := ml + float64(col)*(colW+colGap)
			pdf.SetXY(x, y)
			pdf.CellFormat(labelW, 3.9, rows[idx][0], "", 0, "L", false, 0, "")
			pdf.SetXY(x+labelW, y)
			pdf.CellFormat(gutter, 3.9, ":", "", 0, "L", false, 0, "")
			pdf.SetXY(x+labelW+gutter, y)
			pdf.MultiCell(valueW, 3.9, rows[idx][1], "", "L", false)
		}
		y += 3.9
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
	pdf.CellFormat(width(), 4.5, fmt.Sprintf("%s, .................. %d", s.Padukuhan, yearOf(s)), "", 0, "R", false, 0, "")
	return y + 6
}

func signatures(pdf *fpdf.Fpdf, s Surat, y float64) {
	colW3 := width() / 3
	const dots = "(...........................................)"
	const dotsGap = 8.0

	pdf.SetFont("Times", "", 9.5)

	// Ketua RT sits alone, centred in the middle column.
	pdf.SetXY(ml+colW3, y)
	pdf.CellFormat(colW3, 4.5, "Ketua RT", "", 0, "C", false, 0, "")
	ketuaDotsY := y + 4.5 + dotsGap
	pdf.SetXY(ml+colW3, ketuaDotsY)
	pdf.CellFormat(colW3, 4, dots, "", 0, "C", false, 0, "")

	// Second row: Dukuh (left) and Ketua RW (right).
	rowY := ketuaDotsY + 4 + 5
	cols := []struct {
		label string
		x     float64
	}{
		{"Mengetahui :\nDukuh", ml},
		{"Mengetahui :\nKetua RW", ml + colW3*2},
	}

	for _, c := range cols {
		pdf.SetXY(c.x, rowY)
		pdf.MultiCell(colW3, 4.2, c.label, "", "C", false)
		pdf.SetXY(c.x, pdf.GetY()+dotsGap)
		pdf.CellFormat(colW3, 4, dots, "", 0, "C", false, 0, "")
	}

	// Pinned to the bottom margin (inside the auto page-break guard).
	pdf.SetFont("Times", "", 8)
	pdf.SetXY(ml, pageH-mt-5)
	pdf.CellFormat(width(), 4,
		"Dinas Kependudukan dan Pencatatan Sipil Kabupaten "+dot(s.Kabupaten),
		"", 0, "C", false, 0, "")
}

func dot(s string) string {
	if s == "" {
		return "...................."
	}
	return s
}

func yearOf(s Surat) int { return s.CreatedAt.Year() }
