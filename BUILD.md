# Build the single ZIP

Use Go 1.26.12 and run `go run package.go` from this checkout. It verifies the exact archive digest before writing `Pocket-Bookcases-4.0.0-alpha.1.zip`. GitHub’s automatic source archive has a different layout and digest. The README is part of the approved package.

This preview only works in the [prepared DSE 0.39 offline test profile](https://github.com/mat148/DSE/blob/v0.39.0-alpha.1/docs/PLAYTEST-039.md). Keep the ZIP intact. No separate Dredmor mod is required. Do not migrate existing characters or enable this build for normal Steam play.
