//go:build !codeeval

package main

// The production (and every other build-tag combination, `gate` included) composition of the
// code-model bake-off override lever (gates/code-eval/CONTRACT.md §0): no route, no symbol. Pairs
// with codeeval_models.go's //go:build codeeval implementation — only one of the two files is ever
// compiled, chosen by the tag.

import "net/http"

func registerCodeEvalRoutes(mux *http.ServeMux, s *server) {}
