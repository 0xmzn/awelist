// Package awelist is the core library used by the awelist CLI to import, edit,
// enrich, and render awesome lists. An awesome list is a collection of links
// grouped by category.
//
// A [List] can be supplied directly or produced from Markdown with
// [ImportMarkdown]. Repository metadata can be requested for a [List]
// with [Enricher.Enrich] or for a slice of URLs with [Enricher.EnrichLinks].
// The outcome for an input URL can be read with [EnrichResult.Lookup].
package awelist
