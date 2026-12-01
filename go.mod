module github.com/ormy-go/mysql

go 1.25.0

require (
	github.com/go-sql-driver/mysql v1.11.0
	github.com/ormy-go/ormy v0.0.0-00010101000000-000000000000
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/text v0.20.0 // indirect
)

// shortcut: ormy has no tagged release yet, so this zero pseudo-version only resolves through the
// replace below (local sibling checkout, also used by CI). Pin the first ormy tag before releasing this driver.
replace github.com/ormy-go/ormy => ../ormy
