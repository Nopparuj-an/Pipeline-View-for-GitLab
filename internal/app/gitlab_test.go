package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestListProjectsExclusions(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"name":"proj-C"},{"name":"proj-B"},{"name":"proj-A"},{"name":"other"}]`)
	}))
	defer s.Close()
	c := newClient(&config{host: s.URL})

	for _, tc := range []struct {
		name, include, exclude string
		want                   []Project
	}{
		{"include only", "proj-*", "", []Project{{Name: "proj-A"}, {Name: "proj-B"}, {Name: "proj-C"}}},
		{"exclude only", "", "proj-C", []Project{{Name: "other"}, {Name: "proj-A"}, {Name: "proj-B"}}},
		{"exclude overrides include", "proj-*", "proj-C", []Project{{Name: "proj-A"}, {Name: "proj-B"}}},
		{"all included projects excluded", "proj-*", "proj-*", []Project{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config{group: "1", include: splitPatterns(tc.include), exclude: splitPatterns(tc.exclude)}
			got, err := listProjects(context.Background(), c, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("listProjects returned %#v, want %#v", got, tc.want)
			}
		})
	}
}
