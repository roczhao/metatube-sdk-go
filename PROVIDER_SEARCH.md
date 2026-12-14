# Movie provider changes

AVBASE is registered in standard and experimental builds. An empty AVBASE
response for a padded FANZA CID triggers one catalog-number query. Only
exact catalog matches survive that retry. Actor names come from AVBASE.
This does not change actor IDs, merge people or update Emby records.

FANZA cover parsing and digital sorting are adapted from
metatube-community/metatube-sdk-go@529143752211effbf0ce6a6a8d00b7b9a7552adc.
The current JS engine and public IsDigitalVideoURL helper remain supported.
Region availability still depends on network egress.

## Aggregate search

GET /v1/movies/search?q=... waits up to 12 seconds for the provider fan-out.
DB fallback and response processing are outside this time limit. Valid hits
are returned even on partial failure. Case-insensitive exact catalog numbers
rank first. Without hits, a deadline yields 504, failure or skipped sources
yield 502, and clean misses yield 404. An available DB result can recover a
failed search. Clients should avoid immediate retries on 502 or 504.

Use full=true to wait for all admitted providers and bypass cooldown.
Three consecutive failures or timeouts trigger a one-minute cooldown.
There are four concurrent aggregate workers per source, including late
workers. Cancellation stops waiting. Provider I/O still follows provider
timeouts. Explicit provider queries bypass aggregate limits.

GET /v1/providers/stats uses the existing /v1 authentication settings.
Per-process aggregate counts reset at restart. Hit rate is Hits divided
by Hits + Empty + Failed + Timeout when nonzero. Inapplicable, skipped
and cancelled work and aggregate fallback rows are excluded. ID lookups
may hit provider caches. This measures search outcomes, not network uptime.

## Before rollout

Verify old bindings and preserve metadata externally before replacing an
ephemeral database. Lazy movie detail reads support exact SOD and FC2PPVDB
cache keys only. Missing records and forced refreshes cannot be recovered
from those sources. Check FANZA from the intended region and validate
actor matching with the actual client. To roll back, restore the prior
server image and configuration. No schema migration is introduced here.
