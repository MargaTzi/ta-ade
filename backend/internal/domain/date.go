package domain

import "time"

const dateLayout = "2006-01-02"

// Date adalah tanggal tanpa jam, disimpan sebagai tengah malam UTC.
type Date struct{ t time.Time }

// DateOf mengambil tanggal kalender dari t menurut zona waktunya.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return Date{}, ValidationError{"tanggal harus berformat YYYY-MM-DD"}
	}
	return Date{t}, nil
}

func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.t.Format(dateLayout)
}

// Time mengembalikan tengah malam UTC pada tanggal ini.
func (d Date) Time() time.Time { return d.t }

func (d Date) IsZero() bool           { return d.t.IsZero() }
func (d Date) Compare(other Date) int { return d.t.Compare(other.t) }
func (d Date) AddDays(n int) Date     { return Date{d.t.AddDate(0, 0, n)} }

// AddMonths menahan hasil di akhir bulan: 31 Januari + 1 bulan = 28/29 Februari.
func (d Date) AddMonths(n int) Date {
	y, m, day := d.t.Date()
	last := time.Date(y, m+time.Month(n)+1, 0, 0, 0, 0, 0, time.UTC)
	return Date{last.AddDate(0, 0, min(day, last.Day())-last.Day())}
}
