# uuid

A command-line UUID generator and parser written in Go. Implements every version defined by RFC 9562.

## Installation

    go install github.com/pedroalbanese/uuid@latest

Or from source:

    git clone https://github.com/pedroalbanese/uuid
    cd uuid
    go build -ldflags="-s -w" .

## Usage

    uuid [-v version] [-n name] [-ns namespace] [-domain domain] [-id id]
    uuid -d UUID

## Generation

With no flags, generates a v4 (random) UUID. The `-v` flag selects the version.

    uuid              # v4
    uuid -v 1         # time + node
    uuid -v 2         # DCE security
    uuid -v 3 -n foo  # MD5 over namespace + name
    uuid -v 4         # random
    uuid -v 5 -n foo  # SHA-1 over namespace + name
    uuid -v 6         # reordered time
    uuid -v 7         # Unix time

v3 and v5 require `-n` (the name to hash). The default namespace is `dns`; `-ns` accepts `dns`, `url`, `oid` or `x500`.

v2 accepts `-domain` (`person`, `group`, `org`) and `-id`. Without `-id`, it uses the process UID or GID, depending on the domain.

## Parsing

`-d` takes a UUID and prints its fields. Use `-` to read from standard input.

    uuid -v 5 -n example.com | uuid -d -

Output follows the layout of the OSSP uuid utility.

    encode: STR:     16255a93-56c4-3cd9-97b0-99703b42c5be
            SIV:     29436967981291103734478149599122081214
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 5 (name based, SHA-1)
            content: 16:25:5A:93:56:C4:3C:D9:97:B0:99:70:3B:42:C5:BE
                     (not decipherable: SHA-1 message digest only)

The `content` field depends on the version.

- v1 and v6 show `time`, `clock` and `node`.
- v7 shows `time` (in milliseconds) and `random`.
- v3 and v5 show the bytes in hex, with a note that they are only a digest.
- v2 and v4 show the bytes in hex.

SIV is the UUID interpreted as a 128-bit big-endian integer.

## Versions

### v1 — time and node

    uuid -v 1 | uuid -d -

    encode: STR:     76bd66d6-ef59-11f1-b6b4-80ee73d78fbb
            SIV:     157832333443564102431700977899426779067
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 1 (time and node based)
            content: time:  2026-12-03 20:38:14.844795
                     clock: 14004 (usually random)
                     node:  80:ee:73:d7:8f:bb (global unicast)

The timestamp counts 100 ns intervals since 1582-10-15. The `node` is the interface MAC; on machines where no MAC is reachable, the library falls back to a random node and sets the multicast bit.

### v2 — DCE security

    uuid -v 2 -domain person | uuid -d -

    encode: STR:     000003e8-ef57-21f1-8500-80ee73d78fbb
            SIV:     3947648069460894930741724792673600955
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 2 (DCE security)
            content: 00:00:03:E8:EF:57:21:F1:85:00:80:EE:73:D7:8F:BB

The domain field replaces the 8 least significant bits of the v1 timestamp. The ID replaces the 32 least significant bits of the clock. In practice v2 is rare and the meaning of the domain is defined by the system, not by POSIX.

### v3 — MD5 over namespace + name

    uuid -v 3 -n example.com | uuid -d -

    encode: STR:     9073926b-929f-31c2-abc9-fad77ae3e8eb
            SIV:     192024268134951514946881496771146084587
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 3 (name based, MD5)
            content: 90:73:92:6B:92:9F:31:C2:AB:C9:FA:D7:7A:E3:E8:EB
                     (not decipherable: MD5 message digest only)

The UUID is the MD5 of `namespace || name`. The same pair always produces the same UUID, on any machine. The name cannot be recovered from the UUID.

### v4 — random

    uuid -v 4 | uuid -d -

    encode: STR:     94304167-eb72-461f-83df-ba90d10651e1
            SIV:     196994605967465726262014362624376799713
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 4 (random data based)
            content: 94:30:41:67:EB:72:46:1F:83:DF:BA:90:D1:06:51:E1

122 random bits. Carries no timestamp, node or name.

### v5 — SHA-1 over namespace + name

    uuid -v 5 -n example.com | uuid -d -

    encode: STR:     cfbe5e40-3f87-5b8a-9b3c-3f1a1f3e8e8b
            SIV:     272580400205973366182363473517490283659
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 5 (name based, SHA-1)
            content: CF:BE:5E:40:3F:87:5B:8A:9B:3C:3F:1A:1F:3E:8E:8B
                     (not decipherable: SHA-1 message digest only)

Same idea as v3, with SHA-1 instead of MD5. The 128 most significant bits of the SHA-1 form the UUID.

### v6 — reordered time

    uuid -v 6 | uuid -d -

    encode: STR:     01f1ef59-d7e1-68b2-ace0-80ee73d78fbb
            SIV:     2585426152705325693231269128571424699
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 6 (time, reordered)
            content: time:  2026-12-03 20:40:57.819768
                     clock: 11488 (usually random)
                     node:  80:ee:73:d7:8f:bb (global unicast)

The v1 time fields are reordered so that lexicographic order matches chronological order. Useful as a database primary key.

### v7 — Unix time

    uuid -v 7 | uuid -d -

    encode: STR:     01a23da4-1c96-7c74-a9a8-212aa4097fc8
            SIV:     2171630316119539913404075931486224328
    decode: variant: DCE 1.1, ISO/IEC 11578:1996
            version: 7 (UNIX time based)
            content: time:   2026-12-03 20:41:41.829
                     random: 04:5E:8A:64:FD:4C:85:65:FE:73

Unix timestamp in milliseconds in the 48 most significant bits, followed by the version and 74 random bits. Also sorts lexicographically by time, with more entropy than v6.

## Note on v6 in OSSP uuid

The OSSP `uuid` utility predates RFC 9562 and decodes v6 with the v1 formula, producing a meaningless timestamp (year 1610, for example). The decoding above follows the RFC and shows the correct timestamp.

## Exit codes

- `0`: success.
- `1`: usage error, invalid UUID, unsupported version, read failure, or missing file in `-c` mode (where applicable).

## Limitations

- v2 is rare and the domain field has semantics defined by the system, not by POSIX.
- v1 uses the interface MAC address; on machines where no MAC is reachable, the library falls back to a random node.
- The parser does not reverse v3 and v5 (they are hashes) nor recover the original name.
