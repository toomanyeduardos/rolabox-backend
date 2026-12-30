# Design 002: Live Radio

- **Status:** Approved
- **Date:** 2026-12-23
- **Author:** Eduardo Flores, written with an AI assistant

This is a plan, not permanent documentation. As each stage is built, its lasting decisions move to
an ADR, a feature doc or the API contract (see [Where decisions go](#where-decisions-go)).

Live Radio is the first feature of [the backend service](001-backend-service.md). That document
covers what isn't specific to radio: hosting, API keys, admin login, security, cost limits and the
stages.

## Summary

Rolabox is an Android music and podcast player with a click wheel. Live Radio adds local US radio
stations to it. The user picks a state, gets that state's stations, and moves between them like the
presets of a car radio. It starts with the US, and the design leaves room for
[other countries](#adding-a-country).

The backend keeps the list of stations. Once a month it reads a public directory, cleans it, and
stores the result. The app downloads the list for one state and keeps a copy. **Audio never passes
through the backend:** the phone connects directly to each station's own stream.

## Goals

- Give the app a clean list of stations for any US state.
- Make adding a country a matter of rules and data, with no change to the API or app release.
- Let the owner hide, fix or add a station without an app release.
- Keep Live Radio working on the phone when the backend or the directory is down.

## Not in v1

- City or metro markets, and finding the user's location by GPS or IP address
- Countries other than the US, and nationwide search
- Station logos
- Plain HTTP streams
- Recording, proxying or re-encoding audio

## What the user gets

- **State:** chosen once, and changeable at any time. When there is more than one country, the user
  picks the country first. While there is only the US, the app skips that step.
- **Local Stations:** the chosen state's stations, most popular first.
- **Favorites:** from any state, synced with the user's Rolabox account through the app's existing
  Firebase sync. A favorite keeps the station's name and stream URL, so it doesn't need the backend
  to play. Changing state doesn't affect favorites. A [removed station](#removed-stations) leaves
  Favorites too.
- **Opening Live Radio:** shows Favorites if there are any, and Local Stations otherwise.
- **⏮ and ⏭:** move through the list that playback started from. Adding a favorite while listening
  doesn't change what they do.
- **Playback:** live only. Resuming after a pause rejoins the live stream. The song or show is
  displayed when the station sends it.
- **Mobile data:** the user can stop radio from using it. A 128 kbps stream uses about 58 MB an hour.

## How it works

```mermaid
flowchart LR
    directory[Radio Browser] --> job[Refresh job]
    schedule[Monthly schedule] --> job
    owner[Owner, in the admin site] -->|check for updates| job
    job --> db[(Stations)]
    db --> api[Public API]
    api -->|station list| app[Rolabox app]
    station[Station's own stream] -->|audio| app
```

All of it is in the `radio` package, with its own Postgres schema.

**Alternative considered: the app reading the directory directly.** It needs no backend, but there
would be no way to hide or fix a station, and every phone would depend on the directory being up.

## Station data

The source is [Radio Browser](https://www.radio-browser.info/), a community directory that needs no
key and describes its data as public domain. Requests identify the service with its own
`User-Agent`, as the directory asks.

Measured on 2026-12-21:

| Check | Result |
| --- | --- |
| US stations | 12,490, in one response of about 15 MB |
| US stations with a state | 79% |
| US streams on HTTPS | 82% |
| Utah stations | 102 |
| Utah streams that sent data | 101 of 102 |

The data needs cleaning: it has duplicates, stations listed in the wrong state, and web-only streams
mixed with AM and FM stations. Some well-known local stations are missing.

### The HTTPS check

The app plays only HTTPS streams, but the directory often lists an old HTTP address for a stream that
also works on HTTPS. In a random sample of 100 US stations listed with HTTP, 43 did. So a station
isn't dropped for its address alone, in any country:

1. An `http://` address is tried as `https://`, with nothing else changed.
2. If audio, or a playlist for it, comes back, we store the HTTPS address. If not, the station is
   left out.
3. An HTTPS address that worked is remembered. Later refreshes don't test it again while the
   directory's address stays the same and the directory says it works.
4. An address that failed is tried again in the next refresh.

This should keep about 90% of US stations before the other rules, instead of 82%. The app never sees
an HTTP address.

The addresses come from a directory that anyone can edit, so the check treats them as untrusted. It
never connects to private or internal network addresses, including after a redirect. It reads only
the first few kilobytes, gives up after a few seconds, and limits how many run at once, in total and
for each host.

### Cleanup rules for the US

1. Keep stations that the directory says are working and that have an HTTPS address, after the
   [HTTPS check](#the-https-check).
2. Convert the state to its region code, such as `US-UT`. Leave out stations with no recognizable state.
3. Merge duplicates, by stream URL and by call sign.
4. Prefer stations that look like AM or FM: a call sign or a frequency in the name.
5. Apply the owner's changes last, so they always win.

Rule 4 is the least certain. Too strict, and it drops real stations with names like "X96". Too loose,
and web-only streams stay. It will be tuned on Utah, California and Wyoming in stage 3. Missing about
half of a state's stations is acceptable in v1. Listing stations that don't belong is worse.

## Adding a country

The US is the only country in v1. Others may follow, in any part of the world, and their rules are
**not defined yet**. The design only makes sure that they fit.

**What is general from the start:**

- A **region** is any part of a country: a US state, a Canadian province, a German state. The API,
  the database and the code say "region", and only the US rules know about states.
- Countries and regions use the ISO 3166 codes, such as `US` and `US-UT`.
- A country can have **no regions**, and then has one list for the whole country.
- Each country has its **own cleanup rules**, in the code and with their own tests. Call signs and
  AM or FM frequencies in a name are US rules, not general ones.
- Each country is refreshed, checked and published separately, so a problem in one never holds
  another.
- A country is **off** until the owner turns it on. The app gets the available countries and regions
  from the API, so turning one on needs no app release.

**What each country needs before it is turned on:**

1. Data good enough to be useful, tested the way the US was.
2. Its own cleanup rules, and a decision about stations with no region.
3. A check of that country's requirements for an app like this one.
4. Rolabox available in that country's store, in a language its users read.

The data varies a lot, so the US rules can't simply be reused. Measured on 2026-12-23, before
cleanup:

| Country | Stations | With a region | On HTTPS |
| --- | --- | --- | --- |
| US | 12,490 | 79% | 82% |
| Germany | 6,859 | 44% | 65% |
| Brazil | 2,865 | 52% | 90% |
| UK | 2,445 | 43% | 66% |
| Mexico | 1,914 | 73% | 85% |
| Australia | 1,727 | 63% | 36% |
| Canada | 1,701 | 63% | 73% |
| Chile | 752 | 21% | 87% |

### Chile, the likely second country

Nothing is decided yet. This is what the data shows, measured on 2026-12-23:

| Check | Result |
| --- | --- |
| Stations | 752, all marked as working by the directory |
| Stations with a region | 161, or 21%. Among the 50 most popular, 21 |
| Streams on HTTPS | 652, or 87% |
| HTTPS streams that sent data, in a sample | 55 of 57 |
| Those that offer now-playing information | 51 of 57 |
| HTTP streams that also work on HTTPS | 49 of 100 |

- **Streams are good.** Large national stations are there, such as Bío-Bío, Cooperativa, ADN,
  Concierto, Pudahuel and Rock & Pop.
- **Regions are not.** Chile has 16, but a picker by region would leave out four of every five
  stations. One list for the whole country, most popular first, fits the data better.
- **The HTTPS check matters here.** Concierto, Pudahuel, FM Dos and Rock & Pop have HTTP addresses in
  the directory, but the same addresses work on HTTPS. The check should keep about 93% of stations.
- **The US rules for names don't apply.** Only 1 name has a call sign, and about a quarter mention a
  frequency, FM or AM. Web-only streams are mixed in, so Chile needs another way to tell them apart.

## Refreshing the list

The job runs monthly for each country that is on, and whenever the owner asks for it from the admin
site.

1. Download the country's full list.
2. Run the [HTTPS check](#the-https-check), then the country's cleanup rules.
3. Compare it with the stored list by station ID, giving **added**, **changed** and **removed**.
4. Check that the result is safe to publish.
5. Save only the differences, and update the version of each region that changed.

**Why the full list and not only recent changes.** The directory can return recent changes, but a
list of changes can miss stations that were deleted, and popularity and stream health are updated
apart from a station's change date. One request per country each month, 15 MB for the US, is small
enough that comparing it here is simpler and more reliable.

**Publishing.** A scheduled run publishes by itself unless a check fails. A run the owner starts
shows a summary first, and publishes when approved.

**Safety checks.** A run is held for the owner, and the current list stays live, when:

- the download fails, is incomplete or can't be read, or
- a region loses half or more of its stations, and at least 5, or
- the whole country loses a fifth or more.

Holding a run is harmless: users keep the previous list, and the owner gets an alert. The minimum of
5 stops a small region from holding every run. Wyoming had only 8 HTTPS stations on 2026-12-21, before
cleanup. The country check still catches a bad download. These numbers are starting points, to be
adjusted once real refreshes show what is normal.

## Removed stations

There are two kinds of removal, because they mean different things.

| | Removed by source | Removed by Rolabox |
| --- | --- | --- |
| Meaning | The station has died, or has been gone from the directory for a long time | The owner removed it, for example because the station asked |
| Set by | The refresh, after 90 days missing or not working | The owner, in the admin site |
| Takes effect | In the next refresh after 90 days | At once in the API, and at the app's next weekly check |
| Leaves Local Stations | Yes, already since it first went missing | Yes |
| Leaves Favorites | Yes | Yes |
| Can come back | By itself, if the directory lists it as working again | Only if the owner restores it |

- **Before the 90 days are up,** a missing station leaves Local Stations but stays in Favorites, and
  plays if its stream still works. A short outage never costs anyone a favorite.
- **Each removal records** its kind, its date and optional **notes**. Notes are only for the owner:
  the API never returns them.
- **A station removed by Rolabox stays removed** if the directory lists it again under a new ID. The
  refresh also matches it by stream URL and call sign.
- **The app hides a removed favorite, and doesn't delete it,** so it returns if the station does.
- **Hiding is different from removing.** The owner hides a station that doesn't belong in a region's
  list, such as a web-only stream. That doesn't touch Favorites.

## Data model

| Table | Holds |
| --- | --- |
| `station` | Our station ID, the directory's ID, name, country, region, stream URL, format, popularity, and when it was last seen working |
| `station_override` | The owner's changes: hidden, or a corrected name, region or URL |
| `station_removal` | Each removal: its kind (`source` or `rolabox`), date, notes, and the date it was restored, if it was |
| `country` | Each country's code, name, and whether it is on |
| `region` | Each region's code, name and country, its list's current version, and when it changed. A country with no regions has a single row for the whole country |
| `refresh_run` | When each run happened, its country, its result, and its counts of added, changed and removed |

- **We assign our own station IDs.** Favorites refer to them, so changing directory later doesn't
  break anyone's favorites. Stations the owner adds have no directory ID.
- **Overrides are stored apart from directory data,** so a refresh can never undo one.
- **Admin actions** are recorded in the platform's audit log.

## Public API

These endpoints follow the service's [rules for every endpoint](001-backend-service.md#rules-for-every-endpoint),
and need an [API key](001-backend-service.md#api-keys).

### `GET /v1/radio/places`

```json
{
  "countries": [
    {
      "code": "US",
      "name": "United States",
      "regions": [
        { "code": "US-UT", "name": "Utah" }
      ]
    }
  ]
}
```

The countries that are on, and their regions, for the app's picker. A country with no regions has an
empty `regions`. The app saves it, like the station lists.

### `GET /v1/radio/stations?country=US&region=US-UT`

```json
{
  "country": "US",
  "region": "US-UT",
  "updatedAt": "2027-01-01T06:00:00Z",
  "stations": [
    {
      "id": "st_01example",
      "name": "Example FM 100.1",
      "streamUrl": "https://stream.example.com/live",
      "codec": "AAC",
      "bitrateKbps": 96
    }
  ]
}
```

- Stations are in display order.
- The app checks for a new list once a week at first.
- When a list has changed, the app gets the whole list again. At 6 to 50 KB compressed, sending only
  the differences isn't worth the complexity.
- `region` is left out for a country with no regions.
- An unknown country or region, or one that is off, is a `404`. A missing `country`, or a missing
  `region` where the country has them, is a `400`.

### `GET /v1/radio/removed`

```json
{
  "updatedAt": "2027-01-01T06:00:00Z",
  "stations": [
    { "id": "st_02example", "removedBy": "rolabox", "removedAt": "2026-12-28" }
  ]
}
```

The stations of both kinds that are removed now. Favorites keep their own copy of a stream, so
leaving a region's list doesn't stop a station from playing there. The app reads this small list with
its weekly check, and hides those stations from Favorites.

## Admin section

- Find a station by name, country or region.
- Turn a country on or off.
- Hide, correct or add a station.
- Remove a station, with notes, or restore one. See every removed station with its kind, date and
  notes.
- Start a refresh, review its summary, and publish or reject it.
- See past refreshes.

## Privacy

The backend sees which region was requested, but not what anyone listens to. Each station's server
sees the phone's IP address when it plays. The app's privacy policy must describe both before Live
Radio is released.

## Traffic and cost

This assumes one full list per user per month at 25 KB, plus a small weekly check.

| Monthly users | Expected bill |
| --- | --- |
| 1,000 | $0 |
| 10,000 | $0 |
| 100,000 | Under $1 |

These are estimates, to be compared with real usage after stage 8.

## Testing

These are in addition to the service's [own tests](001-backend-service.md#testing).

| Test | What it proves | From stage |
| --- | --- | --- |
| Cleanup | Each country's rules keep, drop and merge the right stations | 3 |
| Regions | A made-up country with no regions works | 3 |
| Comparison | Added, changed and removed stations are found correctly | 6 |
| HTTPS check | An HTTP address is replaced only when HTTPS gives audio, and private addresses are never contacted | 6 |
| Refresh safety | Incomplete directory data is never published | 6 |
| Removal | Both kinds of removal take effect, and a removed station stays removed when listed again | 6 |

The tests use a small saved sample of the directory, and a local server in place of real stations.
The app's tests use fixed station data and a test stream.

## Stages

Live Radio is built in stages 3, 5, 6 and 7 of the [service's stages](001-backend-service.md#stages).

## Where decisions go

| Decision | Permanent home | Before stage |
| --- | --- | --- |
| Refresh rules, removals, station IDs, and how a country is added | ADR in this repo | 5 |
| Playback, favorites and saved lists | ADR in the app's repo | App work |
| What the user sees | Feature doc in the app's repo | App work |

## Risks

| Risk | What we do about it |
| --- | --- |
| The cleaned list doesn't feel like local radio | Test it on three states in stage 3, before any cloud work |
| The directory shuts down or returns bad data | Keep our own copy, hold unsafe refreshes, and use our own station IDs |
| A stream stops working between refreshes | The app says so and moves on; the owner can refresh or fix it |
| US assumptions spread through the code, and make other countries hard to add | Only the US rules know about states and call signs, and a test adds a made-up country with no regions |
| A station asks to be removed | Remove it, which also reaches Favorites |

## Open questions

1. Which countries come after the US, and what are their rules? [Chile](#chile-the-likely-second-country)
   is the most likely. Nothing before stage 8 depends on it.
