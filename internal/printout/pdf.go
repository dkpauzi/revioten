package printout

// PDF lewat browser headless (M6.3, hasil uji S5, ASUMSI E-108): HTML ditulis
// ke folder sementara, lalu Chromium atau Edge yang sudah terpasang mencetaknya
// dengan --print-to-pdf. Tidak ada mesin PDF tambahan yang diunduh. Bila tidak
// ada browser, PDF tidak tersedia dan Excel tetap bisa dipakai (opsi D).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// ErrNoBrowser berarti tidak ada browser untuk membuat PDF.
var ErrNoBrowser = errors.New("tidak ada Chromium, Chrome, atau Edge untuk membuat PDF")

// FindBrowser mencari browser: PDF_BROWSER bila diisi, lalu lokasi biasa.
func FindBrowser(configured string) (string, error) {
	if configured != "" {
		if _, err := os.Stat(configured); err != nil {
			return "", fmt.Errorf("PDF_BROWSER %s tidak ada: %w", configured, err)
		}
		return configured, nil
	}
	var candidates []string
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
			if base == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	} else {
		candidates = []string{"/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/bin/google-chrome", "/opt/pw-browsers/chromium",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "chrome", "msedge"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", ErrNoBrowser
}

// pdfTimeout adalah batas waktu browser menulis satu PDF.
const pdfTimeout = 60 * time.Second

// PDF mencetak HTML ke PDF dengan browser di lokasi browser.
//
// Yang ditunggu adalah berkas PDF yang lengkap, bukan browsernya keluar. Edge
// menulis PDF dalam beberapa detik, tetapi prosesnya bisa tetap hidup jauh
// sesudah itu, atau keluar dengan kode gagal walau PDF-nya sudah jadi (E-163).
// Sesudah berkasnya lengkap, browser dihentikan dan folder sementaranya dihapus.
func PDF(ctx context.Context, browser string, html []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "revioten-print-")
	if err != nil {
		return nil, err
	}
	defer removeDir(dir)
	in := filepath.Join(dir, "page.html")
	out := filepath.Join(dir, "page.pdf")
	if err := os.WriteFile(in, html, 0o600); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, pdfTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-extensions",
		"--no-pdf-header-footer", "--user-data-dir="+filepath.Join(dir, "profile"),
		"--print-to-pdf="+out, "file:///"+filepath.ToSlash(in))
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	// Saat ctx selesai (cancel di bawah, batas waktu, atau pengguna pergi),
	// browser dihentikan beserta proses anaknya. WaitDelay membatasi tunggu bila
	// masih ada proses yang memegang keluarannya.
	cmd.Cancel = func() error { return killTree(cmd.Process) }
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("menjalankan browser: %w", err)
	}
	var exitErr error // dibaca hanya sesudah exited ditutup
	exited := make(chan struct{})
	go func() {
		exitErr = cmd.Wait()
		close(exited)
	}()

	data, ok := waitPDF(ctx, out, exited, func() bool { return exitErr != nil })
	timedOut := ctx.Err()
	cancel()
	<-exited
	switch {
	case ok:
		return data, nil
	case timedOut != nil:
		return nil, fmt.Errorf("browser tidak menulis PDF dalam %s: %w (%s)", pdfTimeout, timedOut, truncateOutput(output.Bytes()))
	}
	return nil, fmt.Errorf("browser gagal membuat PDF: %w (%s)", exitErr, truncateOutput(output.Bytes()))
}

// waitPDF menunggu berkas PDF di path lengkap. ok false bila ctx selesai lebih
// dulu, atau bila browser keluar dengan kode gagal (failed) tanpa menulis PDF.
func waitPDF(ctx context.Context, path string, exited <-chan struct{}, failed func() bool) (data []byte, ok bool) {
	for {
		if data, ok := readPDF(path); ok {
			return data, true
		}
		select {
		case <-exited:
			if failed() {
				return readPDF(path) // bisa saja selesai tepat sebelum keluar
			}
			// Di Windows, proses yang dijalankan bisa keluar lebih dulu sementara
			// proses anaknya masih mencetak. Tetap tunggu berkasnya.
			exited = nil
		case <-ctx.Done():
			return nil, false
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// readPDF membaca berkas PDF yang sudah lengkap: PDF selalu diakhiri %%EOF,
// jadi berkas yang masih ditulis belum punya penanda itu di ujungnya.
func readPDF(path string) ([]byte, bool) {
	data, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return nil, false
	}
	return data, true
}

// killTree menghentikan browser beserta proses anaknya. Di Windows, mematikan
// proses induk saja bisa meninggalkan proses anaknya.
func killTree(p *os.Process) error {
	if runtime.GOOS == "windows" {
		if err := exec.Command("taskkill", "/PID", strconv.Itoa(p.Pid), "/T", "/F").Run(); err == nil {
			return nil
		}
	}
	return p.Kill()
}

// removeDir menghapus folder sementara, yang memuat isi dokumen. Windows masih
// mengunci berkas sebentar sesudah browser berhenti. Bila dua detik belum cukup,
// penghapusannya dilanjutkan di latar belakang supaya cetakan tidak menunggu.
func removeDir(dir string) {
	if tryRemove(dir, 2*time.Second) {
		return
	}
	go func() {
		if !tryRemove(dir, time.Minute) {
			slog.Warn("folder cetak sementara tidak terhapus", "folder", dir)
		}
	}()
}

// tryRemove mencoba menghapus folder sampai berhasil atau limit lewat.
func tryRemove(dir string, limit time.Duration) bool {
	for end := time.Now().Add(limit); ; time.Sleep(100 * time.Millisecond) {
		if os.RemoveAll(dir) == nil {
			return true
		}
		if time.Now().After(end) {
			return false
		}
	}
}

func truncateOutput(b []byte) string {
	if len(b) > 300 {
		b = b[:300]
	}
	return string(b)
}
