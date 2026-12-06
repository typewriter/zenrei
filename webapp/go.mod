module github.com/typewriter/zenrei/webapp

go 1.27

replace github.com/aaaton/golem => ./golem/

require (
	github.com/aaaton/golem v0.0.0-20191129093449-a9f1a1b6b185
	github.com/klauspost/compress v1.20.5
	github.com/mattn/go-sqlite3 v2.0.3+incompatible
)
