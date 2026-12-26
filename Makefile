.DEFAULT_GOAL := help
YEAR ?= $(if $(DATE),$(firstword $(subst -, ,$(DATE))),2026)
THROUGH ?= $(if $(filter 2026,$(YEAR)),2035,$(YEAR))
DIOCESE ?= eastern-america
PARISH ?=
PORT ?= 8080
RUN = go run -buildvcs=false . -year $(YEAR) -diocese $(DIOCESE) -parish "$(PARISH)"
.PHONY: authorities daily daily-cached feasts forecast prayers audit help build preview inspect test ship day refresh references lives stories services bible clean
help:
	@echo 'make setup      Recover missing inputs for 2026–2035 (may use the network)'
	@echo 'make snapshot   Save imported files separately in calendar-data.tar.gz'
	@echo 'make restore    Restore a trusted calendar-data.tar.gz in this checkout'
	@echo 'make daily      Resume the Eastern America daily import, then test and rebuild'
	@echo 'make daily-cached  Import missing dates from saved daily pages offline'
	@echo 'make preview    Build and serve the exact upload at http://127.0.0.1:$(PORT)'
	@echo 'make ship       Test, package and inspect cloudflare.zip'
	@echo 'make worker-check   Build and check the Cloudflare Worker upload without publishing'
	@echo 'make deploy         Test, rebuild and publish to late-cell-a78e (also make worker-deploy)'
	@echo 'make inspect    Show current ZIP contents and check against dist'
	@echo 'make day DATE=2026-12-13    Inspect sources and readings'
	@echo 'make authorities  Review source names, matches and unresolved entries offline'
	@echo 'make authority-data    Download missing Wikidata and LC indexes (network, about 2.3 GB on disk)'
	@echo 'make authority-search  Compare all records with cached authority indexes offline'
	@echo 'make audit      Compare parish, diocesan, Serbian and Orthocal entries in CSV'
	@echo 'make build      Offline build to dist/ and cloudflare.zip'
	@echo 'make test       Run the Go tests'
	@echo 'make refresh    Download the diocesan calendar (changes snapshot)'
	@echo 'make feasts YEAR=2040       Compute fixed and movable dates offline'
	@echo 'make forecast YEAR=2036     Fetch a projected reading schedule'
	@echo 'make references / services / lives / stories / bible    Refresh individual reference files'
build:
	$(RUN) -through $(THROUGH)
preview: build
	go run -buildvcs=false . -serve 127.0.0.1:$(PORT)
inspect:
	go run -buildvcs=false . -inspect
# Limit discovery to the calendar packages when joecorall.com is checked out here.
test:
	go test -buildvcs=false -count=1 . ./cmd/... ./internal/...
	@if command -v node >/dev/null; then node --test bible.test.js fasting.test.js; fi
.PHONY: verify worker-check worker-deploy deploy
verify: build
	@go run -buildvcs=false . -inspect
ship: test verify
	@echo 'Upload cloudflare.zip to Cloudflare Pages.'

# Only the verified public tree and Worker configuration enter the container.
deploy: worker-deploy
worker-check: verify
worker-deploy: test verify
worker-check worker-deploy: SHELL := /bin/bash
worker-check worker-deploy:
	@set -e; \
	auth=(); flags=(--dry-run --outdir=/tmp/check); \
	if [[ "$@" == worker-deploy ]]; then \
		if [[ -z "$$CLOUDFLARE_API_TOKEN" ]]; then \
			read -rsp 'Cloudflare API token: ' CLOUDFLARE_API_TOKEN || true; echo; \
		fi; \
		: "$${CLOUDFLARE_API_TOKEN:?Missing Cloudflare API token}"; \
		export CLOUDFLARE_API_TOKEN; \
		auth=(-e CLOUDFLARE_ACCOUNT_ID=6f003188e2b65eb00e9948019df69b25 -e CLOUDFLARE_API_TOKEN); \
		flags=(); \
	fi; \
	id=$$(docker create -w /site -e WRANGLER_SEND_METRICS=false "$${auth[@]}" node:22-bookworm-slim npx --yes wrangler@4.176.2 deploy "$${flags[@]}"); \
	trap 'docker rm -f "$$id" >/dev/null' EXIT; \
	docker cp wrangler.jsonc "$$id:/site/wrangler.jsonc"; \
	docker cp dist "$$id:/site/dist"; \
	docker start -a "$$id"; \
	test "$$(docker inspect -f '{{.State.ExitCode}}' "$$id")" = 0

day:
	@test -n "$(DATE)" || (echo 'Set DATE=YYYY-MM-DD'; exit 1)
	@$(RUN) -date "$(DATE)"
refresh:
	@mkdir -p .oc-cache
	flock -n -E 73 .oc-cache/lock $(RUN) -refresh
references:
	$(RUN) -import sources
stories:
	$(RUN) -import stories
lives:
	$(RUN) -import lives
services:
	$(RUN) -import services
bible:
	$(RUN) -import bible
