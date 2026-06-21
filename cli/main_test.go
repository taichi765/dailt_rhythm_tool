package main

import (
	"encoding/json"
	"testing"
)

func TestScreenTimeUnmarshal(t *testing.T) {
	s := `
	{
		"data": [
			{
				"date": "260607",
				"amount": {
					"hour": 3,
					"minute": 1
				},
				"details": {
					"Vivaldi": {
						"hour": 0,
						"minute": 55
					},
					"X": {
						"hour": 0,
						"minute": 52
					}
				}
			},
			{
				"date": "260608",
				"amount": {
					"hour": 5,
					"minute": 0
				},
				"details": {
					"マガポケ": {
						"hour": 1,
						"minute": 0
					}
				}
			}
		]
	}
	`

	var st ScreenTime
	t.Log(st)
	err := json.Unmarshal([]byte(s), &st)
	if err != nil {
		t.Errorf("unmarshaling failed: %v", err)
		return
	}

	if len(st.Data) != 2 {
		t.Errorf("want = 2, but got = %v", len(st.Data))
		return
	}
	wantAmount := TimeOnly{
		Hour:   3,
		Minute: 1,
	}
	if st.Data[0].Amount != wantAmount {
		t.Errorf("want = %v, but got = %v", wantAmount, st.Data[0].Amount)
	}
	if st.Data[0].Date != "260607" {
		t.Errorf("want = \"260607\", but got = %v", st.Data[0].Date)
	}
	if len(st.Data[0].Details) != 2 {
		t.Errorf("want = 2, but got = %v", len(st.Data[0].Details))
		return
	}
}
