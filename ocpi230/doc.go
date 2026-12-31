// Package ocpi230 has the requests of the Tariffs module of OCPI 2.3.0 Edition
// 2: their method, URL, parameters and body. With the package message of
// ocpi230http it reads and writes complete HTTP messages.
//
// It opens no connection. Use it with any HTTP client or server.
//
// # Sending a request
//
// Create a request, for example with [NewPutTariff]. message.NewRequest joins
// it with the endpoint URL, from the version details of the other platform, the
// credentials token and the headers. Send the result with any http.Client.
//
// # Receiving a request
//
// [ReadSenderRequest] reads an HTTP request to the Sender Interface, and
// [ReadReceiverRequest] one to the Receiver Interface. ReadReceiverRequest
// returns one of the types of this package, so use a type switch. It also
// checks that the Tariff in the body is the one that the URL names.
//
// Before that, check the token of ocpi230http.ParseAuthorization, and read the
// headers with message.ParseHeaders. They are separate, because each fault
// needs another answer.
//
// [ParseSender] and [ParseReceiver] do the same for a program that has the
// method, the path, the query and the body, but no http.Request.
//
// # Responses
//
// The package message creates and reads the responses. Their data is:
//   - for a [GetList], a page of Tariffs: message.NewListResponse and
//     message.ListIn, with types.Tariff.
//   - for a [GetTariff], the Tariff: message.NewObjectResponse and
//     message.ObjectIn, with types.Tariff.
//   - for a [PutTariff] and a [DeleteTariff], none: create a message.Response,
//     and read it with its CheckSuccess method.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230http.ErrUnknownRequest or ocpi230http.ErrMethodNotAllowed.
// A body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault is a *types.ValidationError, and all faults come back at once. A PUT
// compares its URL with the object only when the body is valid.
//
// [ReadSenderRequest] and [ReadReceiverRequest] also return the error of a body
// that they cannot read, such as an *http.MaxBytesError. That error comes
// alone, because without the body nothing else is checked.
package ocpi230
