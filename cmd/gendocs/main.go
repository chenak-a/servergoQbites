// Command gendocs regenerates docs/reference.md and docs/openapi.yaml from the
// GraphQL schema. Run it from the module root after editing
// graph/schema.graphqls or docs/openapi.base.yaml:
//
//	go run ./cmd/gendocs
package main

import (
	"log"

	"github.com/chenak/hackernews/apidocs"
)

func main() {
	if err := apidocs.WriteAll("."); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s and %s", apidocs.ReferencePath, apidocs.OpenAPIPath)
}
