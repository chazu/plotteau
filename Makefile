# The upstream sources of the dataset, at the commits that data/plotto.json
# was built from.
XML_REPO   := https://github.com/eykd/plottoxml
XML_COMMIT := 8d61efd23e09ca68db69b6f1a2b90c0f0e48a24d
TXT_REPO   := https://github.com/garykac/plotto
TXT_COMMIT := 207d24344198107b13f4886aaab07c4af8babd9f
CACHE      := .cache

.PHONY: build run test data clean

build:
	go build -o plotteau ./cmd/plotteau

run:
	go run ./cmd/plotteau

test:
	go vet ./...
	go test ./...

# Build data/plotto.json again from the upstream sources.
data: $(CACHE)/plottoxml $(CACHE)/plotto
	go run ./cmd/plotto-import \
		-xml $(CACHE)/plottoxml/plotto-original-corrected.xml -xml-commit $(XML_COMMIT) \
		-txt $(CACHE)/plotto/plotto.txt -txt-commit $(TXT_COMMIT) \
		-out data/plotto.json

$(CACHE)/plottoxml:
	git clone --quiet $(XML_REPO) $@
	git -C $@ checkout --quiet $(XML_COMMIT)

$(CACHE)/plotto:
	git clone --quiet $(TXT_REPO) $@
	git -C $@ checkout --quiet $(TXT_COMMIT)

clean:
	rm -rf plotteau $(CACHE)
