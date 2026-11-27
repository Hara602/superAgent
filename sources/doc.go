// Package sources contains integrations that ingest Triggers and deliver
// outbound messages.
//
// Source implementations may depend on core and store contracts, but core must
// never depend on this package. The first Source adapters are introduced in
// Phase 3.
package sources
