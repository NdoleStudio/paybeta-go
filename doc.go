// Package paybeta provides a Go client for Paybeta's cable TV, transaction-query,
// and wallet APIs.
//
// Construct a Client with New and WithAPIKey. Service methods accept a context
// and return a typed API envelope, a raw HTTP Response, and an error. Inspect
// the envelope's Status before treating a payment as complete.
//
// The client uses production by default. Use WithBaseURL(SandboxBaseURL) for
// testing. Requests are never automatically retried and redirects are not followed.
package paybeta
