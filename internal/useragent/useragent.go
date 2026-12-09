// Package useragent holds the User-Agent sent to podcast feeds and hosts.
package useragent

// String follows the common "Mozilla/5.0 (compatible; <bot>)" pattern.
// Some podcast hosts (art19, for one) hold a request for half a minute and
// then answer 503 when the User-Agent is a bare product name, but serve
// this form at once. The program's name stays in it so hosts can tell who
// is asking.
const String = "Mozilla/5.0 (compatible; podcast2markdown/1.0)"
