package modot

// Upstream Node.js tests, placed JIT (gitignored). Not a submodule.
// modot.lock.json pins nodejs/node at v24.11.0; this matches the
// process.versions.node major used by script run.
inputs: node: {
	from: "github:nodejs/node"
}

file: codebase: {
	"testdata/node/common": {
		type:   "place"
		source: "node:test/common"
	}
	"testdata/node/parallel": {
		type:   "place"
		source: "node:test/parallel"
	}
}
