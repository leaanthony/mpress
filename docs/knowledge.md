---
title: MCP knowledge base
description: Give agents precise, cited access to an M-Press documentation site without exposing authoring controls.
order: 5
---

M-Press turns every production site into a portable knowledge base. The same
build creates the reader-facing HTML and a deterministic set of agent-facing
artifacts. There is no crawler, database, Node process, or external indexing
service.

## What the build creates

The `knowledge/` directory contains a manifest and three JSON artifacts:

| File | Purpose |
| --- | --- |
| `manifest.json` | Site identity, languages, version, pages, and a digest for the complete bundle. |
| `pages.json` | Complete plain-text pages with source paths and canonical URLs. |
| `chunks.json` | Sections split at semantic headings with stable IDs and exact citation URLs. |
| `index.json` | A deterministic lexical index for local search. Each posting names a section by its position in `chunks.json`. |

Artifacts larger than 20 MiB are stored as deterministic `.json.gz` files.
Read their actual filenames from `manifest.json`; M-Press decompresses them
automatically when loading the knowledge base. The digest covers the
uncompressed JSON. This keeps large multilingual exports within typical static
hosting file limits.

Bundles built by M-Press v1.0.34 or later use schema 3, whose index postings
name a section's position instead of repeating its ID. That makes the index
several times smaller, and earlier M-Press versions refuse to load it. M-Press
still loads earlier bundles, including captured versions: schema 1 (plain
files) and schema 2 (some files compressed, M-Press v1.0.12 or later).

Long sections are split at word boundaries. Every part retains its page,
heading path, language, version, tags, source file, and citation. M-Press also
loads captured version artifacts when they are available, so an agent can
filter a search to a specific documentation release.

## Loading limits

The CLI, MCP server and authoring knowledge endpoint apply the same fixed limits:

| Input | Limit |
| --- | --- |
| Manifest | 16 MiB |
| Each artifact, stored and decompressed | 256 MiB |
| One bundle, including its manifest | 512 MiB |
| Current bundle and all mounted bundles combined | 1 GiB |
| Entries in the mounted `versions/` directory | 256 |
| Mounted version directories, including those without knowledge | 64 |

Bundle and combined budgets count decompressed bytes and are shared across
reads. A file must also fit the remaining budget in its stored form. Limits
apply before JSON decoding; decompression stops at the limit. Truncated gzip,
checksum failures, unsupported manifest/index schemas and mismatched bundle
digests fail loading. These serialized-input limits do not bound the larger
parsed store or peak process memory. An invalid or partly replaced bundle
returns an error; retry after a complete build.

Repeated or unnamed headings receive distinct deterministic section IDs.
Supported older bundles with duplicate section IDs are repaired in memory after
digest verification, without rewriting their files. This repair rebuilds the
search index and costs additional loading time and allocations. Duplicate page
or term identities are rejected. Mounted resource IDs include their snapshot
location and remain distinct from current resources even when versions match.

## Connect an MCP client

Run the server over standard input and output:

```sh
mpress knowledge /path/to/project
```

Configure a client to start that command:

```json
{
  "mcpServers": {
    "product-docs": {
      "command": "mpress",
      "args": ["knowledge", "/path/to/project"]
    }
  }
}
```

The server exposes three tools:

| Tool | Purpose |
| --- | --- |
| `site_info` | Read the site identity, languages, current version, artifact digest, and content counts. |
| `search` | Search sections with optional language, version, tag, and result-limit filters. |
| `get_page` | Read one complete page by its stable ID, route, or canonical URL. |

Pages are also normal MCP resources. Search results link to section resources,
which lets an agent retrieve only the supporting passage and preserve its exact
web citation.

## Security boundary

The knowledge server is separate from the development server. All its tools are
declared read-only, idempotent, non-destructive, and closed-world. It has no
editing, shell, Git, configuration, deployment, or translation tools. Document
content is explicitly treated as untrusted source material rather than agent
instructions.

For local use, prefer standard input and output. For HTTP, bind to loopback:

```sh
mpress knowledge --transport http --host 127.0.0.1 --port 3100
```

M-Press refuses to expose HTTP on another interface unless you provide a bearer
token with `--token`. A public hosted service should add proper user identity,
access control, rate limits, and audit logs in front of the same portable bundle.

## Measure retrieval quality

Keep representative user questions in a JSON evaluation suite. Each case names
the expected page routes and can restrict the language, version, or tags. Run it
after documentation or ranking changes:

```sh
mpress knowledge evaluate . --suite knowledge-evaluation.json
```

The report includes Recall@1, Recall@3, Recall@5, mean reciprocal rank, citation
coverage, and the top result for every failed case. Add `--json` for CI or a
dashboard. The M-Press repository includes a 30-question Wails v3 suite as a
working example.
