// Package selection admits and ranks caller-supplied candidates
// deterministically and explains every decision.
//
// A Candidate carries an application payload and Facts, a map of typed
// Values (strings, finite numbers, booleans and ordered string lists).
// A Requirement tests one fact with an Operator; Evaluate explains the result
// with a Reason whose Code is "matched", "not_matched", "missing_fact" or
// "kind_mismatch". Admit applies a list of requirements to one set of facts.
//
// Rank admits the candidates that satisfy every requirement, adds the weight
// of each matching ScoreRule, and orders the results by descending score and
// then ascending candidate ID, so the order never depends on input order.
// Select returns the first ranked result, or ErrNoMatch.
//
// The package performs no I/O, keeps no state and never mutates its inputs.
// Its functions are safe for concurrent use as long as callers do not mutate
// the inputs concurrently. Errors wrap the sentinel errors declared in this
// package; test for them with errors.Is.
package selection
