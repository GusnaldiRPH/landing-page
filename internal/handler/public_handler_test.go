package handler

import (
	"testing"
	"time"
)

func TestOpenStatus(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want OpenStatus
	}{
		{
			name: "sebelum buka",
			now:  time.Date(2026, 12, 9, 6, 59, 0, 0, wib),
			want: OpenStatus{
				IsOpen: false,
				Tone:   "closed",
				Label:  "Tutup · buka 07.00",
			},
		},
		{
			name: "tepat buka",
			now:  time.Date(2026, 12, 9, 7, 0, 0, 0, wib),
			want: OpenStatus{
				IsOpen: true,
				Tone:   "open",
				Label:  "Buka sekarang · tutup 22.00",
			},
		},
		{
			name: "tengah hari",
			now:  time.Date(2026, 12, 9, 12, 30, 0, 0, wib),
			want: OpenStatus{
				IsOpen: true,
				Tone:   "open",
				Label:  "Buka sekarang · tutup 22.00",
			},
		},
		{
			name: "tepat tutup",
			now:  time.Date(2026, 12, 9, 22, 0, 0, 0, wib),
			want: OpenStatus{
				IsOpen: false,
				Tone:   "closed",
				Label:  "Tutup · buka besok 07.00",
			},
		},
		{
			name: "setelah tutup",
			now:  time.Date(2026, 12, 9, 23, 15, 0, 0, wib),
			want: OpenStatus{
				IsOpen: false,
				Tone:   "closed",
				Label:  "Tutup · buka besok 07.00",
			},
		},
		{
			name: "pergantian hari sebelum tengah malam",
			now:  time.Date(2026, 12, 9, 23, 59, 0, 0, wib),
			want: OpenStatus{
				IsOpen: false,
				Tone:   "closed",
				Label:  "Tutup · buka besok 07.00",
			},
		},
		{
			name: "pergantian hari tepat tengah malam",
			now:  time.Date(2026, 12, 10, 0, 0, 0, 0, wib),
			want: OpenStatus{
				IsOpen: false,
				Tone:   "closed",
				Label:  "Tutup · buka 07.00",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hours := buildOpeningHours(tt.now)
			got := openStatus(tt.now, hours)
			if got != tt.want {
				t.Errorf("openStatus(%v) = %+v, want %+v", tt.now, got, tt.want)
			}
		})
	}
}

func TestBuildOpeningHoursToday(t *testing.T) {
	// 2026-12-07 is Monday, 2026-12-13 is Sunday
	days := []struct {
		date    time.Time
		wantDay string
	}{
		{time.Date(2026, 12, 7, 10, 0, 0, 0, wib), "Senin"},
		{time.Date(2026, 12, 8, 10, 0, 0, 0, wib), "Selasa"},
		{time.Date(2026, 12, 9, 10, 0, 0, 0, wib), "Rabu"},
		{time.Date(2026, 12, 10, 10, 0, 0, 0, wib), "Kamis"},
		{time.Date(2026, 12, 11, 10, 0, 0, 0, wib), "Jumat"},
		{time.Date(2026, 12, 12, 10, 0, 0, 0, wib), "Sabtu"},
		{time.Date(2026, 12, 13, 10, 0, 0, 0, wib), "Minggu"},
	}

	for _, tc := range days {
		hours := buildOpeningHours(tc.date)
		if len(hours) != 7 {
			t.Fatalf("len(hours) = %d, want 7", len(hours))
		}
		todayCount := 0
		for _, h := range hours {
			if h.IsToday {
				todayCount++
				if h.Day != tc.wantDay {
					t.Errorf("date %v marked %q as today, want %q", tc.date, h.Day, tc.wantDay)
				}
			}
		}
		if todayCount != 1 {
			t.Errorf("date %v marked %d days as today, want 1", tc.date, todayCount)
		}
	}
}
