module github.com/kiran-mondal/zen-drift

go 1.23

require github.com/lib/pq v1.10.9

// lib/pq is vendored so the binary builds with no module proxy and no network.
// To use the public proxy instead, delete this line and third_party/, then run
// `go mod tidy`.
replace github.com/lib/pq => ./third_party/libpq
