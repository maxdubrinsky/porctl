# porctl

A fast, scriptable command-line client and MCP server for the [Porkbun](https://porkbun.com) domain API.

Manage domains, DNS, nameservers, URL forwarding, glue records, DNSSEC, and SSL bundles from your terminal — with a Terraform-style `dns edit` that opens your zone in `$EDITOR` and applies a reviewed plan.

## Features

- **Full Porkbun coverage** — domains (including contacts, transfers, bulk checks, aftermarket), DNS (records, history, preflight, scan, import, restore), nameservers, URL forwarding, glue records, DNSSEC, SSL, pricing, account top-up and invoices, email, webhooks, hosting, Cloudflare zone moves, Link in Bio, ANS agents, API key shares, closeouts, sandbox.
- **`dns edit`** — open a domain's DNS as a zone file (or YAML) in `$EDITOR`, then diff, plan, and apply. Records keep their IDs across edits; no churn.
- **Two output formats** — aligned tables by default, `-o json` everywhere for scripting and `jq`.
- **MCP server built in** — `porctl mcp` exposes read-only Porkbun tools over stdio to any MCP client (Claude, etc.).
- **Safe by design** — the underlying API can't move money or transfer a domain out, so an agent with your keys can't drain your account. See [Security](#security--handing-keys-to-an-agent).
- **Single static binary** — no runtime, no config files. Credentials via flags or env.

## Install

Homebrew (macOS):

```sh
brew install maxdubrinsky/tap/porctl
```

Or with the Go toolchain (any platform):

```sh
go install go.rpc.cafe/porctl/cmd/porctl@latest
```

Or download a prebuilt archive from the [releases page](https://github.com/maxdubrinsky/porctl/releases).

Verify:

```sh
porctl --version
porctl ping
```

## Authentication

1. Create an API key pair at **[porkbun.com/account/api](https://porkbun.com/account/api)**.
2. **Enable API access per domain** — Porkbun disables it by default. In the domain's controls, toggle "API Access" on for every domain you want `porctl` to manage. (`ping` and `pricing` work without it; everything else needs it.)
3. Provide the keys to `porctl` via environment variables (recommended):

```sh
export PORKBUN_API_KEY=pk1_xxxxxxxx
export PORKBUN_SECRET_KEY=sk1_xxxxxxxx
```

or per-invocation flags:

```sh
porctl ping --api-key pk1_xxxxxxxx --secret-key sk1_xxxxxxxx
```

Without credentials, authenticated commands print a clear error pointing you back here.

## Quick start

```sh
porctl ping                              # verify creds, show your public IP
porctl domain list                       # all domains in the account
porctl dns list example.com              # DNS records for a domain
porctl dns edit example.com              # open the zone in $EDITOR and apply changes
porctl dns list example.com -o json | jq # machine-readable output
```

## Command reference

Run `porctl <command> --help` for full flag listings. Every command accepts the [global flags](#global-flags) and `-o json`.

| Command | What it does | Example |
| --- | --- | --- |
| `ping` | Verify credentials and show your public IP | `porctl ping` |
| `pricing [tld...]` | Default registration / renewal / transfer pricing (no creds) | `porctl pricing com io dev` |
| `domain list` | List all domains in the account (`--labels` to include labels) | `porctl domain list` |
| `domain check <domain>` | Check availability and price for a domain | `porctl domain check example.com` |
| `domain get <domain>` | Metadata for one domain (status, expiry, locks) | `porctl domain get example.com` |
| `domain autorenew <domain> <on\|off>` | Toggle auto-renew | `porctl domain autorenew example.com on` |
| `ns get <domain>` | Show authoritative nameservers | `porctl ns get example.com` |
| `ns set <domain> <ns>...` | Replace nameservers | `porctl ns set example.com curitiba.ns.porkbun.com fortaleza.ns.porkbun.com` |
| `dns list <domain>` | List DNS records (`-t`/`-n` to filter) | `porctl dns list example.com -t A` |
| `dns get <domain> <id>` | Show one record by ID | `porctl dns get example.com 123456` |
| `dns create <domain>` | Create a record | `porctl dns create example.com -t A -n www --content 1.2.3.4` |
| `dns update <domain> <id>` | Update a record (only flags you pass change) | `porctl dns update example.com 123456 --content 5.6.7.8` |
| `dns edit <domain>` | **Edit the whole zone in `$EDITOR` with a plan/apply** | `porctl dns edit example.com` |
| `dns delete <domain> <id>` | Delete a record by ID | `porctl dns delete example.com 123456` |
| `dnssec list <domain>` | List registry DNSSEC (DS) records | `porctl dnssec list example.com` |
| `dnssec add <domain>` | Add a DS record | `porctl dnssec add example.com --key-tag 12345 --algorithm 13 --digest-type 2 --digest ABCD…` |
| `dnssec delete <domain> <keytag>` | Delete a DS record by key tag | `porctl dnssec delete example.com 12345` |
| `forward list <domain>` | List URL forwards | `porctl forward list example.com` |
| `forward add <domain>` | Add a URL forward (`--type temporary\|permanent\|masked`, `--redirect-type 301\|302\|307\|masked`) | `porctl forward add example.com --subdomain www --to https://example.org --type permanent` |
| `forward delete <domain> <id>` | Delete a URL forward by ID | `porctl forward delete example.com 98765` |
| `glue list <domain>` | List glue records (host objects) | `porctl glue list example.com` |
| `glue set <domain> <host> <ip>...` | Create a glue record | `porctl glue set example.com ns1 1.2.3.4 2001:db8::1` |
| `glue update <domain> <host> <ip>...` | Replace a glue record's IPs | `porctl glue update example.com ns1 5.6.7.8` |
| `glue delete <domain> <host>` | Delete a glue record | `porctl glue delete example.com ns1` |
| `ssl get <domain>` | Download the issued SSL bundle | `porctl ssl get example.com --out-dir ./certs` |
| `account` | Show balance and spend guards; subcommands cover top-up, invoices, verification, auto-topup | `porctl account invoices` |
| `dns history\|diff\|preflight\|scan\|import\|restore` | Zone restore points, diff, preflight checks, scans, bulk import, restore | `porctl dns history example.com` |
| `domain check-bulk\|contacts\|requirements\|transfer-*` | Bulk availability, contacts, TLD requirements, transfer setup and lifecycle | `porctl domain contacts example.com` |
| `webhook list\|get\|create\|update\|delete\|test\|...` | Webhook endpoints, deliveries, event types, secrets | `porctl webhook list` |
| `cloudflare connect\|inventory\|preview\|...` | Cloudflare zone move queue, preview, rollback, records and settings | `porctl cloudflare inventory` |
| `hosting plans\|get\|deploy\|...` | Hosting plans, static and WordPress sites, staging, backups, files | `porctl hosting plans` |
| `linkinbio get\|create\|add-link\|...` | Link in Bio page, links, profile, appearance, settings | `porctl linkinbio get example.com` |
| `ans list\|get\|register\|search\|verify-*` | AI agent registration, certificates, verification, directory search | `porctl ans list` |
| `email forwards\|mailboxes\|...` | Email forwards and mailboxes | `porctl email mailboxes example.com` |
| `apikey shares\|share\|revoke\|...` | API key site shares | `porctl apikey shares` |
| `closeout search\|get\|buy` | Expired-domain closeout search and purchase | `porctl closeout search --query example` |
| `aftermarket search` | Aftermarket domain listings | `porctl aftermarket search example` |
| `sandbox reset\|topup\|trigger-webhook\|mock\|mock-get` | API sandbox and mock server helpers | `porctl sandbox mock` |
| `mcp` | Run the MCP server over stdio | `porctl mcp` |

`domain`/`forward`/`list` accept aliases (`domains`, `forwarding`, `ls`, `rm`). Mutating commands (`delete`, `dns edit`) prompt for confirmation; pass `-y`/`--yes` to skip.

### Creating records

```sh
porctl dns create example.com --type A    --name www --content 1.2.3.4
porctl dns create example.com --type MX   --content mail.example.com --prio 10
porctl dns create example.com --type TXT  --content "v=spf1 -all"
```

Supported types: `A, AAAA, CNAME, MX, TXT, NS, ALIAS, SRV, TLSA, CAA, SSHFP, HTTPS, SVCB, DS, SMIMEA, OPENPGPKEY`. Use `@` (or omit `--name`) for the apex, `*` for a wildcard. TTL defaults to the account minimum (~600s).

### SSL bundles

```sh
porctl ssl get example.com                 # print the certificate chain to stdout
porctl ssl get example.com --out-dir certs # write fullchain.pem, privkey.pem (0600), pubkey.pem
porctl ssl get example.com -o json         # full bundle incl. private key as JSON
```

The private key is never printed to stdout in table mode — only written to disk (with `--out-dir`) or emitted with `-o json`.

## `dns edit` — the killer feature

`porctl dns edit <domain>` pulls the live zone, opens it in your editor, then computes a diff and shows a plan before touching anything. Records are matched by ID, so editing a line **updates** it, deleting a line **deletes** it, and a new line (with no ID) **creates** it. IDs are never churned.

```sh
porctl dns edit example.com                       # zone-file buffer (default)
porctl dns edit example.com --format yaml         # YAML buffer instead
porctl dns edit example.com --dry-run             # show the plan, apply nothing
porctl dns edit example.com --file zone.txt --yes # apply a buffer non-interactively (CI)
porctl dns edit example.com -o json               # print the plan as JSON (does not apply)
```

The editor is `$VISUAL`, then `$EDITOR`, then `vi`.

### Sample buffer (zone format)

```
; example.com — edit, save and close to apply.
;
; One record per line:  NAME  TTL  TYPE  CONTENT
;   @ = apex, * = wildcard.  MX/SRV priority goes first in CONTENT (e.g. "10 mail.example.com.").
;   Lines ending in  ; #<id>  are existing records — keep the id intact.
;   Add a line (no id) to create. Remove a line to delete. Change a line to update.
;
@      600   A      1.2.3.4              ; #301000001
www    600   CNAME  example.com          ; #301000002
@      600   MX     10 mail.example.com  ; #301000003
@      600   TXT    "v=spf1 -all"        ; #301000004
```

Say you change the apex `A` to `5.6.7.8`, add an `AAAA`, and delete the `CNAME`:

```
@      600   A      5.6.7.8              ; #301000001
@      600   AAAA   2001:db8::1
@      600   MX     10 mail.example.com  ; #301000003
@      600   TXT    "v=spf1 -all"        ; #301000004
```

### Resulting plan

```
~ update  @    A     5.6.7.8        #301000001
+ create  @    AAAA  2001:db8::1
- delete  www  CNAME example.com    #301000002

Plan: 1 to add, 1 to change, 1 to destroy.

Apply 3 change(s) to example.com? [y/N]
```

Confirm, and `porctl` applies creates, then updates, then deletes, printing each result. The YAML buffer (`--format yaml`) carries the same information as a list of records with `id`, `name`, `type`, `content`, `ttl`, `prio`, and `notes` fields — omit `id` to create, drop an item to delete. (`--format` is inferred from a `.yaml`/`.yml` extension when you use `--file`.)

## Output formats

- **`table`** (default) — aligned, human-readable columns.
- **`-o json`** — structured JSON for every command, ready for `jq` and scripts.

```sh
porctl domain list -o json | jq -r '.[].domain'
porctl dns list example.com -t A -o json | jq '.[] | {name, content}'
```

### Global flags

| Flag | Description |
| --- | --- |
| `--api-key` | API key (env `PORKBUN_API_KEY`) |
| `--secret-key` | Secret key (env `PORKBUN_SECRET_KEY`) |
| `-o, --output` | `table` (default) or `json` |
| `--timeout` | Request timeout (default `30s`) |
| `--ipv4` | Use the IPv4-only API host |
| `--base-url` | Override the API base URL |

## MCP server

`porctl mcp` runs a [Model Context Protocol](https://modelcontextprotocol.io) server over stdio, exposing **read-only** Porkbun operations as tools. Point any MCP client at it and pass your credentials in the launch environment.

### Client configuration

```json
{
  "mcpServers": {
    "porkbun": {
      "command": "porctl",
      "args": ["mcp"],
      "env": {
        "PORKBUN_API_KEY": "pk1_xxxxxxxx",
        "PORKBUN_SECRET_KEY": "sk1_xxxxxxxx"
      }
    }
  }
}
```

(Use the absolute path to `porctl`, e.g. `~/go/bin/porctl`, if it isn't on the client's `PATH`.)

### Tools (all read-only)

64 read-only tools across these families:

| Family | Tools |
| --- | --- |
| Core | `porkbun_ping`, `porkbun_pricing_get`, `porkbun_ssl_retrieve` |
| Account | `porkbun_account`, `porkbun_account_autotopup`, `porkbun_account_invoices`, `porkbun_account_invoice`, `porkbun_account_invoice_pdf`, `porkbun_account_topup_crypto_status` |
| Domains | `porkbun_domain_list`, `porkbun_domain_get`, `porkbun_domain_check`, `porkbun_domain_check_bulk`, `porkbun_domain_get_contacts`, `porkbun_domain_get_registration_requirements`, `porkbun_domain_get_transfer_setup`, `porkbun_ns_get`, `porkbun_aftermarket_search`, `porkbun_closeout_search`, `porkbun_closeout_get` |
| DNS | `porkbun_dns_list`, `porkbun_dns_get`, `porkbun_dns_history`, `porkbun_dns_diff`, `porkbun_dns_preflight`, `porkbun_dns_scan`, `porkbun_dnssec_list`, `porkbun_forward_list`, `porkbun_glue_list` |
| Email / webhooks | `porkbun_email_list_forwards`, `porkbun_email_list_mailboxes`, `porkbun_webhook_list`, `porkbun_webhook_get`, `porkbun_webhook_deliveries`, `porkbun_webhook_delivery`, `porkbun_webhook_event_types` |
| Cloudflare | `porkbun_cloudflare_get_connection`, `porkbun_cloudflare_inventory`, `porkbun_cloudflare_preview`, `porkbun_cloudflare_get`, `porkbun_cloudflare_get_queue`, `porkbun_cloudflare_get_records`, `porkbun_cloudflare_get_zone`, `porkbun_cloudflare_get_zone_settings` |
| Hosting | `porkbun_hosting_plans`, `porkbun_hosting_get`, `porkbun_hosting_backups`, `porkbun_hosting_files`, `porkbun_hosting_get_file`, `porkbun_hosting_get_staging`, `porkbun_hosting_get_wp_credentials`, `porkbun_hosting_manifest` |
| Link in Bio | `porkbun_linkinbio_get` |
| ANS | `porkbun_ans_list`, `porkbun_ans_get`, `porkbun_ans_check`, `porkbun_ans_certificates`, `porkbun_ans_search`, `porkbun_ans_verify_host`, `porkbun_ans_verify_artifact`, `porkbun_ans_verify_manifest` |
| API keys / sandbox | `porkbun_apikey_shares`, `porkbun_sandbox_mock_list`, `porkbun_sandbox_mock_get` |

The MCP surface is deliberately read-only — it exposes no record-mutating or money operations. Use the CLI directly for changes.

## Security / handing keys to an agent

A growing reason to use `porctl` is to let an AI agent manage your DNS. Giving any automated system credentials is risky, so it's worth being precise about the blast radius.

**The Porkbun API cannot spend money you don't already have, and cannot exfiltrate a domain.** Specifically, via the API an attacker (or a misbehaving agent) **cannot add funds, charge a card, or transfer a domain out** of your account. The most expensive thing the API can do — renewing or registering — draws from your existing **account credit balance**. So your maximum exposure is capped at whatever balance is sitting in the account.

To make spend **structurally impossible**:

- Keep your **account credit balance at $0**.
- Turn **auto-topup off** so nothing can refill it.

With $0 credit and no top-up, there is simply nothing for an API caller to spend, regardless of what keys leak.

On top of that, the MCP server is read-only, `--read-only` / `PORCTL_READONLY` refuses every mutating CLI command, and spend/delete commands require confirmation (or `--yes`). The CLI does expose money-moving commands (closeout purchases, account top-ups, hosting and mailbox purchases, transfer steps), so when an agent only needs to look, use the read-only MCP server or run the CLI with `--read-only`. Still, scope keys to only the domains you intend to manage (API access is per-domain).

> `porctl` also has a `--read-only` mode (flag, `PORCTL_READONLY`, or `read_only` in the config file) to disable all mutations on the CLI, and `porctl account` to inspect your balance, enforced spend limit, and auto-topup settings.

## License

Released under the [MIT License](LICENSE).
