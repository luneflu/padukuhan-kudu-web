package surat

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
)

const (
	ml = 20.0
	mr = 20.0
)

// RenderPDF draws the Surat Pengantar form matching the paper layout.
func RenderPDF(s Surat) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(ml, 15, mr)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	y := kop(pdf, s, 15)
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

func width() float64 { return 210 - ml - mr }

// kop draws the letterhead.
func kop(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "", 11)
	line := func(text string) {
		pdf.SetXY(ml, y)
		pdf.CellFormat(width(), 5, text, "", 1, "C", false, 0, "")
		y += 5
	}

	line(fmt.Sprintf("PENGURUS RT %s RW %s PADUKUHAN %s", dot(s.RT), dot(s.RW), dot(s.Padukuhan)))
	line(fmt.Sprintf("DESA %s KECAMATAN %s", dot(s.Desa), dot(s.Kecamatan)))
	pdf.SetFont("Times", "B", 11)
	line(fmt.Sprintf("KABUPATEN %s", dot(s.Kabupaten)))

	y += 1
	pdf.SetLineWidth(0.6)
	pdf.Line(ml, y, 210-mr, y)
	y += 1.2
	pdf.SetLineWidth(0.25)
	pdf.Line(ml, y, 210-mr, y)
	return y + 6
}

func header(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "B", 13)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 6, "SURAT PENGANTAR", "", 1, "C", false, 0, "")
	y += 6

	pdf.SetFont("Times", "B", 11)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 6, "NO. : "+s.Nomor, "", 1, "C", false, 0, "")
	return y + 8
}

// body draws the narrative paragraph and the 22mm key column with values.
func body(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "", 11)

	intro := fmt.Sprintf(
		"Yang bertanda tangan di bawah ini RT %s RW %s, Padukuhan %s Desa %s Kecamatan %s Kabupaten %s memberikan surat pengantar kepada :",
		dot(s.RT), dot(s.RW), dot(s.Padukuhan), dot(s.Desa), dot(s.Kecamatan), dot(s.Kabupaten),
	)
	pdf.SetXY(ml, y)
	pdf.MultiCell(width(), 5, intro, "", "J", false)
	y = pdf.GetY() + 2

	rows := [][2]string{
		{"Nama", s.Nama},
		{"Tempat tgl. Lahir", s.TempatLahir + ", " + s.TanggalLahir},
		{"Jenis Kelamin", s.JenisKelamin},
		{"Status Perkawinan", s.StatusPerkawinan},
		{"Agama", s.Agama},
		{"Pendidikan", s.Pendidikan},
		{"Golongan Darah", s.GolonganDarah},
		{"Pekerjaan", s.Pekerjaan},
		{"Alamat", s.Alamat},
		{"No. KK", s.NoKK},
		{"NIK", s.NIK},
		{"Keperluan", s.Keperluan},
	}

	const gutter = 2.0
	// Compute the widest label so the value column starts after it.
	labelW := 34.0
	valueW := width() - labelW - gutter

	top := y
	for _, row := range rows {
		pdf.SetXY(ml, y)
		pdf.CellFormat(labelW, 5, row[0], "", 0, "L", false, 0, "")
		pdf.SetXY(ml+labelW+gutter, y)
		lines := pdf.SplitLines([]byte(row[1]), valueW)
		pdf.MultiCell(valueW, 5, row[1], "", "L", false)
		h := float64(len(lines)) * 5
		if h < 5 {
			h = 5
		}
		y += h
	}

	// Dotted gutter between labels and values, like the paper form.
	pdf.SetDashPattern([]float64{0.6, 0.6}, 0.2)
	pdf.Line(ml+labelW+gutter/2, top, ml+labelW+gutter/2, y)
	pdf.SetDashPattern([]float64{}, 0)

	return y + 3
}

func closing(pdf *fpdf.Fpdf, s Surat, y float64) float64 {
	pdf.SetFont("Times", "", 11)
	pdf.SetXY(ml, y)
	pdf.MultiCell(width(), 5,
		"Demikian surat pengantar ini diberikan kepada yang bersangkutan untuk dapat digunakan sebagaimana mestinya.",
		"", "J", false)
	y = pdf.GetY() + 2

	pdf.SetFont("Times", "I", 9)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 5, "* Coret yang tidak perlu", "", 1, "L", false, 0, "")
	y = pdf.GetY() + 6

	// Date on the right.
	pdf.SetFont("Times", "", 11)
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 5, fmt.Sprintf("%s, .................. %d", s.Padukuhan, yearOf(s)), "", 0, "R", false, 0, "")
	return y + 12
}

func signatures(pdf *fpdf.Fpdf, s Surat, y float64) {
	colW := width() / 3

	pdf.SetFont("Times", "", 11)
	pdf.SetXY(ml+colW*1, y)
	pdf.CellFormat(colW, 5, "Ketua RT", "", 0, "C", false, 0, "")

	y += 26
	names := []struct {
		label string
		x     float64
	}{
		{"Mengetahui :\nDukuh", ml},
		{"", ml + colW},
		{"Mengetahui :\nKetua RW", ml + colW*2},
	}

	for _, n := range names {
		if n.label != "" {
			pdf.SetFont("Times", "", 11)
			pdf.SetXY(n.x, y)
			pdf.MultiCell(colW, 5, n.label, "", "C", false)
		}
		pdf.SetXY(n.x, y+16)
		pdf.CellFormat(colW, 5, "(...........................................)", "", 0, "C", false, 0, "")
	}

	pdf.SetFont("Times", "", 9)
	y += 26
	pdf.SetXY(ml, y)
	pdf.CellFormat(width(), 5,
		"Dinas Kependudukan Dan Pencatatan Sipil Kabupaten "+dot(s.Kabupaten),
		"", 0, "C", false, 0, "")
}

func dot(s string) string {
	if s == "" {
		return "...................."
	}
	return s
}

func yearOf(s Surat) int { return s.CreatedAt.Year() }
