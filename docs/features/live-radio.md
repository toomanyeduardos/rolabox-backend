# Live Radio

How the feature behaves today. The plan for the rest is in [its design](../design/002-live-radio.md).

## Cleaning the list

The stations come from [Radio Browser](https://www.radio-browser.info/), a public directory that anyone
can edit. Each country has its own rules, in `internal/radio`. They run in this order, and a station is
dropped by the first one it fails:

| Rule | Keeps a station when |
| --- | --- |
| `region` | Its region is recognized. A country with no regions skips this rule |
| `working` | The directory's last check of its stream worked |
| `https` | Its address is HTTPS. Trying HTTPS for the HTTP ones needs the network, and comes in stage 6 |
| `local` | It looks like real local radio, by the country's own rule |
| `duplicate` | No more popular entry in the region is the same station |

Duplicates are merged last, so an entry that is dropped never replaces one that isn't.

### The US

A **call sign** is a station's official name, such as KUER. A **mount** is the last part of a stream's
address, and often contains it, as in `kdxufmaac`.

- **Local** means an AM or FM station: a call sign in the name or the mount, or a frequency in the name.
- **Some companies rent a stream to anyone,** such as Live365 and Zeno. Most of what they carry is
  web-only, often with a made-up frequency. There, a station needs both a call sign and a frequency, or
  a call sign with its band, such as `KPTL-LP`.
- **Two entries are the same station** when they share an address, a call sign, or a station number on
  a host that uses them. An **HD channel**, an extra station inside another's signal, counts as its own.

What the rules get wrong, on purpose or for now:

- A real station with no call sign or frequency in its entry is left out, such as BYUradio. Missing a
  station is better than listing one that doesn't belong.
- A web-only station that makes up a frequency, on a host of its own, stays.
- An AM and an FM station with the same call sign are merged, even when they carry different programs.

## The saved sample and its reports

`internal/radio/testdata/us-sample.json` has every station that the directory listed in California, Utah
and Wyoming on 2026-12-29. Unused fields were left out, and so were sessions and tokens in addresses.
Tests read it, and never call the directory.

A report for each state, in `internal/radio/testdata/reports`, says what each rule kept and dropped,
and why. A test fails when a report is out of date. After changing a rule, write them again and review
the difference:

```bash
go test ./internal/radio -update
```

| State | Listed | Kept | Dropped |
| --- | --- | --- | --- |
| California | 1,041 | 224 | 817 |
| Utah | 102 | 48 | 54 |
| Wyoming | 10 | 4 | 6 |
