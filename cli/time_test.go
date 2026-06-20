package main

import (
	"testing"
	"time"
)

func TestCsvTimeFormat(t *testing.T) {
	testCases := []struct {
		desc string
		date time.Time
		want string
	}{
		{
			desc: "year_single_digit",
			date: time.Date(2005, time.November, 19, 0, 0, 0, 0, time.Local),
			want: "051119",
		},
		{
			desc: "month_single_digit",
			date: time.Date(
				2026,
				time.April,
				25, 0, 0, 0, 0, time.Local,
			),
			want: "260425",
		},
		{
			desc: "date_single_digit",
			date: time.Date(
				2030,
				time.December,
				5, 0, 0, 0, 0, time.Local,
			),
			want: "301205",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			t.Parallel()
			got := tC.date.Format(csvTimeFormat)
			if got != tC.want {
				t.Errorf("want = %v, but got = %v", tC.want, got)
			}
		})
	}
}

func TestPrettyTimeFormat(t *testing.T) {
	testCases := []struct {
		desc string
		date time.Time
		want string
	}{
		{
			desc: "year_single_digit",
			date: time.Date(2005, time.November, 19, 0, 0, 0, 0, time.Local),
			want: "2005/11/19",
		},
		{
			desc: "month_single_digit",
			date: time.Date(
				2026,
				time.April,
				25, 0, 0, 0, 0, time.Local,
			),
			want: "2026/04/25",
		},
		{
			desc: "date_single_digit",
			date: time.Date(
				2030,
				time.December,
				5, 0, 0, 0, 0, time.Local,
			),
			want: "2030/12/05",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			got := tC.date.Format(prettyTimeFormat)
			if got != tC.want {
				t.Errorf("want = %v, but got = %v", tC.want, got)
			}
		})
	}
}

func TestTimeOnlyFormat(t *testing.T) {
	testCases := []struct {
		desc string
		to   TimeOnly
		want string
	}{
		{
			desc: "hour_single_digit",
			to:   TimeOnly{hour: 8, minute: 32},
			want: "08:32",
		},
		{
			desc: "minute_single_digit",
			to:   TimeOnly{hour: 23, minute: 7},
			want: "23:07",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			got := tC.to.Format()
			if got != tC.want {
				t.Errorf("want = %v, but got = %v", tC.want, got)
			}
		})
	}
}
