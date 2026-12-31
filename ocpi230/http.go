package ocpi230

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http/message"
)

// ReadSenderRequest reads an HTTP request to the Sender Interface with
// [ParseSender]. The URL of received must hold only the part after the endpoint
// URL, which [http.StripPrefix] gives.
//
// It returns the errors of ParseSender and of [message.ReadRequest], which also
// checks the query.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Sender Interface.
func ReadSenderRequest(received *http.Request) (GetList, error) {
	return message.ReadRequest(received, func(
		method, path string, query url.Values, _ json.RawMessage,
	) (GetList, error) {
		return ParseSender(method, path, query)
	})
}

// ReadReceiverRequest reads an HTTP request to the Receiver Interface with
// [ParseReceiver]. The URL of received must hold only the part after the
// endpoint URL, which [http.StripPrefix] gives.
//
// It returns the errors of ParseReceiver and of [message.ReadRequest], which
// also checks the query and the Content-Type. Limit the size of the body first,
// with [http.MaxBytesReader].
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Receiver Interface.
//
//nolint:ireturn // The method decides the type.
func ReadReceiverRequest(received *http.Request) (Request, error) {
	return message.ReadRequest(received, func(
		method, path string, _ url.Values, body json.RawMessage,
	) (Request, error) {
		return ParseReceiver(method, path, body)
	}, http.MethodPut)
}
