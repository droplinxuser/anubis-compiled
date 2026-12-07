// Package all is a meta-package that imports the store implementations the
// binary links.
//
// uss: only the in-memory store.  The bbolt, S3 and Valkey backends stay in
// the tree (their own tests import them) but are not linked: the gate keeps
// its state in memory (data/botPolicies.yaml, store.backend: memory).
package all

import (
	_ "github.com/TecharoHQ/anubis/lib/store/memory"
)
