// Build the exact archive checked by the DSE 0.39.0-alpha.1 preview.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"sort"
	"time"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func archive(files map[string][]byte) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		f := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)}
		f.SetMode(0644)
		w, e := z.CreateHeader(f)
		must(e)
		_, e = w.Write(files[name])
		must(e)
	}
	must(z.Close())
	return b.Bytes()
}
func main() {
	files := map[string][]byte{}
	for _, name := range []string{"README.md", "dse.json", "main.lua", "content/items/dse_bookcase.png", "content/mod/itemDB.xml", "content/mod/craftDB.xml"} {
		data, err := os.ReadFile(name)
		must(err)
		files[name] = data
	}
	b := archive(files)
	sum := fmt.Sprintf("%x", sha256.Sum256(b))
	if sum != "f4778f4ffc97f799d595162ef2e19c6be787af206c30cae0c4d9bbf251e3bfcd" {
		panic("archive differs from the approved preview build")
	}
	const name = "Pocket-Bookcases-4.0.0-alpha.1.zip"
	must(os.WriteFile(name, b, 0644))
	fmt.Println(sum, name)
}
