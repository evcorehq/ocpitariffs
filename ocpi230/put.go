package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	putSection = "Tariffs, Receiver Interface, PUT Method"

	idName = "id"
)

// PutTariff is the request of a CPO to store a new Tariff or to replace one, on
// the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Receiver Interface, PUT Method.
type PutTariff struct {
	target

	object ocpi230http.Decoded[types.Tariff]
	body   json.RawMessage
}

// NewPutTariff creates a [PutTariff]. The parameters of the URL come from the
// Tariff, because each one names the same value.
//
// It returns an error that joins one [*types.ValidationError] for each
// parameter that is empty, which wraps [types.ErrEmptyValue], and the errors of
// ocpi230http.Encode for the Tariff.
func NewPutTariff(tariff types.Tariff) (PutTariff, error) {
	named, pathErr := newTarget(putSection, fieldsOf(tariff))
	body, bodyErr := ocpi230http.Encode(tariff)

	err := errors.Join(pathErr, bodyErr)
	if err != nil {
		return PutTariff{}, err
	}

	return PutTariff{
		target: named, body: body,
		object: ocpi230http.Decoded[types.Tariff]{Value: tariff, Unknown: nil},
	}, nil
}

// Method returns "PUT".
func (PutTariff) Method() string { return http.MethodPut }

// Tariff returns the Tariff in the body.
func (p PutTariff) Tariff() types.Tariff { return p.object.Value }

// Unknown returns the fields of a received body that the spec does not name.
func (p PutTariff) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// Body returns the JSON of the Tariff. For a request that was received, it is
// the JSON as received.
func (p PutTariff) Body() json.RawMessage { return slices.Clone(p.body) }

// fieldsOf returns the parameters that name the Tariff.
func fieldsOf(tariff types.Tariff) GetTariffFields {
	return GetTariffFields{
		CountryCode: tariff.CountryCode(), PartyId: tariff.PartyId(),
		TariffId: tariff.Id(),
	}
}

// match returns an error for each segment that is not the same in the Tariff.
func (t target) match(tariff types.Tariff) error {
	return errors.Join(
		t.owner.Match(putSection, request.Owner{
			CountryCode: tariff.CountryCode(), PartyId: tariff.PartyId(),
		}),
		request.Match(
			idName, ciString36Type, putSection, t.tariffId, tariff.Id(),
		),
	)
}

// readPutTariff creates a PutTariff from a request that was received.
func readPutTariff(
	segments []string, body json.RawMessage,
) (PutTariff, error) {
	named, pathErr := readTarget(putSection, segments)
	object, bodyErr := ocpi230http.Decode[types.Tariff](body)

	var matchErr error

	// Without an object there is nothing to compare.
	if bodyErr == nil {
		matchErr = named.match(object.Value)
	}

	err := errors.Join(pathErr, bodyErr, matchErr)
	if err != nil {
		return PutTariff{}, err
	}

	return PutTariff{
		target: named, object: object, body: slices.Clone(body),
	}, nil
}
