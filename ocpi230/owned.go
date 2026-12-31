package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	getSection    = "Tariffs, Receiver Interface, GET Method"
	deleteSection = "Tariffs, Receiver Interface, DELETE Method"

	tariffIdName   = "tariff_id"
	ciString36Type = "CiString(36)"
)

// target is the Tariff that a request to the Receiver Interface names.
type target struct {
	owner    request.Owner
	tariffId types.CiString36
}

// newTarget returns the target that fields name. It returns an error for each
// parameter that is empty.
func newTarget(section string, fields GetTariffFields) (target, error) {
	named := target{
		owner: request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		tariffId: fields.TariffId,
	}

	err := request.Require(section, named.parameters()...)
	if err != nil {
		return target{}, err
	}

	return named, nil
}

// readTarget returns the target in segments, which are targetSegments.
func readTarget(section string, segments []string) (target, error) {
	owner, ownerErr := request.ReadOwner(section, segments)
	tariffId, tariffErr := request.Read(
		section, tariffParameter(segments[request.OwnerSegments]),
		types.NewCiString36,
	)

	return target{owner: owner, tariffId: tariffId},
		errors.Join(ownerErr, tariffErr)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.PartyId }

// TariffId returns the parameter tariff_id.
func (t target) TariffId() types.CiString36 { return t.tariffId }

// URL returns the URL of the request. See [Request].
func (t target) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, t.parameters(), nil)
}

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return append(t.owner.Parameters(), tariffParameter(t.tariffId.Value()))
}

func (target) sealed() {}

// tariffParameter returns the parameter tariff_id.
func tariffParameter(value string) request.Parameter {
	return request.Parameter{
		Name: tariffIdName, Type: ciString36Type, Value: value,
	}
}

// GetTariffFields holds the fields of a [GetTariff].
type GetTariffFields struct {
	// CountryCode is country_code, required: "Country code of the CPO
	// performing the GET request on the eMSP's system."
	CountryCode types.CiString2
	// PartyId is party_id, required: "Party ID (Provider ID) of the CPO
	// performing the GET request on the eMSP's system."
	PartyId types.CiString3
	// TariffId is tariff_id, required: "Tariff.id of the Tariff object to
	// retrieve."
	TariffId types.CiString36
}

// GetTariff is the request of a CPO for one of its Tariffs in the eMSP's
// system, on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Receiver Interface, GET Method.
type GetTariff struct {
	target
}

// NewGetTariff creates a [GetTariff]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewGetTariff(fields GetTariffFields) (GetTariff, error) {
	named, err := newTarget(getSection, fields)

	return GetTariff{target: named}, err
}

// Method returns "GET".
func (GetTariff) Method() string { return http.MethodGet }

// Body returns nil: a GET request has no body.
func (GetTariff) Body() json.RawMessage { return nil }

// DeleteTariffFields holds the fields of a [DeleteTariff].
type DeleteTariffFields struct {
	// CountryCode is country_code, required: the country code of the CPO.
	CountryCode types.CiString2
	// PartyId is party_id, required: the party ID of the CPO.
	PartyId types.CiString3
	// TariffId is tariff_id, required: "Tariff.id of the Tariff object to
	// delete."
	TariffId types.CiString36
}

// DeleteTariff is the request of a CPO to "Delete a Tariff object which is not
// used any more and will not be used in the future", on the Receiver Interface.
//
// Before it, "it is RECOMMENDED to ensure that the Tariff object is not
// referenced by any Connector object within the tariff_ids".
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Receiver Interface, DELETE Method.
type DeleteTariff struct {
	target
}

// NewDeleteTariff creates a [DeleteTariff]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewDeleteTariff(fields DeleteTariffFields) (DeleteTariff, error) {
	named, err := newTarget(deleteSection, GetTariffFields(fields))

	return DeleteTariff{target: named}, err
}

// Method returns "DELETE".
func (DeleteTariff) Method() string { return http.MethodDelete }

// Body returns nil: a DELETE request has no body.
func (DeleteTariff) Body() json.RawMessage { return nil }
