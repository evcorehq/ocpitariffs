//go:build !functional && !integration

package ocpi230_test

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitariffs/ocpi230"
)

const (
	endpoint  = "https://www.server.com/ocpi/2.3.0/tariffs"
	limitName = "limit"
	slash     = "/"
)

// must returns value, or stops the test if there is an error.
func must[T any](tb testing.TB) func(value T, err error) T {
	tb.Helper()

	return func(value T, err error) T {
		tb.Helper()

		if err != nil {
			tb.Fatal(err)
		}

		return value
	}
}

// checkFaults checks that err holds one error for each of fields, in order,
// that wraps sentinel.
func checkFaults(t *testing.T, err, sentinel error, fields ...string) {
	t.Helper()

	if !slices.EqualFunc(
		types.ValidationErrors(err), fields,
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field && errors.Is(fault, sentinel)
		},
	) {
		t.Errorf("got %v, want %v for %q", err, sentinel, fields)
	}
}

// checkRequest checks the method, the URL and the body of a request.
func checkRequest(
	t *testing.T, got ocpi230.Request, method, path, body string,
) {
	t.Helper()

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil || text != endpoint+path {
		t.Errorf("got the URL %s, %v, want %s", text, err, endpoint+path)
	}

	if got.Method() != method || string(got.Body()) != body {
		t.Errorf("got %s, %s", got.Method(), got.Body())
	}
}

func TestGetList_KeepsThePage(t *testing.T) {
	t.Parallel()

	for _, rawQuery := range []string{
		"", "?date_from=2019-01-28T12%3A00%3A00Z&limit=100",
	} {
		query := must[*url.URL](t)(url.Parse(rawQuery)).Query()
		page := must[ocpi230http.PageRequest](t)(
			ocpi230http.ParsePageRequest(query),
		)
		sent := ocpi230.NewGetList(page)
		checkRequest(t, sent, http.MethodGet, rawQuery, "")

		if !reflect.DeepEqual(sent.Page(), page) {
			t.Errorf("got the page %v, want %v", sent.Page(), page)
		}

		checkRead(t, sent, "", query)
		checkRead(t, sent, slash, query)
	}
}

// The request says that it starts at offset 0, so its URL must say so too.
func TestGetList_RefusesAnEndpointWithAPage(t *testing.T) {
	t.Parallel()

	sent := ocpi230.NewGetList(ocpi230http.PageRequest{})
	address := must[types.URL](t)(types.NewURL(endpoint + "?offset=100"))

	text, err := sent.URL(address)
	if text != "" || !errors.Is(err, types.ErrInvalidValue) {
		t.Errorf("got %q, %v", text, err)
	}
}

// checkRead checks that ParseSender reads want from path and query.
func checkRead(
	t *testing.T, want ocpi230.GetList, path string, query url.Values,
) {
	t.Helper()

	got, err := ocpi230.ParseSender(http.MethodGet, path, query)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestParseSender_ReportsAParameterThatIsWrong(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.ParseSender(
		http.MethodGet, "", url.Values{limitName: {"x"}},
	)
	checkRefused(t, got, err, types.ErrInvalidValue)
	checkFaults(t, err, types.ErrInvalidValue, limitName)
}

func TestParseSender_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodPost, "", ocpi230http.ErrMethodNotAllowed},
		{http.MethodDelete, slash, ocpi230http.ErrMethodNotAllowed},
		{http.MethodGet, "/12", ocpi230http.ErrUnknownRequest},
		{http.MethodGet, "//", ocpi230http.ErrUnknownRequest},
	} {
		got, err := ocpi230.ParseSender(test.method, test.path, nil)
		checkRefused(t, got, err, test.want)
	}
}

func FuzzParseSender(f *testing.F) {
	f.Add(http.MethodGet, "", "limit=1")
	f.Add(http.MethodGet, slash, "limit=1&limit=2")
	f.Add(http.MethodPut, slash, "")

	f.Fuzz(checkSender)
}

// checkSender checks that ParseSender returns one of the errors that it lists,
// or a request that is the same after it is built and read.
func checkSender(t *testing.T, method, path, rawQuery string) {
	t.Helper()

	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return
	}

	got, err := ocpi230.ParseSender(method, path, query)
	if err != nil {
		checkListed(t, got, err)

		return
	}

	text := must[string](t)(
		got.URL(must[types.URL](t)(types.NewURL(endpoint))),
	)
	checkRead(t, got, "", must[*url.URL](t)(url.Parse(text)).Query())
}

// checkListed checks that got is a zero value, and that err is one that the
// parsers list.
func checkListed[R any](t *testing.T, got R, err error) {
	t.Helper()

	checkRefused(
		t, got, err,
		ocpi230http.ErrUnknownRequest, ocpi230http.ErrMethodNotAllowed,
		types.ErrEmptyValue, types.ErrInvalidValue, ocpi230http.ErrInvalidJSON,
	)
}

// checkRefused checks that err is one of kinds, and that got is a zero value: a
// [ocpi230.Request] must be nil, not a request without values.
func checkRefused[R any](t *testing.T, got R, err error, kinds ...error) {
	t.Helper()

	if !reflect.ValueOf(&got).Elem().IsZero() {
		t.Errorf("got %v with the error %v", got, err)
	}

	if !slices.ContainsFunc(
		kinds, func(kind error) bool { return errors.Is(err, kind) },
	) {
		t.Errorf("got the error %v, want %v", err, kinds)
	}
}
