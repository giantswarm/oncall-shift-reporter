package main

import (
	"testing"
	"time"
)

const (
	kaasCloudID  = "PL1PQV0"
	kaasOnpremID = "P253Q7G"
	foundationID = "PCURAU6"
	platformID   = "PP96MB8"
)

func activeIDs(t time.Time) []string {
	ids := []string{}
	for _, s := range schedules {
		if s.activeAt(t) {
			ids = append(ids, s.id)
		}
	}
	return ids
}

func TestSchedulesAroundFoundationCutover(t *testing.T) {
	tests := []struct {
		name string
		at   time.Time
		want []string
	}{
		{
			name: "the evening before the cutover counts kaas_cloud and kaas_onprem",
			at:   time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC),
			want: []string{kaasCloudID, kaasOnpremID, platformID},
		},
		{
			name: "the evening of the cutover counts foundation",
			at:   time.Date(2026, 12, 2, 22, 0, 0, 0, time.UTC),
			want: []string{foundationID, platformID},
		},
		{
			name: "later months count foundation",
			at:   time.Date(2027, 1, 19, 22, 0, 0, 0, time.UTC),
			want: []string{foundationID, platformID},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := activeIDs(tc.at)
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestEachDayCountsOneScheduleOfTheReplacedAreas(t *testing.T) {
	times, err := getDates(2026, time.November, HOUR_TO_CHECK, START_DATE)
	if err != nil {
		t.Fatal(err)
	}

	for _, day := range times {
		replaced := 0
		for _, s := range schedules {
			if s.activeAt(day) && s.name != "platform" {
				replaced++
			}
		}
		// Before the cutover kaas_cloud and kaas_onprem both count; from it, foundation alone.
		want := 1
		if day.Before(foundationCutover) {
			want = 2
		}
		if replaced != want {
			t.Errorf("%s: %d schedules count, want %d", day.Format(time.DateOnly), replaced, want)
		}
	}
}
