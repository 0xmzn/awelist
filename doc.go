// Package awelist is used to import, edit, enrich, and render awesome lists.
// An awesome list is a collection of links grouped by category.
// No file paths are required by this package.
//
// # List input
//
// A category tree can be built with [ImportMarkdown] or supplied as a [List].
// For repository checks without a category tree, raw URLs can be supplied
// to [Enricher.EnrichLinks].
//
// # Repository checks
//
// An [Enricher] must first be created with [NewEnricher]. A token for each
// provider to be used must be supplied. A token can be omitted if checks
// from that provider are not needed.
//
// A category tree is checked with [Enricher.Enrich]. A flat slice of URLs is
// checked with [Enricher.EnrichLinks]. For a first run, nil can be supplied
// as the previous lock. For later runs, the Lock field from [EnrichResult]
// and a positive TTL in [EnrichOptions] can be supplied to reuse recent results.
//
// The outcome for an input URL can be read with [EnrichResult.Lookup].
// A failed check is reported separately from repository status. A status of
// [StatusNotFound] is not proof that the original link is broken. The rules
// for reporting or removing entries are set by the caller.
package awelist
