//go:build !unit && !integration

package ocpi230_test

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitariffs/ocpi230"
)

const (
	allExamples = -1
	moduleName  = "/tariffs"
)

// TestSpecURLs reads every example URL of the Sender Interface in the Tariffs
// chapter and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	const (
		lists    = 4
		urlGroup = 1
	)

	chapter, err := os.ReadFile("testdata/spec/mod_tariffs.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	sender, _, found := strings.Cut(
		string(chapter), "\n==== Receiver Interface\n",
	)
	if !found {
		t.Fatal("the chapter has no Receiver Interface")
	}

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(sender, allExamples)
	if len(examples) != lists {
		t.Errorf("got %d examples, want %d", len(examples), lists)
	}

	for _, example := range examples {
		checkURL(t, example[urlGroup])
	}
}

// checkURL reads the example URL in text and builds it again. The parameters
// can be in another order, each date gets a "Z", and a "/" at the end of the
// path is not kept.
func checkURL(t *testing.T, text string) {
	t.Helper()

	want, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	_, path, _ := strings.Cut(want.EscapedPath(), moduleName)

	got, err := ocpi230.ParseSender(http.MethodGet, path, want.Query())
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	before, _, _ := strings.Cut(text, moduleName)

	endpoint, err := types.NewURL(before + moduleName)
	if err != nil {
		t.Fatal(err)
	}

	expected := endpoint.Value() + "?" + withZone(want.Query()).Encode()

	built, err := got.URL(endpoint)
	if err != nil || built != expected {
		t.Errorf("got %s, %v, want %s", built, err, expected)
	}
}

// withZone returns query with a "Z" at the end of each date.
func withZone(query url.Values) url.Values {
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, query.Get(name)+"Z")
		}
	}

	return query
}

// TestSpecPut reads the example of the PUT. It has no last_updated, which is
// required. With one, the owner in its URL is still not the one in its body.
func TestSpecPut(t *testing.T) {
	t.Parallel()

	const (
		pathGroup = 1
		fileGroup = 2
		once      = 1
	)

	spec := os.DirFS("testdata/spec")

	chapter, err := fs.ReadFile(spec, "mod_tariffs.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	example := regexp.MustCompile(
		`PUT To URL: https://\S+/tariffs(\S+)\s+include::(\S+)\[]`,
	).FindStringSubmatch(string(chapter))
	if example == nil {
		t.Fatal("the chapter has no example of a PUT")
	}

	body, err := fs.ReadFile(spec, example[fileGroup])
	if err != nil {
		t.Fatal(err)
	}

	checkRefusedPut(t, example[pathGroup], body, "last_updated")

	body = bytes.Replace(
		body, []byte("{"),
		[]byte(`{"last_updated": "2024-05-02T14:15:01Z",`), once,
	)
	checkRefusedPut(t, example[pathGroup], body, "country_code", "party_id")
}

// checkRefusedPut checks that the PUT has a fault in each of fields, in order.
func checkRefusedPut(t *testing.T, path string, body []byte, fields ...string) {
	t.Helper()

	_, err := ocpi230.ParseReceiver(http.MethodPut, path, body)
	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want faults of %q", err, fields)
	}
}
