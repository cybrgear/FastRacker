package handlers

import (
	"testing"

	"FastRacker/internal/API/models"
)

func TestLatestConcertDate(t *testing.T) {
	tests := []struct {
		name     string
		relation models.Relation
		want     string
		wantErr  bool
	}{
		{
			name: "latest date across locations",
			relation: models.Relation{
				DatesLocations: map[string][]string{
					"place-a": {"10-02-2020", "12-11-2019"},
					"place-b": {"21-03-2021"},
				},
			},
			want: "2021-03-21",
		},
		{
			name: "no concert dates",
			relation: models.Relation{
				DatesLocations: map[string][]string{},
			},
			want: "",
		},
		{
			name: "invalid date",
			relation: models.Relation{
				DatesLocations: map[string][]string{
					"place-a": {"not-a-date"},
				},
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := latestConcertDate(test.relation)
			if (err != nil) != test.wantErr {
				t.Fatalf("latestConcertDate() error = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("latestConcertDate() = %q, want %q", got, test.want)
			}
		})
	}
}
