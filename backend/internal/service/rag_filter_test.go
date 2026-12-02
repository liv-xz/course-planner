package service

import (
	"reflect"
	"testing"
)

func TestRAGFilterScopes(t *testing.T) {
	cases := []struct {
		name   string
		filter RAGFilter
		want   []string
	}{
		{"no scope", RAGFilter{}, nil},
		{"major only", RAGFilter{MajorID: 1}, []string{"global", "major:1"}},
		{"grade only", RAGFilter{Grade: "2023"}, []string{"global", "grade:2023"}},
		{"major and grade", RAGFilter{MajorID: 1, Grade: "2023"}, []string{"global", "major:1", "grade:2023", "major:1:grade:2023"}},
	}
	for _, c := range cases {
		if got := c.filter.Scopes(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestRAGFilterNormalizeStatus(t *testing.T) {
	got := (RAGFilter{}).normalized()
	if got.Status != "approved" {
		t.Fatalf("status = %s", got.Status)
	}
}
