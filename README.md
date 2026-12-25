# RebConnect API

The RebConnect API lets scripts on the same machine or the LAN control
[RebConnect](https://github.com/ppouria/RebConnect): start and stop profiles, switch Tun mode and
the system proxy, change the routing profile, run latency, IP and speed tests, and read
profiles and traffic statistics. It also manages RebConnect: imports profiles, adds and updates
subscriptions, deletes groups and profiles, changes settings, backs up and restores, and
restarts or shuts down RebConnect. Every request is encrypted and authenticated with a key that
RebConnect generates.

This repository holds:

- [`spec/`](spec): the [wire protocol](spec/protocol.md), the [requests](spec/api.md) and
  [test vectors](spec/vectors/v1.json);
- `rebctl`, a command-line tool that also serves a [web UI](#web-ui);
- `github.com/ppouria/rebconnect-api`, a Go library (package `rebconnect`).

## Enabling it in RebConnect

Open **Preferences → Integration Settings → RebConnect API**, enable the API, and press
**Copy for scripts**. That copies two settings, `REBCONNECT_ADDR` (default `127.0.0.1:9095`) and
`REBCONNECT_KEY`. Keep the key in a file that only you can read and point `REBCONNECT_KEY_FILE` at it,
or put `REBCONNECT_KEY` in the environment of your scripts:

```sh
export REBCONNECT_ADDR=127.0.0.1:9095
export REBCONNECT_KEY_FILE=~/.config/rebconnect/api-key
```

```powershell
$env:REBCONNECT_ADDR = "127.0.0.1:9095"
$env:REBCONNECT_KEY_FILE = "$HOME\rebconnect-api-key.txt"
```

## Headless RebConnect

`RebConnect --headless` runs RebConnect without a window, as a service or in a container. Its API is
on from the start: it listens on `127.0.0.1:9095` and keeps the key in `config/api.key` in
its data directory, readable only by the user RebConnect runs as. `RebConnect --print-connection`
prints the shell commands that export `REBCONNECT_ADDR` and `REBCONNECT_KEY_FILE` for it, never the
key itself. Run it through `eval` in sh, bash or zsh, as the user RebConnect runs as and with
the same `--data-dir`:

```sh
eval "$(RebConnect --print-connection)"
rebctl status
```

In PowerShell, set `$env:REBCONNECT_ADDR` and `$env:REBCONNECT_KEY_FILE` to the values it prints.
It exits with status 2 when the API is off or failed to listen, or when its key is not in a
file.

RebConnect running as root keeps its data in `/var/lib/rebconnect` on Linux, and the key file is
root's. `sudo` drops `REBCONNECT_KEY_FILE` from the environment, so run rebctl with `sudo`
and `--key-file` (and `--addr` when RebConnect listens elsewhere than `127.0.0.1:9095`), or
copy the key to a file of your own:

```sh
sudo RebConnect --print-connection
# export REBCONNECT_ADDR=127.0.0.1:9095
# export REBCONNECT_KEY_FILE=/var/lib/rebconnect/config/api.key
sudo rebctl --key-file /var/lib/rebconnect/config/api.key status

# or, as yourself
mkdir -p ~/.config/rebconnect
sudo install -m 600 -o "$USER" /var/lib/rebconnect/config/api.key ~/.config/rebconnect/api-key
export REBCONNECT_KEY_FILE=~/.config/rebconnect/api-key
rebctl status
```

In a container, run rebctl inside it, such as with `docker exec <container> rebctl
status`, and set `REBCONNECT_KEY_FILE` in the container's environment. The listener is on the
container's loopback, and admin requests are answered only from there.

`--api-listen`, `--api-key-file`, `--api-admin-lan` and `--api-allow` (or `REBCONNECT_API_LISTEN`,
`REBCONNECT_API_KEY_FILE`, `REBCONNECT_API_ADMIN_LAN` and `REBCONNECT_API_ALLOW`) change the listener;
`--api-listen off` turns the API off. An empty `--api-allow` or `REBCONNECT_API_ALLOW`, or one of
only commas and spaces, makes RebConnect exit with status 64; leave `REBCONNECT_API_ALLOW` unset to
let in every device. Headless RebConnect never sets the system proxy and
answers `starting` until it has started. `rebctl restart` makes it exit with status 75,
for its service manager to start it again, or start again when it was started from a
terminal (in the same process; on Windows as a new process); `rebctl shutdown` makes it
exit with status 0.
`RebConnect --health` prints `ok`, `degraded` and the state of the API's listener (`api`) as
one line of JSON, and exits with status 0 when RebConnect works.
[api.md](spec/api.md#headless-rebconnect) has the details.

`RebConnect --check`, run the same way, tells whether headless RebConnect can run as it is set up,
and changes nothing: the data directory, TLS, the core, the privileges that Tun and the kill
switch need, the ports, and the service manager, each on one `[ OK ]`, `[WARN]`, `[FAIL]` or
`[INFO]` line with a fix where there is one. It exits with status 0 when nothing failed, and
1 otherwise; missing privileges for Tun or the kill switch are only warnings.

Under systemd, run it as a `Type=notify` service: RebConnect reports when it has started, keeps
a status line for `systemctl status`, and with `WatchdogSec` reports that its main loop runs.
It also watches its own progress: it exits with status 71 when a profile has been starting
for 180 seconds or stopping for 90, and with 70 when its core has not been usable for 60
seconds, for its service manager to start it again. After three starts in a row without a
working core it stays up and restarts the core instead. [api.md](spec/api.md#systemd) has a
unit.

One RebConnect at a time can run Tun on a computer. `rebctl tun on` fails with `tun_conflict`
while something else holds Tun, such as another RebConnect, and `rebctl status` shows what.
When a network of the computer, such as a Docker bridge, already uses Tun's address, give
Tun another range: `rebctl settings set tun_ipv4_cidr=172.29.0.1/24`.
A RebConnect with a window warns when a headless RebConnect runs on the same computer, refuses Tun
while it runs, and does not update itself while it runs from the same installation.
[api.md](spec/api.md#one-tun-per-computer) has the details.

The kill switch lets clients open new connections to the RebConnect API wherever they connect
from: loopback is always allowed, and for a listener on another address it lets out the
replies from the API's port, so also those of another program on that port at another
address. On macOS, API connections already open when the kill switch is turned on are cut
once, and clients connect again. [api.md](spec/api.md#kill-switch) has the details.

If saved settings still keep headless RebConnect unreachable, such as Tun, or a kill switch
that ends your SSH session, start it once with `--no-resume --no-kill-switch` (or
`REBCONNECT_RESUME=0` and `REBCONNECT_KILL_SWITCH=0`): no profile starts and the kill switch stays
off for that run, so rebctl on its device can change the settings, such as with
`rebctl settings set kill_switch=false` or `rebctl tun off`. After three starts in a
row without a working core, RebConnect stays up instead of exiting with status 70 or 71, so the
API stays reachable. [api.md](spec/api.md#recovery) has the
details.

## rebctl

```sh
go install github.com/ppouria/rebconnect-api/cmd/rebctl@latest
```

or download a binary for Linux, Windows, macOS or FreeBSD from
[Releases](https://github.com/ppouria/rebconnect-api/releases).

rebctl reads the address from `REBCONNECT_ADDR` and the key from `REBCONNECT_KEY`, or from the
file that `REBCONNECT_KEY_FILE` names; for headless RebConnect, `eval "$(RebConnect --print-connection)"`
exports both variables. It never takes the key itself as an argument.

| Flag | |
|---|---|
| `--addr host:port` | RebConnect's API address. Default: `$REBCONNECT_ADDR`, else `127.0.0.1:9095` |
| `--key-file file` | Read the key from this file |
| `--json` | Print the response body as JSON instead of a table |
| `--timeout 30s` | Give up after this long; `0` waits as long as RebConnect may take |

Flags work before or after the command.

| Command | |
|---|---|
| `status` | State, running profile, modes, routing profile, version, and a Tun conflict when there is one |
| `groups` | Groups and their IDs |
| `profiles [--group N] [--name REGEX] [--ids 1,2]` | Profiles with their last test results |
| `connect <id> \| last \| best [--group N] [--name REGEX] [--max-age 1h]` | Start a profile. `best` starts the one with the lowest latency, first testing those without a result younger than `--max-age`. Also takes `--restart` and `--no-wait` |
| `disconnect [--no-wait]` | Stop the running profile |
| `toggle [--no-wait]` | `connect last` when idle, else `disconnect` |
| `tun on \| off \| toggle`, `proxy on \| off \| toggle` | Tun mode, system proxy |
| `routes`, `route <id>` | List the routing profiles, activate one |
| `test latency \| ip \| speed \| services \| compound (--group N [--name REGEX] \| <id>...) [--url] [--services] [--speed] [--service-ids ID,...] [--no-wait]` | Run a test and show the results. `--url`, `--services`, `--speed` and `--service-ids` are for `compound` only |
| `jobs`, `job <id>`, `cancel <id>` | Recent tests, one test, stop a test |
| `clear (--group N [--name REGEX] \| <id>...)` | Clear test results |
| `live` | Current traffic rates |
| `traffic [--by profile \| app] [--since 24h]` | Traffic totals; `--since` also takes days, such as `7d` |
| `logs [-n N] [-f]` | The last N lines of RebConnect's log, 200 by default. `-f` then prints new lines until interrupted, through lost connections and restarts of RebConnect. With `--json`, a JSON object per line |
| `import [--group N] (FILE \| - \| --url URL)` | Import share links, a subscription body, or a Clash, sing-box, Xray, WireGuard or OpenVPN configuration from a file of up to 900 KiB or standard input (`-`), or have RebConnect download a URL once. Default group: the one RebConnect shows |
| `sub add <url> [--name NAME] [--no-auto-update] [--no-update]` | Add a subscription group, named after the URL's host by default, and download it |
| `sub update (<id>... \| --all)` | Update subscription groups, or all that are not archived |
| `group add <name>`, `group rm <id>` | Add a group; delete a group with its profiles |
| `profile rm (<id>... \| --group N [--name REGEX])` | Delete profiles |
| `settings [get] [KEY...]`, `settings set KEY=VALUE...` | Show or change the [settings](spec/api.md#settings) the API manages. `true`, `false` and numbers are sent as such, anything else as text |
| `backup create [-o FILE] [--parts LIST]` | Write a backup archive, by default to `rebconnect-backup-<time>.thrbackup` |
| `backup restore FILE [--parts LIST] [--yes]` | Show an archive, ask, restore it and restart RebConnect. Default parts: `profiles,routes,otp,ip_lists` |
| `rulesets update` | Update the remote rule-sets of the running profile |
| `geo`, `geo update [geoip \| geosite]... [--only-missing]` | Show the geo files, download them again |
| `restart`, `shutdown [--yes]` | Restart RebConnect; make it exit, after asking |
| `web [--listen ADDR] ...`, `web passwd` | Serve the [web UI](#web-ui); set its password |
| `keygen [-o FILE]` | Generate a new key: print it, or write it to a new file that only you can read |
| `call <METHOD> <PATH> [key=value ...] [--body JSON]` | Send any request from [api.md](spec/api.md) and print the response body |
| `completion bash \| zsh \| fish \| powershell` | Print a [shell completion](#shell-completion) script |
| `version` | Print rebctl's version |

`rebctl help <command>` describes a command. `--name` is a case-insensitive regular
expression; quote it in the shell. `--parts` takes a comma-separated list of `profiles`,
`routes`, `settings`, `otp`, `ip_lists` (or `ip-lists`) and `icons`.

Requests that start or stop a profile wait for the result, up to `--timeout`. If RebConnect needs
longer it answers with the current state, such as `connecting`, and finishes on its own;
rebctl exits with 0. Imports, updates, deletes and downloads wait the same way, and say so
when they are still running in RebConnect; `--no-wait` returns at once. Tests and geo downloads
can take minutes, so give them a longer `--timeout`; a test that outlasts it keeps running in
RebConnect (`rebctl job <id>`).

`logs`, `import`, `sub add`, `group`, `profile rm`, `settings set`, `backup`, `restart` and
`shutdown` send admin requests. RebConnect answers them only on its own device, unless
**Allow management from the local network** is on in its RebConnect API settings, or headless
RebConnect was started with `--api-admin-lan`; elsewhere they fail with `forbidden`. Backup
archives hold your profiles' credentials and OTP secrets in plain text: rebctl creates
them readable only by you, so keep them that way.
RebConnect refuses to `backup restore` an archive whose profiles would run programs or read
files on its device, such as Extra Core profiles (`invalid_archive`); restore such an archive
in RebConnect's window. `backup restore` and `shutdown` ask before they act; without a terminal
to ask on, they need `--yes`.

Exit status: 0 success, 1 error from RebConnect (printed as `error: <code>: <message>`), an update
of a subscription, a rule-set or a geo file that failed, or a confirmation answered no, 2
usage error, 3 no connection, a rejected key, or another error such as a file that cannot be
read.

### Examples

```sh
rebctl status
rebctl groups
rebctl profiles --group 3 --name 'DE|NL'
rebctl connect 12
rebctl tun on
rebctl route 2
rebctl --timeout 2m test latency --group 3
rebctl traffic --by app --since 7d
rebctl logs -f
rebctl call GET /v1/profiles group=3
rebctl import links.txt --group 3
rebctl sub add 'https://sub.example.com/abc' --name Provider
rebctl --timeout 2m sub update --all
rebctl settings set log_level=debug test_url=https://cp.cloudflare.com/
rebctl backup create -o rebconnect.thrbackup
rebctl backup restore rebconnect.thrbackup --parts profiles,routes
```

Speed-test the profiles of group 3 whose names match `DE` or `NL`, then connect the fastest
([#1818](https://github.com/ppouria/RebConnect/issues/1818)):

```sh
best=$(rebctl --json --timeout 15m test speed --group 3 --name 'DE|NL' |
  jq -r '[.results[] | select(.download_bps > 0)] | max_by(.download_bps) | .id // empty')
[ -n "$best" ] && rebctl connect "$best"
```

```powershell
$job = rebctl --json --timeout 15m test speed --group 3 --name 'DE|NL' | ConvertFrom-Json
$best = $job.results | Where-Object download_bps -gt 0 | Sort-Object download_bps -Descending | Select-Object -First 1
if ($best) { rebctl connect $best.id }
```

One key to connect and disconnect, for a hotkey, a macro pad or a Stream Deck
([#1925](https://github.com/ppouria/RebConnect/issues/1925)):

```sh
rebctl toggle
```

and another to connect the profile with the lowest latency in the group RebConnect shows,
retesting results older than ten minutes:

```sh
rebctl connect best --max-age 10m
```

Tools that start programs from a hotkey often do not see your shell's environment; set
`REBCONNECT_KEY_FILE` as a user environment variable, or pass `--key-file`.

### Shell completion

`rebctl completion <shell>` prints a script that completes commands, flags, subcommands,
settings, backup parts and the other fixed values in bash, zsh, fish and PowerShell. When
RebConnect answers within a second, it also completes the IDs of profiles, groups, routing
profiles and tests, with their names. It reaches RebConnect as the other commands do: through
`REBCONNECT_ADDR` and the key, or `--addr` and `--key-file` on the line.

```sh
# bash: in ~/.bashrc (on macOS, ~/.bash_profile)
eval "$(rebctl completion bash)"
# zsh: in ~/.zshrc
autoload -Uz compinit && compinit
source <(rebctl completion zsh)
# fish
rebctl completion fish > ~/.config/fish/completions/rebctl.fish
```

```powershell
# In $PROFILE
rebctl completion powershell | Out-String | Invoke-Expression
```

bash can also load the script from bash-completion's directory: save it as
`~/.local/share/bash-completion/completions/rebctl`. zsh can load it from `$fpath`:

```sh
mkdir -p ~/.zfunc && rebctl completion zsh > ~/.zfunc/_rebctl
# and in ~/.zshrc, before compinit:
fpath=(~/.zfunc $fpath)
```

The scripts ask rebctl what completes, so they keep up with new versions of it.

## Web UI

`rebctl web` serves a web UI for RebConnect: the connection and its modes, profiles and
tests, imports and subscriptions, traffic, settings, backup and restore, and the live log.
The browser talks to rebctl, and rebctl to RebConnect through the RebConnect API, at the
address and with the key that the other commands use; RebConnect itself serves no web page.

```sh
rebctl web                       # serves http://127.0.0.1:9096/
ssh -L 9096:127.0.0.1:9096 server   # from another computer; then open http://localhost:9096/
rebctl web --listen '*:9096'     # on every address of this device, over HTTPS
rebctl web passwd                # set a new password
```

It listens on `127.0.0.1:9096` by default, which only this device reaches; from elsewhere,
use an SSH tunnel as above. On a network address it serves HTTPS with a self-signed
certificate that it creates in its state directory, and prints the certificate's SHA-256
fingerprint: compare it with the one your browser shows before you accept the certificate.
`--tls-cert` and `--tls-key` give it a certificate of your own. `--tls off` serves plain
HTTP, which carries the password and the session in the clear: use it only behind a TLS
reverse proxy.

Signing in takes a password. The first start creates one and prints it once. `rebctl web
passwd` sets a new one, read from standard input or asked for twice on a terminal, of at
least 8 characters; a running `rebctl web` then signs everyone out within 5 seconds.
`--password-file` takes the password from a file instead, such as a Docker secret, and
`passwd` then refuses.

| Flag | Variable | Default |
|---|---|---|
| `--listen ADDR` | `REBCONNECT_WEB_LISTEN` | `127.0.0.1:9096`. Takes `PORT`, `IP:PORT`, `[IPv6]:PORT` and `*:PORT` (every address), as RebConnect's `--api-listen` does |
| `--state-dir DIR` | `REBCONNECT_WEB_STATE_DIR` | systemd's `$STATE_DIRECTORY`, else `rebctl/web` in your configuration directory, such as `~/.config/rebctl/web`. It holds the password's hash and the certificate |
| `--tls auto \| on \| off` | `REBCONNECT_WEB_TLS` | `auto`: on, unless the address is loopback |
| `--tls-cert FILE`, `--tls-key FILE` | `REBCONNECT_WEB_TLS_CERT`, `REBCONNECT_WEB_TLS_KEY` | A self-signed certificate in the state directory |
| `--allow-host LIST` | `REBCONNECT_WEB_ALLOW_HOST` | Host names that browsers may reach it by, separated by commas or spaces, such as that of a reverse proxy. On loopback it answers `localhost`, `127.0.0.1` and `::1` without them; on a network address it checks host names only when this is set |
| `--password-file FILE` | `REBCONNECT_WEB_PASSWORD_FILE` | The password in plain text |

A flag wins over its variable. `--addr` and `--key-file` pick the RebConnect as for the other
commands; under systemd, `LoadCredential=api.key:/path/to/key` passes the key too.

The web UI is an admin client: it does what rebctl does, admin requests included, for
whoever signs in, so give its password only to those who may manage RebConnect. On RebConnect's own
device RebConnect answers its admin requests; elsewhere only with **Allow management from the
local network** on (`--api-admin-lan` in headless RebConnect), and the web UI says so where it
cannot act.

## Go library

```sh
go get github.com/ppouria/rebconnect-api
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	rebconnect "github.com/ppouria/rebconnect-api"
)

func main() {
	c, err := rebconnect.FromEnv() // or rebconnect.New(addr, key), with rebconnect.ParseKey or rebconnect.ReadKeyFile
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	job, err := c.RunTest(ctx, rebconnect.TestSpeed, rebconnect.SelectGroup(3, "DE|NL"))
	if err != nil {
		log.Fatal(err)
	}
	best, fastest := -1, int64(0)
	for _, p := range job.Results {
		if p.DownloadBPS > fastest {
			best, fastest = p.ID, p.DownloadBPS
		}
	}
	if best < 0 {
		log.Fatal("no profile passed the speed test")
	}
	st, err := c.Connect(ctx, best)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(st.State)
}
```

Every request in [api.md](spec/api.md) has a method: `Status`, `Groups`, `Profiles`,
`Profile`, `Connect`, `ConnectLast`, `ConnectLowestLatency`, `Disconnect`, `SetModes`,
`Routes`, `SetRoute`, `RouteSchema`, `RouteDetail`, `Warp`, `StartTest`,
`StartCompoundTest`, `RunTest`, `RunCompoundTest`, `Jobs`,
`Job`, `CancelJob`, `ClearResults`, `LiveStats`, `Traffic` and `Events`. The management
requests have `Logs`, `Connections`, `CloseConnections`, `CloseAllConnections`, `Import`,
`AddGroup`, `UpdateGroup`, `UpdateGroups`, `DeleteGroup`, `DeleteProfiles`, `ProfileConfig`,
`SetProfileConfig`, `AddRoute`, `UpdateRoute`, `DeleteRoute`, `SetWarp`, `RegisterWarp`,
`Settings`, `SetSettings`, `UpdateRuleSets`, `GeoAssets`, `UpdateGeoAssets`, `Restart` and
`Shutdown`;
`Backup` writes a backup archive to an `io.Writer`, and `UploadRestore`, `RestoreStatus`,
`ApplyRestore` and `CancelRestore` restore one. `Call` sends anything else, and `Send` does
too and returns the status and body as RebConnect sent them. A `Client` opens one connection per
call; `Client.Dial` opens a `Session` that carries several calls over one connection.

- Requests that change something wait for the result. With a deadline in `ctx`, RebConnect
  gets a `timeout` that ends a little before it; when that passes, the call returns what
  RebConnect has so far without an error: for a connection change the current `Status`, in state
  `connecting` for example. `rebconnect.NoWait()` returns at once.
- Admin requests, which read the log, the connections and profile configurations, import,
  edit, delete, change settings and WARP, back up, restore, restart and shut down, are
  answered only from RebConnect's own device unless RebConnect allows management from the local
  network; elsewhere they fail with `rebconnect.CodeForbidden`.
- `Events` and `Logs` follow RebConnect: call them again with the `Instance` and `Cursor` of the
  last result and a `Wait`, and RebConnect holds the call until something changes or a line
  follows.
- ID 0 is a valid group and profile ID. Select profiles with `rebconnect.SelectGroup(id, regex)`
  or `rebconnect.SelectProfiles(ids...)`.

Errors:

- RebConnect's error responses are `*rebconnect.APIError` values with `Status`, `Code` and `Message`.
  `rebconnect.ErrorCode(err)` returns the code, such as `rebconnect.CodeBusy`.
- `rebconnect.ErrRejected` means RebConnect closed the connection without answering. RebConnect does that
  when a request fails authentication, so the key is probably wrong, and also when it refuses
  the connection: an address outside the allowed list, too many connections, or an address
  that failed too often. After 5 failed attempts within a minute from one address, RebConnect
  refuses every connection from it for 60 s, so a client there that still has an old key
  locks out the others at that address, such as those behind the same NAT or those that
  reach a container through its published port. RebConnect skips that when a client at the
  address authenticated in the last 10 minutes, and never refuses loopback.
- Timeouts and cancellation return the `ctx` error, which `errors.Is` matches.

```go
_, err := c.Connect(ctx, 12)
switch {
case rebconnect.ErrorCode(err) == rebconnect.CodeBusy:
	// another profile is starting or stopping
case errors.Is(err, rebconnect.ErrRejected):
	// wrong key
case err != nil:
	log.Fatal(err)
}
```

## Security

- The key grants every request in [api.md](spec/api.md): whoever holds it controls RebConnect's
  connection, modes and routing, and can read your profiles' names, addresses, test results
  and traffic. On RebConnect's own device, or from the LAN when RebConnect allows management from
  there, it also imports, edits, deletes, changes settings, reads your connections and
  profile configurations and makes backups; configurations and backups hold your profiles'
  credentials in plain text.
- Keep the key out of command lines and shell history: use a key file that only you can read,
  or `REBCONNECT_KEY` from a secret store. rebctl never accepts the key as an argument.
- Traffic is encrypted and authenticated, on a LAN too, but there is no forward secrecy:
  whoever learns the key can read traffic recorded earlier. If the key leaks, generate a new
  one in RebConnect; for headless RebConnect, stop it, delete its key file, write a new one with
  `rebctl keygen -o <file>` and start it again. Keep the API on loopback unless you need
  it on the LAN, and there list the devices that may connect under **Allowed addresses** in
  the RebConnect API tab, or with `--api-allow` in headless RebConnect.

## License

[MIT](LICENSE).
