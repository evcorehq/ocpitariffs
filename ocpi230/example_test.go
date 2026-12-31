//go:build !functional && !integration

package ocpi230_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpitariffs/ocpi230"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a CPO for all its Tariffs, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tariffs")
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := ocpi230.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/tariffs?limit=100 <nil>
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := ocpi230.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}

// A CPO deletes one of its Tariffs from the system of an eMSP.
func ExampleNewDeleteTariff() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tariffs")
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("TNM")
	tariffId, _ := types.NewCiString36("12")

	request, err := ocpi230.NewDeleteTariff(ocpi230.DeleteTariffFields{
		CountryCode: countryCode, PartyId: partyId, TariffId: tariffId,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// DELETE https://www.server.com/ocpi/2.3.0/tariffs/NL/TNM/12 <nil>
}

// A CPO asks an eMSP for one of its Tariffs, to check it.
func ExampleNewGetTariff() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tariffs")
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("TNM")
	tariffId, _ := types.NewCiString36("12")

	request, err := ocpi230.NewGetTariff(ocpi230.GetTariffFields{
		CountryCode: countryCode, PartyId: partyId, TariffId: tariffId,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/tariffs/NL/TNM/12 <nil>
}

// A CPO sends a Tariff to an eMSP. The URL comes from the Tariff.
func ExampleNewPutTariff() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/tariffs")

	tariff, err := ocpi230http.Decode[types.Tariff]([]byte(`{
		"country_code": "NL", "party_id": "TNM", "id": "12",
		"currency": "EUR",
		"elements": [{"price_components": [
			{"type": "TIME", "price": 2.00, "vat": 10.0, "step_size": 300}
		]}],
		"tax_included": "NO", "last_updated": "2024-05-02T14:15:01Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.NewPutTariff(tariff.Value)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// PUT https://www.server.com/ocpi/2.3.0/tariffs/NL/TNM/12 <nil>
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseReceiver() {
	request, err := ocpi230.ParseReceiver(
		http.MethodDelete, "/NL/TNM/12", nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case ocpi230.GetTariff:
		fmt.Println("retrieve", request.TariffId())
	case ocpi230.PutTariff:
		fmt.Println("store", request.Tariff().Id())
	case ocpi230.DeleteTariff:
		fmt.Println("delete", request.TariffId())
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// delete 12
}
