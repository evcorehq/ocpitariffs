# ocpi230

```go
import "github.com/evcorehq/ocpitariffs/ocpi230"
```

Package ocpi230 has the requests of the Tariffs module of OCPI 2.3.0 Edition 2:
their method, URL, parameters and body. With the package message of ocpi230http
it reads and writes complete HTTP messages.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#hdr-Responses)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#hdr-Errors)

## Example

A CPO deletes one of its Tariffs from the system of an eMSP.

```go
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
```

Output:

```text
DELETE https://www.server.com/ocpi/2.3.0/tariffs/NL/TNM/12 <nil>
```

## DeleteTariffFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: the country code of the CPO. |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: the party ID of the CPO. |
| `TariffId` | `types.CiString36` | TariffId is tariff_id, required: "Tariff.id of the Tariff object to delete." |

## GetTariffFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the CPO performing the GET request on the eMSP's system." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the CPO performing the GET request on the eMSP's system." |
| `TariffId` | `types.CiString36` | TariffId is tariff_id, required: "Tariff.id of the Tariff object to retrieve." |

## Reference

| Name | What it is |
| --- | --- |
| [`DeleteTariff`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#DeleteTariff) | DeleteTariff is the request of a CPO to "Delete a Tariff object which is not used any more and will not be used in the future", on the Receiver Interface. |
| [`NewDeleteTariff`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#NewDeleteTariff) | NewDeleteTariff creates a DeleteTariff. |
| [`DeleteTariffFields`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#DeleteTariffFields) | DeleteTariffFields holds the fields of a DeleteTariff. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#GetList) | GetList is the request for a page of the Tariffs of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`ReadSenderRequest`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#ReadSenderRequest) | ReadSenderRequest reads an HTTP request to the Sender Interface with ParseSender. |
| [`GetTariff`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#GetTariff) | GetTariff is the request of a CPO for one of its Tariffs in the eMSP's system, on the Receiver Interface. |
| [`NewGetTariff`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#NewGetTariff) | NewGetTariff creates a GetTariff. |
| [`GetTariffFields`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#GetTariffFields) | GetTariffFields holds the fields of a GetTariff. |
| [`PutTariff`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#PutTariff) | PutTariff is the request of a CPO to store a new Tariff or to replace one, on the Receiver Interface. |
| [`NewPutTariff`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#NewPutTariff) | NewPutTariff creates a PutTariff. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#Request) | Request is a request of the Tariffs module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetTariff, a PutTariff or a DeleteTariff. |
| [`ReadReceiverRequest`](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230#ReadReceiverRequest) | ReadReceiverRequest reads an HTTP request to the Receiver Interface with ParseReceiver. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpitariffs/ocpi230).
This package is part of [`ocpitariffs`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
