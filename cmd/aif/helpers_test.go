package main

import (
	"crypto/sha256"
	"fmt"
	"os"

	"ai-factory/internal/documents"
	"ai-factory/internal/workflow"

	"gopkg.in/yaml.v3"
)

type Doc = workflow.Record

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func write(p string, s []byte) { check(documents.Write(p, s)) }
func read(p string) []byte     { b, e := os.ReadFile(p); check(e); return b }
func exists(p string) bool     { _, e := os.Stat(p); return e == nil }
func hash(b []byte) string     { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func yamlBytes(v any) []byte   { b, e := yaml.Marshal(v); check(e); return b }
