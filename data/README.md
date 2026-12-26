# Scripture and image sources

Git includes the snapshots used by the [offline build](../README.md#first-build). The raw import cache and generated website stay local.

## Storage layout

Paths below are relative to `data/`. The Go build joins the source records to create the smaller browser files in `dist/`. Edit the source records and rebuild with `make ship`.

| Record | File |
|---|---|
| Bible verses in numeric order | `bible/<edition>/<book>.jsonl` |
| Edition rights and source fingerprints | [bible/editions.json](bible/editions.json) |
| Composite reading references | [bible/parallels.json](bible/parallels.json) |
| Saint identities and external IDs | [saints/people.json](saints/people.json) |
| Source headings and retired IDs | [saints/links.json](saints/links.json) and [saints/redirects.json](saints/redirects.json) |
| Subjects of linked lives and local accounts | [saints/life-subjects.json](saints/life-subjects.json) and [saints/biographies.json](saints/biographies.json) |
| Orthocal narratives and observance dates | [saints/orthocal.json](saints/orthocal.json) |
| Fixed Julian lives and daily texts | [saints/prologue.json](saints/prologue.json), kept intact to preserve its source checksum |
| Shared readings by civil year and Serbian Sunday tables | `calendar/readings/YYYY.json` and `calendar/sundays/YYYY.txt` |
| Diocese and parish configuration | [calendar/profiles.json](calendar/profiles.json) |
| Diocesan headlines and fasts | `calendar/eastern-america/YYYY.json` |
| Daily diocesan commemorations and reading citations | `calendar/eastern-america/daily/YYYY-MM.json` |

## Scripture

The reader uses these public-domain editions from [eBible.org](https://ebible.org/Scriptures/copyright.php). These are reading aids for home use. No official Serbian liturgical approval is implied.

| Text | Edition | Source archive |
|---|---|---|
| Old Testament in English | [LXX2012](https://ebible.org/Bible/details.php?id=eng-lxx2012), an update of Brenton’s English Septuagint | [eng-lxx2012](https://ebible.org/Scriptures/eng-lxx2012_usfx.zip) |
| New Testament in English | [World English Bible Classic](https://ebible.org/eng-web/copyright.htm) | [eng-web](https://ebible.org/Scriptures/eng-web_usfx.zip) |
| New Testament in Serbian Cyrillic | [Daničić–Karadžić](https://ebible.org/details.php?id=srp1868), Vuk Karadžić’s New Testament | [srp1868](https://ebible.org/Scriptures/srp1868_usfx.zip) |
| New Testament in Greek | [1904 Patriarchal Greek New Testament](https://ebible.org/find/details.php?id=grcbyz), with 20 corrections from later editions as documented by eBible | [grcbyz](https://ebible.org/Scriptures/grcbyz_usfx.zip) |

World English Bible is a trademark of eBible.org. The reader preserves the translation's wording. The importer extracts verse text, normalizes whitespace and removes markup, cross-references and most notes. Luke 17:36, Acts 8:37 and Acts 15:34 appear only as textual notes in this English edition. The reader labels them accordingly. The Greek edition omits a separate Mark 7:16. The English and Greek editions place the Romans doxology at the end of chapter 14. Jeremiah 31:31–34 corresponds to 38:31–34 in LXX2012. The reader lists the verses used where the edition and calendar differ. Composite readings are biblical parallels for study.

Run `make bible` to refresh the book files for all four editions from USFX. Set `CACHE` to a directory containing the four downloaded archives renamed to their IDs with a `.zip` suffix for an offline import. Upstream releases can change. Review verse and licensing changes before publishing. The SHA-256 hashes of the extracted XML files used for this release are below.

```
c618c28c1523722027454ac1ef48b182d2aa5f7f1033003326d88a36435a851c  eng-lxx2012_usfx.xml
2901bddff8990b4f4d12b37cbbb5d79a5988f7fae390ed3bbc20b4c9ca2f4af7  eng-web_usfx.xml
bdb4ad0d3d2df096a20f28e4283e4d985587c5b1a7e2dd9dfcf79caa376fcbf0  grcbyz_usfx.xml
d7840b6f378a03eebdb1cc741664e5dc1ebf43461f869f3b1b0d045fde81a9b3  srp1868_usfx.xml
```

### Verse records and provenance

Each edition has its own directory under `bible/`. Each book uses its USFX code as its filename. In [bible/srp1868/LUK.jsonl](bible/srp1868/LUK.jsonl), the line with `"chapter":18,"verse":18` represents `srp1868.LUK.18.18`. Each JSON Lines record has a chapter number, verse number and text. The loader rejects duplicate and out-of-order coordinates. It preserves gaps, explicit empty strings and textual notes from the source.

[bible/editions.json](bible/editions.json) records the shared metadata. The translation ID joins that verse to its language, rights, publisher, source URL, rights notice and SHA-256 of the exact USFX XML. An import fails if the source fingerprint changes. Review the edition and update its fingerprint deliberately before refreshing. The table of hashes above describes the initial release.

`Scripture.Lookup` returns the text with its verse coordinates, edition, rights, provenance and textual note flag. Empty strings and absent coordinates are unavailable. The `Passage` type only holds ordered verse references and display metadata for the reader. Civil dates, readings, source links and translations are independent. Never assume a numerical match implies the same text across editions.

## Authority review

Run `make authorities` offline with the same `YEAR` and `THROUGH` as the site build. Each row of `authorities.csv` records a date, source heading and local subject. A joint commemoration produces one row per subject. Filter on the civil date, Julian date or `local_uri` to compare witnesses.

* `identified` means a reviewed Wikidata or LC match. `local` means an established local identity. `review` includes unresolved people, collective labels and observances. These rows are not a count of missing saints.
* `candidate_ids` points to same-day records that share name words. Check the full source line, office, place, era, companions and biography before recording a link. Never accept a first name, a score or a shared feast date alone. `differing_years` flags differing parenthetical years on single-subject lines. The year may describe a transfer, a death or another event.
* `source_line_citations` lists all references on that line. `assigned_citations` lists the subset attributed to this subject. For multiple subjects, compare the linked name in the already saved diocesan HTML against the IDs for the whole line. In `LifeSubjects`, record only the supported IDs under the exact file path. Leave ambiguous names unassigned. This records a citation and confers no rights to copy the page or its art.

Edit `saints/people.json` after review. Keep the local key, supply the preferred `Name` and remove `Entry` when a person has been established. Preserve the unmodified source headings in `saints/links.json` with date scope where necessary. Reserve `Aliases` for unambiguous alternative names. For a confirmed duplicate, update all subject and heading links to the surviving key and put the retired key in `saints/redirects.json`. Redirects must point directly to an active record. Leave the biography and media keys unchanged.

For Wikidata matches, check distinguishing facts such as office, location and chronology against the calendar witnesses. Store the QID in `Wikidata` and the revision number in `Revision`. English and Serbian labels in `Forms` support display and discovery. [Wikidata structured data](https://www.wikidata.org/wiki/Wikidata:Licensing) is available under CC0.

For Library of Congress matches, store the LC Name Authority File identifier in `LCCN` and the checked preferred heading in `LCHeading`. An LC match can stand on its own. [Wikidata P244](https://www.wikidata.org/wiki/Property:P244) can suggest a cross-reference. Check the heading and dates in the [LC Linked Data Service](https://www.loc.gov/apis/additional-apis/linked-data-service/) before adding it. The report distinguishes a checked heading from a reference supplied only by Wikidata. A checked heading records the scope of our comparison. The Library of Congress does not endorse this project.

### Resuming research

1. `make authority-data` downloads the missing [Wikidata query results](https://www.wikidata.org/wiki/Wikidata:Data_access) and [LC SKOS names file](https://id.loc.gov/download/) into `.oc-cache/authority/`. The first run uses about 2.3 GB of disk space. The LC download resumes after interruption. Each completed query and the extracted LC index are reused. Use `AUTHORITY_CACHE=/path/to/cache` on both commands for a different snapshot.
2. `make authority-search` rebuilds the local review report and searches the saved indexes offline. It writes `authority-search.csv` with one row per local URI. Neither command changes the public calendar. No authority snapshot or report ships.
3. Compare the candidates against the headings and accounts in `authorities.csv`. The discovery search removes titles and punctuation and checks normalized names, including shared headings. Results can include namesakes, especially on lines about groups. The LC index takes the first preferred label and omits records without one. It filters single-word matches to saint and apostle headings. The Wikidata subset covers selected canonization statuses and people with feast-day statements. A missing candidate means the search found no matching label in that subset.
4. Save confirmed links in `saints/people.json`. Record unresolved comparisons in `saints/authority-reviews.json` under the local ID. Include the review date, evidence in `Note`, the Julian date in `Fixed` and the exact IDs ruled out in `Distinct` or still uncertain in `Held`. These decisions leave the original witnesses intact. New suggestions and other dates stay visible. For external decisions, `Wikidata` and `LC` can be `ambiguous`, `rejected` or `no match`. Include the candidate ID or the scope of the unsuccessful search in the note. Leave unsearched sources blank.
5. Run `make test` and regenerate the reports. `Kind` distinguishes people, collective commemorations, icons, feasts, observances, service instructions and unresolved entries. Rubrics are shown in the day’s sources.

The December 18, 2026 comparison used the September 28 LC SKOS file, SHA-256 `6480e4739da7e3aad09878d1a968c0a868f9ac015ce3a9b5fabc84efb2515edb`. The first preferred label was indexed for 12,312,261 records. Another 39,333 had no preferred label. The heading for [Stephen I of Hungary](https://id.loc.gov/authorities/names/n50081475) was checked directly in the LC service. The three Wikidata queries are in `cmd/authority-search/download.go`. Upstream data changes between imports.

## Saints, biographies and media

`saints/people.json` maps stable identifiers to display names, optional aliases and verified Wikidata IDs. `saints/links.json` associates the exact source wording with one or more identifiers. Use `MM-DD|heading` with a Julian date to disambiguate identical headings in the source. Keep the identifier when correcting a name. The importer never treats sharing a first name as proof of identity. Shared lives retain their original headings, and the biography remains stored once in the Prologue. Unmatched labels have deterministic source entry IDs until reviewed. Some describe groups, feasts or unidentified people. These IDs count entries, not distinct individuals.

Run `make stories` to refresh the [Orthocal fixtures](https://github.com/brianglass/orthocal-python/tree/312e9277494533ef8f41059e79fbf8e1e41eb4cf/fixtures) pinned in `orthocal.go`. For a local checkout use `CACHE=/path/to/orthocal-python/fixtures make stories`. The monthly API omits stories. The importer joins each nonempty DayCommemoration story to its Day, retains its tradition and civil date flag, and converts the HTML to plain paragraphs. The upstream occurrence ID supplies the permanent `#life/orthocal-<id>` link. Review changed titles in `saints/links.json` and check the totals in the publication test when updating the pin. [Orthocal credits John Brady’s Abbamoses.com](https://github.com/brianglass/orthocal-python/blob/312e9277494533ef8f41059e79fbf8e1e41eb4cf/orthocal/templates/about.html) for these lives and notes that it uses them by permission.

`saints/biographies.json` maps stable life IDs to their subjects, associated media IDs and optional external references. A Prologue record uses its Julian `Fixed` key and unmodified `Heading` to join to the licensed snapshot. Reordering the volume cannot change a link. To correct a heading in a new edition, update the locator and preserve the ID. Each record also receives the pinned daily Markdown source at build time. An editorial summary instead has its own `Text` and at least one reference. The separate `saints/rostov.json` is the Rostov index, maintained by `make lives`.

`icons.json` uses media IDs, independent of filenames and feast titles. Each image records its own source, credit and rights. `Subjects` connects it to any number of saint or commemoration IDs. A life inherits each non-planner image of its subjects once, in subject order. Use `Media` on the life for additional images, including relevant planner scenes. A saint can have an image even when there is no biography. The generator checks references and builds the reverse links. A URI combines the page URL with `#saint/<id>`, `#life/<id>` or `#media/<id>`. Keep these keys stable when changing source URLs, labels or files.

Each `calendar/eastern-america/daily/YYYY-MM.json` file is a civil-month snapshot of commemoration names and reading citations. Its file references describe what the calendar links to. They carry no claim of redistribution rights to the linked biographies, liturgical texts or translations. The brief editorial note for Eligius uses [biographical facts](https://www.vaticannews.va/en/saints/12/01/st--eligius--bishop-of--noyon.html). Wikidata links provide optional external identifiers. The site makes no Wikidata requests while loading.

## Feast images and portraits

[The catalogue](icons.json) records each title, source file page, credit and rights designation. Each file is a local WebP. Select the image in the reader to see its Wikimedia Commons source and any applicable Creative Commons license. Preserve the individual credits, source links and licenses when redistributing these files. For new images, check the file page for the subject and the terms for that particular reproduction. Record the exact license version in `Rights` and the attribution in `Credit`.

The family portraits use the same Commons reproductions as the Corall Family Archive. Other matches use the saint’s reviewed Wikidata identity or the named commemoration. For a source label that has no biography, keep its stable entry ID and name in `saints/people.json`. Set `Kind` to `icon` for a commemorated icon. One image can serve several dates, and a joint commemoration can link to multiple images. Leave uncertain identifications unillustrated. Builds use the checked-in files independently of the family archive and Wikimedia.

The [15th-century Novgorod icon of Barbara](https://commons.wikimedia.org/w/index.php?title=File:Varvara_icon.jpg&oldid=1266157056) uses the [Commons original](https://upload.wikimedia.org/wikipedia/commons/d/dc/Varvara_icon.jpg) with SHA-256 `b6b581498f9428457218f6965f2f0cdf9b90642683fd32f2288db63a0112ed1b`. The site uses a scaled WebP reproduction. These historical images include panel icons, frescoes and mosaics. The app embeds proportionally scaled WebP copies with no added artwork or cropping. For example, the [sixteenth-century Entrance](https://commons.wikimedia.org/wiki/File:Presentation_of_Virgin_Mary_%28icon%29.jpg) is displayed on November 21 Julian.

To add a feast, update the fixed or movable table in `projection.go` at the repository root, put a WebP copy in `data/icons/` and add its record to `data/icons.json` under a new stable ID with the exact planner name in `Feast`. Leave `Feast` unset for a standalone image. Run `make ship`. The selected diocese can supply different service instructions. This visual calendar follows the calculated commemoration date.

## Other material

The public-domain designations above apply to the specified texts and images. Keep the [Prologue translation credit and CC BY-SA 4.0 notice](PROLOGUE-LICENSE.txt), [Orthocal notice](ORTHOCAL-LICENSE.txt) and the font licenses below with redistribution of those materials. The [README](../README.md) documents the prayer adaptations, calendar references and other sources. The site also carries credits under **About & credits**.

## Fonts

The calendar and Bible serve upright variable WOFF2 subsets for Latin, Cyrillic and Greek from the same site. The export includes both SIL Open Font License notices.

* [Literata](https://fontsource.org/fonts/literata) from `@fontsource-variable/literata` 5.3.1 · [license](fonts/literata-OFL.txt)
* [Inter](https://fontsource.org/fonts/inter) from `@fontsource-variable/inter` 5.3.2 · [license](fonts/inter-OFL.txt)

## Prayer and calendar records

* [Ochrid](https://ochrid.com/about) identifies the prayers from St. Tikhon’s Prayer Book as public domain. The morning and evening texts are formatted for this reader. The Bright Week rule and seasonal hymns use independent English renderings of traditional prayers for home use. The [Church Slavonic hours](https://slovesitsa.org/chasy/paskha) provide a reference for the order and hymns. No modern sheet music or liturgical PDF is distributed.
* The [Prologue snapshot](https://github.com/ochrid-com/prologue-from-ochrid/tree/434951d54edff65b7b393b3297a634b316d48cab) retains its original license and attribution. Adaptations to the Prologue in the reader are also [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
* The calendar snapshots contain dates, names, short observance labels, service references and fasting information. See the [calendar sources](../README.md#what-is-local-and-what-is-projected). The service catalogue contains titles and URLs. The [Rostov index](https://azbyka.ru/otechnik/Dmitrij_Rostovskij/zhitija-svjatykh/) records date and entry numbers only.
