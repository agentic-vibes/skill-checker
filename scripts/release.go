// Command release cross-compiles local archives. It never publishes.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/agentic-vibes/skill-checker/internal/model"
)

var output = flag.String("out", "dist", "artifact directory")
var native = flag.Bool("native", false, "only build for this host")

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func read(p string) []byte { b, e := os.ReadFile(p); must(e); return b }

func write(p string, b []byte) { must(os.WriteFile(*output+"/"+p, b, 0644)) }

func pack(exe string, data []byte) []byte {
	var buf bytes.Buffer
	license := append(read("LICENSE"), read("THIRD_PARTY_NOTICES")...)
	if strings.HasSuffix(exe, ".exe") {
		z := zip.NewWriter(&buf)
		for i, p := range []string{exe, "LICENSE"} {
			w, e := z.Create(p)
			must(e)
			_, e = w.Write([][]byte{data, license}[i])
			must(e)
		}
		must(z.Close())
	} else {
		gz := gzip.NewWriter(&buf)
		t := tar.NewWriter(gz)
		for i, p := range []string{exe, "LICENSE"} {
			b := [][]byte{data, license}[i]
			must(t.WriteHeader(&tar.Header{Name: p, Size: int64(len(b)), Mode: []int64{0755, 0644}[i]}))
			_, e := t.Write(b)
			must(e)
		}
		must(t.Close())
		must(gz.Close())
	}
	return buf.Bytes()
}

func main() {
	flag.Parse()
	must(os.MkdirAll(*output, 0755))
	tmp, e := os.MkdirTemp("", "release-")
	must(e)
	defer os.RemoveAll(tmp)
	var sums strings.Builder
	hashes := map[string]string{}
	for _, platform := range []string{"darwin", "linux", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			if *native && (runtime.GOOS != platform || runtime.GOARCH != arch) {
				continue
			}
			exe, ext := "skill-checker", "tar.gz"
			if platform == "windows" {
				exe += ".exe"
				ext = "zip"
			}
			name := fmt.Sprintf("skill-checker_v%s_%s_%s.%s", model.Version, platform, arch, ext)
			cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=", "-o", tmp+"/"+exe, "./cmd/skill-checker")
			cmd.Env = append(os.Environ(), "GOOS="+platform, "GOARCH="+arch, "CGO_ENABLED=0")
			cmd.Stderr = os.Stderr
			must(cmd.Run())
			data := pack(exe, read(tmp+"/"+exe))
			write(name, data)
			hash := sha256.Sum256(data)
			fmt.Fprintf(&sums, "%x  %s\n", hash, name)
			hashes[platform+"_"+arch] = fmt.Sprintf("%x", hash)
			fmt.Println(name)
		}
	}
	if !*native {
		writePackages(hashes)
	}
	write("SHA256SUMS", []byte(sums.String()))
}
