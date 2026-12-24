package printout_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dkpauzi/revioten/internal/printout"
)

// fakeBrowserEnv: bila diisi, program test berperan sebagai browser (TestMain).
const fakeBrowserEnv = "REVIOTEN_FAKE_BROWSER"

const fakePDF = "%PDF-1.4\nisi halaman\n%%EOF\n"

// fakeBrowser meniru perilaku browser headless yang pernah ditemui:
//   - stays: PDF sudah ditulis, tetapi prosesnya tidak keluar (Edge, E-163);
//   - exit1: PDF sudah ditulis, lalu keluar dengan kode 1 (Edge, E-163);
//   - slow: PDF ditulis dalam dua bagian dengan jeda;
//   - broken: keluar dengan kode 1 tanpa menulis PDF.
func fakeBrowser(mode string) {
	out, profile := "", ""
	for _, a := range os.Args[1:] {
		if v, ok := strings.CutPrefix(a, "--print-to-pdf="); ok {
			out = v
		}
		if v, ok := strings.CutPrefix(a, "--user-data-dir="); ok {
			profile = v
		}
	}
	// Browser sungguhan menahan berkas di foldernya selama masih hidup.
	_ = os.MkdirAll(profile, 0o700)
	lock, _ := os.Create(filepath.Join(profile, "lockfile"))
	defer lock.Close()
	switch mode {
	case "stays":
		_ = os.WriteFile(out, []byte(fakePDF), 0o600)
		time.Sleep(40 * time.Second)
	case "exit1":
		_ = os.WriteFile(out, []byte(fakePDF), 0o600)
		fmt.Fprintln(os.Stderr, "Failed to claim pipe name")
		os.Exit(1)
	case "slow":
		f, _ := os.Create(out)
		_, _ = f.WriteString(fakePDF[:12])
		time.Sleep(900 * time.Millisecond)
		_, _ = f.WriteString(fakePDF[12:])
		_ = f.Close()
	case "broken":
		fmt.Fprintln(os.Stderr, "tidak bisa membuka halaman")
		os.Exit(1)
	}
}

// TestPDFWaitsForTheFile: PDF selesai begitu berkasnya lengkap, bukan begitu
// browsernya keluar. Edge bisa tetap hidup lama sesudah menulis PDF, dan
// menunggunya membuat setiap cetakan gagal sesudah 60 detik (E-163).
func TestPDFWaitsForTheFile(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"stays", "exit1", "slow"} {
		t.Run(mode, func(t *testing.T) {
			temp := t.TempDir()
			for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
				t.Setenv(name, temp)
			}
			t.Setenv(fakeBrowserEnv, mode)
			start := time.Now()
			pdf, err := printout.PDF(t.Context(), self, []byte("<p>isi</p>"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(pdf, []byte(fakePDF)) {
				t.Errorf("isi PDF: %q", pdf)
			}
			if d := time.Since(start); d > 15*time.Second {
				t.Errorf("PDF baru selesai sesudah %s", d)
			}
			// Berkas sementara memuat isi dokumen, jadi tidak boleh tertinggal.
			if left, _ := os.ReadDir(temp); len(left) > 0 {
				t.Errorf("folder sementara tertinggal: %v", left)
			}
		})
	}
}

// TestPDFReportsFailure: browser yang keluar tanpa menulis PDF dilaporkan
// segera, beserta pesannya untuk log server.
func TestPDFReportsFailure(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeBrowserEnv, "broken")
	start := time.Now()
	_, err = printout.PDF(t.Context(), self, []byte("<p>isi</p>"))
	if err == nil || !strings.Contains(err.Error(), "tidak bisa membuka halaman") {
		t.Errorf("error: %v", err)
	}
	if d := time.Since(start); d > 15*time.Second {
		t.Errorf("kegagalan baru dilaporkan sesudah %s", d)
	}
}
