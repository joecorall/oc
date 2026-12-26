# Orthodox Christianity

I’m building this independent calendar to learn more about Orthodox worship by bringing several sources together. Please verify readings, fasting and feast days with your local parish or synod.

Go 1.22+ and Make build a static site with 3,652 daily entries for 2026–2035. All calendar data, texts, icons and fonts are served from the same site. No database, API key or application server is needed.

**Donate** opens the verified giving link for the [Diocese of Eastern America](https://www.easterndiocese.org/news/2838/the-eastern-american-diocese-of-the-serbian/), a source for this calendar. Gifts go directly to the diocese through its [Tithe.ly form](https://give.tithe.ly/?formId=7a46f084-51c6-4881-99c0-359970942aef). The project collects no money.

## First build

Run `make ship` in a fresh checkout with Go 1.22+ and GNU Make. Git includes the 2026–2035 calendars, daily commemorations and reading references, saints’ lives, four Bible editions, service index and prayer texts. Builds and tests run offline.

Use `make setup` only to recover missing inputs from upstream. Use `make daily` to resume the optional [daily import](#daily-diocesan-import). Review snapshot changes before committing. For a separate local backup, run `make snapshot`. Running `make restore` overwrites the corresponding files with the contents of a trusted `calendar-data.tar.gz`.

## Source data

The [data guide](data/README.md#storage-layout) maps each record type to its file. For example, the English text of Luke 18 is in [LUK.jsonl](data/bible/eng-web/LUK.jsonl). Each line holds one verse. The [December 2026 diocesan calendar](data/calendar/eastern-america/daily/2026-12.json) stores citations separately from the verse text.

`make snapshot` backs up imported data. Keep the reviewed mappings and configuration in Git. `make restore` also reads older backups that used one JSON file per edition.

## Preview and upload

    make preview

Open [the local preview](http://127.0.0.1:8080/#2026-12-04). The server verifies every file in `cloudflare.zip` against `dist/` and serves the ZIP on loopback. This works without an internet connection. Opening `index.html` through `file://` prevents the browser from fetching the other files. Restart after editing. Ctrl+C stops the server. Use `PORT=9090` to change the port.

### Publish oc.joecorall.com

Run `make worker-check` to rebuild the calendar, verify `dist/` against the ZIP and run Wrangler in dry-run mode. This needs Docker, Bash and network access for npm. It requires no Cloudflare credentials.

Run **`make deploy`** (also `make worker-deploy`) to test, rebuild, verify and publish to [late-cell-a78e in production](https://dash.cloudflare.com/6f003188e2b65eb00e9948019df69b25/workers/services/view/late-cell-a78e/production). The account and Worker are already selected. Only the generated site in `dist/` is published.

Create an [API token](https://dash.cloudflare.com/profile/api-tokens) using the [Edit Cloudflare Workers template](https://developers.cloudflare.com/workers/ci-cd/external-cicd/github-actions/#api-token) scoped to this account. Paste it at the hidden prompt. For automation, supply `CLOUDFLARE_API_TOKEN` through the environment. Keep the token out of the repository and command history.

### Manual ZIP upload

    make ship

This tests, builds and verifies the upload. Drop **cloudflare.zip** into [Cloudflare Pages Direct Upload](https://developers.cloudflare.com/pages/get-started/direct-upload/). The ZIP contains the generated site. The source archive, import cache and review CSV stay local.

On Android, open the published HTTPS calendar in Chrome. Tap **Install app** when it appears below the calendar header, or choose **Install and create shortcut** → **Install** from Chrome’s menu. The app opens on the current day. Saved links to individual dates still work. The hosted calendar needs a connection to load its data.

| Command | Result |
|---|---|
| make | List commands |
| make build | Build the default ten-year site offline |
| make inspect | Check every ZIP entry against dist/ and show sizes and the ZIP checksum |
| make day DATE=2027-05-02 | Inspect a resolved day in JSON |
| make audit PARISH=example | Compare two example parish appointments with annual sources in CSV |
| make feasts YEAR=2040 | Calculate nominal feast dates offline |
| make build YEAR=2027 THROUGH=2029 DIOCESE=canada | Change the range and initial diocese |
| make test | Run the calendar and coverage tests offline |

## How the site loads

The browser takes the visitor’s local civil date or a bookmark such as `#2026-12-04`. JavaScript computes the Julian month and day and checks it against the exported calendar. December 4, 2026 loads `days/11-21/index.html` for the Prologue and `months/2026-12.json` for the civil calendar. The 366 standalone Julian pages include February 29. Readings, fasting and movable feasts still depend on the year and selected diocese.

The reader inserts the relevant accounts into the day, including any linked lives from other dates. It loads saint records by Julian month and Bible text in groups of up to 24 chapters, with available translations together. Search loads the selected year. The browser reuses downloaded files while the page stays open.

## Using the calendar

The daily view opens first. Use the arrows for adjacent days or press **Calendar** to browse months, pick a date or open the feast planner. Press Escape to cancel without changing the day. The daily view and calendar use **Strict**, **Fish, oil and wine** and **Oil and wine**. Special rules have distinct symbols in the month grid and matching labels in the legend and daily view. These include **Total abstinence**, **No meat** (Cheesefare), **Dry foods**, **Wine only** and **Caviar**. Days without a fast or fasting notation stay blank. **Compare** shows the underlying sources. The browser remembers the diocese locally if storage is available. On a hosted site the query string can select a profile, for example `?diocese=canada#2026-06-07`. The page defaults to the visitor’s local day when available. Search looks within the selected year.

Open **December 4, 2026** to see the Entrance of the Theotokos on November 21 Julian. Select the icon for an enlarged view and its provenance. The 31 feast images cover every entry in the feast planner, including [the twelve Great Feasts](https://www.oca.org/fs/icons-of-twelve-great-feasts), Pascha, selected days of the Triodion and Pentecostarion, and Serbian commemorations. The planner also shows icons for dates beyond the daily export. Icons follow nominal feast dates, so two can appear together. No icon changes the day's readings or implies a local transfer.

Scripture appears directly on the day page. Use the language buttons to read New Testament passages in **English**, **Српски** or **Ελληνικά**. The reader keeps the last New Testament selection until you reload. Use **Saints ↓** to skip straight to the commemorations. Additional readings follow the saints when there are separate Liturgy readings. Identical passages appear once, with their sources. The Old Testament uses the English Septuagint. The calendar reference stays in the title when an edition numbers the text differently.

The complete available lives appear beneath Scripture. The day’s hymn, reflection, contemplation and homily follow the commemorations and supplementary readings. The **Library** gathers those texts for the selected day. The **Services** tab is a reference index of titles. It does not contain complete service books. **Sources** keeps differing appointments and fasting information together. The reader works offline. External references are optional and open in a separate tab. No online requests are needed to view the saved texts or images.

### Saints and Scripture

**Readings & saints** lists the readings, people and collective commemorations together with their sources. Shared accounts appear once. Commemorations without a local biography are listed separately. Select a name for aliases and related commemorations, or the credit beneath a heading for the permanent link to that account. Search also accepts linked names such as Joanikije, Ioannicius and Јоаникије. A shared biography can belong to several people. The book's Julian date stays visible even when a calendar commemorates the person on a different day.

Select a portrait or commemorated icon to enlarge it and see the source, credit and reuse terms. The day heading shows up to two images, with planner feasts first. All linked images appear beside the accounts or individual commemorations, including those without biographies. For examples, see Constantine and Helena on **June 3, 2026** and the Tikhvin, Hodegetria and Lydda icons on **July 9, 2026**.

Each saint, life and work of art has a permanent link within the reader. For example, open December 14, 2026, select **St. Philaret the Merciful**, then select the life heading or the picture. Each opens its own record. Copy the browser address to share it on a hosted site.

| Record | Example fragment |
|---|---|
| Saint | `#saint/philaret-amnia` |
| Life | `#life/ohrid-philaret-amnia` |
| Icon | `#media/philaret` |

Philaret’s life comes from the [Prologue](https://github.com/ochrid-com/prologue-from-ochrid/blob/434951d54edff65b7b393b3297a634b316d48cab/markdown/12/12-01.md). Its references include [Holy Trinity](https://www.holytrinityorthodox.com/calendar/los/December/01-02.htm). The [nineteenth-century icon](https://commons.wikimedia.org/wiki/File:Icon_Filaret_Milostiviy.jpg) has its own credit and rights. The [Wikidata record](https://www.wikidata.org/wiki/Q345318) identifies the saint. None of these URLs is used as the local identity.

Open **Name authority** on a saint’s profile to see available English and Serbian forms, the Wikidata item and any linked Library of Congress name authority. Search accepts Cyrillic, Serbian Latin, a Wikidata ID such as `Q2639285`, or an LC name control number such as `nb2007003973`. The reference links are optional. The reader searches locally once the relevant files have loaded.

When a saint has a reviewed match in the Corall Family Archive, **Family tree** on the day and saint profile opens that person's recorded branch on www.joecorall.com. Maintain the calendar ID and corresponding archive slug in `data/saints/family.json`. After building `cloudflare.zip`, refresh the reciprocal links with `make -C joecorall.com/family calendar` in a checkout containing the archive.

Run `make authorities` after importing new dates to generate `authorities.csv` locally. Filter by `status=review`, a nonempty `candidate_ids` field, or differing cited years. The [cataloguing guide](data/README.md#authority-review) describes how to investigate a match and retain existing links.

Run `make authority-data` once to download the optional public indexes, then `make authority-search` to compare the local records offline. This writes one row per URI in `authority-search.csv`. See the [review guide](data/README.md#authority-review) for coverage and limitations.

### Reading the Bible

Choose **Bible** in the top bar to open the standalone reader at `/bible/`. **Open in Bible** beside a daily reading opens the appointed verses, including any gaps or chapter changes. **Calendar** takes you back to the selected day.

Browse the Old and New Testaments in the book list, or select the current chapter above the text to choose a book, chapter and optional verse range. Use the left and right arrows for adjacent chapters. Press `/` to search by reference. The calendar’s own search also shows Bible results followed by expandable calendar matches.

**Aa** changes the font, reading size and line spacing across the calendar, standalone lives and Bible. Literata is the default and Inter is the sans-serif option. The Bible also offers paper, white and night themes and a choice between paragraphs and one verse per line.

Use the bookmark to save a passage or the link icon to copy its address. The reader remembers the last passage and translation. Bookmarks and preferences stay in this browser when local storage is available.

| Enter | Result |
|---|---|
| `Luke 18` | The complete chapter |
| `Colossians 1:12-18; Luke 18:18-27` | Two passages in the order entered |
| `John 3:16,18; 4:1-3` | Selected verses with the same book understood after the semicolon |
| `1 Corinthians 12:31–13:3` | A passage spanning chapters |

When a selection includes both Testaments, the translation selector applies to the New Testament. The Old Testament uses the English Septuagint and its numbering. Each passage names its edition. The reader flags unavailable verses. See the [data guide](data/README.md) for source and edition information.

`make test` also runs the reference parser tests when Node.js is installed. Run them directly with `node --test bible.test.js`.

### Books and prayer rules

Each profile selects a `PrayerRule` from [the book catalogue](data/books.json). The calendar computes the liturgical occasion, and the selected rule maps that occasion to a book and section. For example, `serbian-home` uses `#book/tikhon/morning` on ordinary mornings. Both Bright Week selections use `#book/horologion/paschal-hours`. The **Library** lists book sections and marks which ones apply to the selected day. Prayer texts are available only through the Library or a direct link. The Book of Hours contains only the Paschal Hours in this edition.

To add another rule, give it its own key and map each occasion to an existing section or a new one. A new edition declares its source, language, rights and coverage. A section can point to a JSON array of prayer paragraphs or to a named part in a collection. Profiles can share the same book without duplicating its text. This covers the home prayer selection. The service indexes, Scripture editions and Julian calendar rules remain separate.

### Daily diocesan import

The Eastern America profile supplements the monthly calendar with dated commemorations and Scripture references from the [daily calendar](https://www.easterndiocese.org/daily1). These appear alongside the shared books and under **Sources**. The daily citations retain their own service labels. A different Gospel here does not replace the Serbian Sunday table or a dated parish appointment. The monthly calendar supplies the fasting rule. A dated daily notice can specify total abstinence on a strict day or add caviar on a wine and oil day. Sources shows the original notice, including any monastic qualification. If an imported date is missing, the app keeps the existing sources and makes no claim of daily diocesan coverage.

Run `make daily-cached` to recover missing dates from saved HTML after a parser fix. It skips absent and empty responses, makes no network requests and leaves previously imported days untouched. Use `make daily` to resume at the next missing date.

`make daily` resumes the import from December 1, 2026 through December 31, 2027, inclusive. This optional command uses `flock` to prevent concurrent imports in the same checkout. A first run takes at least eight hours. Run it from one checkout only, separate from other diocesan downloads. It skips dates already in `data/calendar/eastern-america/daily/YYYY-MM.json`, checks the [published crawl policy](https://www.easterndiocese.org/robots.txt), and stops for review if that policy changes. It fetches a single day per request with at least 75 seconds between requests, respects Retry-After, backs off on temporary errors and stops on repeated failures. The local `.oc-cache/` contains the pacing checkpoint and raw responses. Keep it between runs. The importer saves each successful date atomically and stops on an unexpected response. After a completed import, the target runs `make ship`. Ordinary builds use the saved snapshot offline.

Monthly and daily imports share a lock and pacing checkpoint. The importer reads the diocesan page only. [Holy Trinity’s crawler policy](https://www.holytrinityorthodox.com/robots.txt) disallows its calendar paths. Holy Trinity’s [webmaster instructions](https://www.holytrinityorthodox.com/htc/orthodox-calendar/for-webmasters/) describe live integration. Its [calendar credits](https://holytrinityorthodox.com/htc/orthodox-calendar/about-calendar/) identify multiple sources and a publisher’s permission for particular material. The project has no documented grant to harvest or republish those pages or their images. The importer saves citation identifiers without following the links. The embedded texts and images come from separately credited editions. Keep linked-page collection off unless the site permits automated access and the project can document redistribution rights separately for each text and image. A missing policy or a robots rule alone is insufficient.

## What is local and what is projected

This is an independent aid without ecclesiastical endorsement. The [Serbian Church’s Episcopal Council](https://serborth.org/episcopalcouncil) identifies the four North American dioceses. Only Eastern America has a complete monthly calendar source in this build.

* The [Eastern America monthly pages](https://www.easterndiocese.org/calendar/2026/12/) supply headline commemorations and fasting labels. A plain “Fast” appears as Strict. A blank entry stays blank. Future pages may be generated and may change. Their availability is no guarantee of final episcopal directions.
* Canada, New Gracanica–Midwestern America and Western America use shared data plus separately sourced notices. The initial notices are [Diocesan Day in Milton](https://istocnik.ca/en/announcement-diocesan-day-2026), [St. Mardarije Day](https://newgracanica.org/news/annual-st-mardarije-day-procession-celebration/) and [the opening of St. Sebastian Days in Jackson](https://westsrbdio.org/st-sebastian-days-in-jackson-ca/). A local event never changes readings or fasting on its own. The shared Serbian option contains no local notices.
* [Crkveni kalendar](https://crkvenikalendar.rs/decembar-2026) is a Serbian reference, without assumed diocesan approval. For 2026 and 2027 the Sunday tables in `data/calendar/sundays/YYYY.txt` record the published tones, Matins and Apostle/Gospel pairs, including double appointments. The references use English names and normalized verse punctuation. The ambiguous second Hebrews citation on May 24, 2026 is interpreted as Hebrews 7:26–8:2. The Serbian daily list supplies other profile fasting labels in those years.
* [Orthocal](https://orthocal.info/api/docs/) supplies Slavic Julian weekday and other service readings, notes, additional saints and weekday tones. From 2028 the site flags projections using its computed reading schedules. Orthocal fasting information appears only in Sources. Profiles without a local monthly calendar use the shared Serbian table when available, then the Eastern America monthly calendar as a labeled reference. Without either reference, the fasting display stays blank. No prior year's local decisions are repeated.
* Two anonymized parish appointments are included for testing and optional builds via `PARISH=example`. Only dates and Scripture references are retained. The normal site starts with Eastern America, without a separate parish choice. The audit CSV looks for each cited passage in all corresponding Orthocal appointments, retaining exact verse boundaries.

The generator calculates Julian fixed dates and the Julian Paschalion in Go. Offsets −70 through −1 select the Triodion. Day 0 through 56 covers Pascha through All Saints. The feast planner calculates major fixed and movable dates through 2100, including changes to the Julian offset and coincidences. It cannot predict future transfers, feast rank decisions, appointments or local fasting permissions. The full daily schedule ends at the last year of the export.

## Prayer and reading editions

* [Orthocal’s commemorations](https://github.com/brianglass/orthocal-python/blob/312e9277494533ef8f41059e79fbf8e1e41eb4cf/fixtures/commemorations.json) supply 893 accounts from John Brady’s Abbamoses.com. The reader shows each account on its source date and collects related accounts on the saint’s profile. Modern commemorations marked as civil keep their Gregorian dates. Six Greek entries are labeled separately from the Slavic calendar.
* St. Nikolai Velimirović, [The Prologue from Ochrid](https://github.com/ochrid-com/prologue-from-ochrid/tree/434951d54edff65b7b393b3297a634b316d48cab), English translation by Marcian Sakarya, [Ochrid](https://ochrid.com/download). This translation and its adapted presentation are distributed under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). The original snapshot is unchanged. The UI normalizes headings and formatting. The Julian May 29 entry for John of Ustiug has only a heading, so a labeled editorial note uses facts from the [OCA life](https://www.oca.org/saints/lives/0201/05/29/101562-repose-of-the-blessed-john-of-ustiug-the-fool-for-christ). The book has its own commemorations and does not cover every name in every source.
* [Morning Prayers](https://app.ochrid.com/prayers/morning-prayers) and [Before Sleep](https://app.ochrid.com/prayers/before-sleep) follow the public-domain St. Tikhon prayer text identified by [Ochrid](https://ochrid.com/about). Paragraphs and headings are reformatted. This is a Slavic home rule with editorial seasonal adaptations, not a mandatory Serbian rule. Bright Week uses an independent English rendering of the traditional [Church Slavonic Paschal Hours](https://slovesitsa.org/chasy/paskha) for home prayer. From Thomas Sunday through the morning of the leave-taking, the Paschal troparion and hymn to the Mother of God replace the usual texts. The opening invocation to the Holy Spirit resumes on Pentecost evening. The instruction to make prostrations is omitted on Sundays and during the Pentecostarion in this reader. Follow the guidance of your priest.
* Scripture uses four public-domain eBible editions. See [text sources and image credits](data/README.md) and the [icon catalogue](data/icons.json). The Orthodox Study Bible translation and commentary are excluded. For composite appointments, `data/bible/parallels.json` selects biblical passages for study. These are labeled separately from the liturgical text. The build fails if a citation has no readable text or a planner entry lacks a credited image.
* The service index comes from All Saints’ [Menaion](https://st-sergius.org/services4.html), [Triodion](https://st-sergius.org/services6.html), [Pentecostarion](https://st-sergius.org/services5.html) and [Octoechos](https://st-sergius.org/services2.html). The Orthocal, Literata and Inter licenses are embedded in About. Source files retain provenance URLs for maintainers.

## Adding years and updating snapshots

Once the inputs have been imported or restored, builds are offline. The following refresh commands use the network. Review replacement files before publishing.

| Command | Replaces |
|---|---|
| make refresh YEAR=2027 | Eastern America headline and fasting snapshot |
| make references YEAR=2027 | Orthocal and Serbian calendar data, leaving the reviewed Sunday table intact |
| make forecast YEAR=2036 | Orthocal projection for a year without a Serbian Sunday table |
| make bible | Refresh all four public-domain Scripture snapshots from eBible |
| make prayers | Morning and evening prayer paragraphs |
| make services | Service title indexes |
| make prologue | Pinned and checksum-verified Prologue from Ochrid |
| make stories | Orthocal’s fixed and civil commemorations with full narratives |
| make lives | Rostov date and entry index |

For another projected year, fetch the forecast, optionally add the diocese snapshot with make refresh, then run make build THROUGH=2036. If an additional reading needs a different edition or parallel, update supplement.go or `data/bible/parallels.json` and rerun make ship. To promote a forecast to a referenced year, use make references and transcribe that year’s complete Sunday table. A partial annual source fails validation. Keep the HTML below 25 MiB by adjusting YEAR and THROUGH.

Add sourced observances in `data/calendar/profiles.json` under Events keyed by ISO date. The Ordo map accepts dated decisions with Source, Note, Mode and Readings arrays of Epistle/Gospel pairs. Modes are add, replace or transfer. A transfer needs From in the same year and matching source readings. The original rows remain available for comparison. This implements limited reading precedence. It does not resolve the entire Typikon.
