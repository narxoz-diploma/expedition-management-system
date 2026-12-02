// Package migrations хранит схему базы. Файлы встраиваются в бинарник, чтобы
// образ запускался без папки рядом.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