clean:
	rm -f dist/manifest.webmanifest dist/sw.js dist/app/favicon.svg dist/app/icon-192.png dist/app/icon-512.png
	rm -f dist/bible/index.html dist/bible/reader.js dist/bible/reader.css dist/type.js dist/type.css dist/fonts/*.woff2 dist/fonts/*-OFL.txt
	rm -f dist/bible.js dist/index.html dist/serif.woff2 dist/catalog.json dist/links.json dist/reader.json cloudflare.zip
	rm -f dist/months/????-??.json dist/bible/*.json dist/icons/*.webp dist/saints/??.json dist/days/??-??/index.html
authorities:
	@$(RUN) -through $(THROUGH) -authorities > authorities.csv.tmp
	@mv authorities.csv.tmp authorities.csv
	@echo 'Wrote authorities.csv'
audit:
	@$(RUN) -audit > comparison-$(YEAR).csv
	@echo 'Wrote comparison-$(YEAR).csv'
forecast:
	$(RUN) -import forecast
prayers:
	$(RUN) -import prayers
feasts:
	@$(RUN) -feasts
daily-cached:
	@mkdir -p .oc-cache
	@flock -n -E 73 .oc-cache/lock go run -buildvcs=false ./cmd/daily -cached-only
daily:
	@mkdir -p .oc-cache
	@flock -n -E 73 .oc-cache/lock go run -buildvcs=false ./cmd/daily
	@$(MAKE) ship

# A first import is explicit and serial. Never start a network job from test or ship.
.PHONY: setup prologue snapshot restore
TEXTS = data/saints/orthocal.json data/saints/prologue.json data/saints/rostov.json data/services.json data/prayers.json
YEARS = 2026 2027 2028 2029 2030 2031 2032 2033 2034 2035
setup:
	@set -e; \
	test -s data/saints/prologue.json || $(MAKE) prologue; \
	test -s data/saints/orthocal.json || $(MAKE) stories; \
	test -s data/saints/rostov.json || $(MAKE) lives; \
	test -s data/services.json || $(MAKE) services; \
	test -s data/prayers.json || $(MAKE) prayers; \
	$(RUN) -import missing-bibles; \
	for y in $(YEARS); do \
		if ! test -s data/calendar/readings/$$y.json; then \
			if test -f data/calendar/sundays/$$y.txt; then $(MAKE) references YEAR=$$y; \
			else $(MAKE) forecast YEAR=$$y; fi; \
		fi; \
	done; \
	for y in $(YEARS); do \
		test -s data/calendar/eastern-america/$$y.json || $(MAKE) refresh YEAR=$$y DIOCESE=eastern-america; \
	done
prologue:
	@mkdir -p .oc-cache
	curl -fsSL https://raw.githubusercontent.com/ochrid-com/prologue-from-ochrid/434951d54edff65b7b393b3297a634b316d48cab/prologue.json -o .oc-cache/prologue.json
	@echo '7177e19f3acce1c475fc1c64fba5616a32e127d82a5ffd623269a1a742fdb569  .oc-cache/prologue.json' | sha256sum -c -
	@mkdir -p data/saints
	@mv .oc-cache/prologue.json data/saints/prologue.json
snapshot:
	@mkdir -p .oc-cache
	@tar -czf .oc-cache/data.tar.gz $(TEXTS) data/bible/*/*.jsonl \
		data/calendar/readings/????.json data/calendar/eastern-america/????.json \
		$(wildcard data/calendar/eastern-america/daily/????-??.json)
	@mv .oc-cache/data.tar.gz calendar-data.tar.gz
restore:
	@set -e; \
	if tar -tzf calendar-data.tar.gz | grep -qx 'data/eng-web.json'; then \
		legacy=$$(mktemp -d); trap 'rm -rf "$$legacy"' EXIT; \
		tar -xzf calendar-data.tar.gz -C "$$legacy"; \
		$(RUN) -import legacy "$$legacy"; \
	else \
		tar -xzf calendar-data.tar.gz; \
	fi

# Public authority files are separate from both the calendar and the site.
AUTHORITY_CACHE ?= .oc-cache/authority
AUTHORITY_TOOL = go run -buildvcs=false ./cmd/authority-search -cache "$(AUTHORITY_CACHE)"
.PHONY: authority-data authority-search
authority-data:
	$(AUTHORITY_TOOL) -fetch
	@if ! test -s "$(AUTHORITY_CACHE)/names.csv"; then \
		set -e; cd "$(AUTHORITY_CACHE)"; \
		curl -fLsS -C - -A 'OrthodoxCalendar/1.0 (https://github.com/joecorall/oc)' \
			https://id.loc.gov/download/authorities/names.skosrdf.jsonld.gz -o names.gz; \
	fi
	@if ! test -s "$(AUTHORITY_CACHE)/names.csv"; then \
		$(AUTHORITY_TOOL) -index-lc < "$(AUTHORITY_CACHE)/names.gz" > "$(AUTHORITY_CACHE)/names.csv.tmp" && \
		mv "$(AUTHORITY_CACHE)/names.csv.tmp" "$(AUTHORITY_CACHE)/names.csv"; \
	fi
authority-search: authorities
	@$(AUTHORITY_TOOL) < authorities.csv > authority-search.csv.tmp
	@mv authority-search.csv.tmp authority-search.csv
	@echo 'Wrote authority-search.csv'
