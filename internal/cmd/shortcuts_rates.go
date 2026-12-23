package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// rateRows returns what turns the answer of the rate search into the rows of the grid: it keeps the rows
// of the room types and rate plans given (all when none is), adds the day of each as "date", and puts the
// rows in the order of date, room type and rate plan. Every field the platform sent stays as it was. An
// answer that is not a list is left alone.
func rateRows(rooms, plans []string) func([]byte) ([]byte, error) {
	return func(body []byte) ([]byte, error) {
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.UseNumber()
		var rows []map[string]any
		if decoder.Decode(&rows) != nil {
			return body, nil
		}
		kept := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			if !isAmong(row["guestRoomIdentifier"], rooms) || !isAmong(row["ratePlanIdentifier"], plans) {
				continue
			}
			kept = append(kept, withDate(row))
		}
		slices.SortStableFunc(kept, func(a, b map[string]any) int {
			return strings.Compare(sortKey(a), sortKey(b))
		})
		return json.Marshal(kept)
	}
}

func isAmong(value any, only []string) bool {
	if len(only) == 0 {
		return true
	}
	text, _ := value.(string)
	return slices.Contains(only, text)
}

// withDate is a copy of a row with its day written as YYYY-MM-DD.
func withDate(row map[string]any) map[string]any {
	copied := make(map[string]any, len(row)+1)
	for k, v := range row {
		copied[k] = v
	}
	year, month, day := whole(row["year"]), whole(row["month"]), whole(row["day"])
	if year > 0 && month > 0 && day > 0 {
		copied["date"] = fmt.Sprintf("%04d-%02d-%02d", year, month, day)
	}
	return copied
}

func whole(value any) int {
	number, ok := value.(json.Number)
	if !ok {
		return 0
	}
	n, err := number.Int64()
	if err != nil {
		return 0
	}
	return int(n)
}

func sortKey(row map[string]any) string {
	date, _ := row["date"].(string)
	room, _ := row["guestRoomIdentifier"].(string)
	plan, _ := row["ratePlanIdentifier"].(string)
	return date + "|" + room + "|" + plan
}
