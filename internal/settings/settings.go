// Package settings berisi pengaturan sistem (UC-07, M1.8): saklar yang
// mengubah perilaku sistem tanpa mengubah kode. Untuk sekarang hanya
// tanggal tanda tangan per slot, yang bisa dimatikan dan disembunyikan, dan
// saat ini mati (D-52, R-APR-14). Saklar QR (D-62), aturan tanggal berlaku
// (R-REV-08), dan mode migrasi menyusul di milestone masing-masing.
package settings

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dkpauzi/revioten/internal/access"
	"github.com/dkpauzi/revioten/internal/audit"
	"github.com/dkpauzi/revioten/internal/db"
	"github.com/dkpauzi/revioten/internal/problem"
)

// Settings adalah pengaturan sistem yang berlaku.
type Settings struct {
	// SignDatesEnabled true berarti setiap slot tanda tangan punya tanggal.
	// Bila false, isiannya disembunyikan dan hanya tanggal rilis yang dicatat (D-52).
	SignDatesEnabled bool
	// FormApprovalMode adalah aturan persetujuan form set dan tabel AP (D-139):
	// ApprovalAll (bawaan) berarti semua penyetuju form harus setuju,
	// ApprovalAny berarti satu persetujuan cukup.
	FormApprovalMode string
	// QREnabled menyalakan QR di cetakan (D-62); bawaannya mati.
	QREnabled bool
	// MigrationMode membuka fitur migrasi dokumen lama (R-MIG-06); bawaannya mati.
	MigrationMode bool
	// SubmissionFormNumber adalah nomor form yang dicetak di Form Control
	// Submission (D-207); kosong berarti tidak dicetak.
	SubmissionFormNumber string
}

// Aturan persetujuan form (D-139). Nilainya sama dengan di internal/template.
const (
	ApprovalAll = "all"
	ApprovalAny = "any"
)

// PasswordConfirmer memeriksa ulang password aktor (auth.Service). Dipakai
// saat mode migrasi dinyalakan (D-255).
type PasswordConfirmer interface {
	ConfirmPassword(ctx context.Context, actor access.Actor, password string) error
}

// Service membaca dan mengubah pengaturan sistem.
type Service struct {
	pool      *pgxpool.Pool
	q         *db.Queries
	authz     access.Authorizer
	passwords PasswordConfirmer
}

// NewService membuat Service yang memakai pool database. authz memeriksa izin
// setiap operasi (M1.2), dan passwords memeriksa password saat mode migrasi
// dinyalakan (D-255). passwords boleh nil bila mode migrasi tidak pernah
// dinyalakan lewat Service ini; menyalakannya lalu ditolak.
func NewService(pool *pgxpool.Pool, authz access.Authorizer, passwords PasswordConfirmer) *Service {
	return &Service{pool: pool, q: db.New(pool), authz: authz, passwords: passwords}
}

// Get mengembalikan pengaturan yang berlaku. Semua akun boleh membacanya
// (E-24, D-103), karena layar dan cetakan mengikutinya.
func (s *Service) Get(ctx context.Context, actor access.Actor) (Settings, error) {
	if err := s.authz.Authorize(ctx, actor, access.ViewRegister, access.Resource{}); err != nil {
		return Settings{}, err
	}
	row, err := s.q.GetSystemSettings(ctx)
	if err != nil {
		return Settings{}, fmt.Errorf("membaca pengaturan sistem: %w", err)
	}
	return Settings{SignDatesEnabled: row.SignDatesEnabled, FormApprovalMode: row.FormApprovalMode, QREnabled: row.QrEnabled, MigrationMode: row.MigrationMode,
		SubmissionFormNumber: row.SubmissionFormNumber}, nil
}

// Update adalah perubahan pengaturan. Saklar yang nil tetap seperti sebelumnya.
type Update struct {
	SignDatesEnabled *bool
	FormApprovalMode *string
	QREnabled        *bool
	MigrationMode    *bool
	// SubmissionFormNumber diganti bila tidak nil; spasi di tepi dibuang.
	SubmissionFormNumber *string
	// Password adalah password akun yang mengubah pengaturan. Wajib hanya
	// saat mode migrasi dinyalakan (D-255); tidak pernah disimpan atau dicatat.
	Password string
}

// Apply mengubah pengaturan. Hak diperiksa dulu, juga bila tidak ada saklar
// yang dikirim. Sejak D-209 pengaturan terbagi dua:
//   - pengaturan dokumen (tanggal di slot tanda tangan, QR di cetakan, nomor
//     form submission) diubah pemegang E-11, yaitu PPAP Engineer;
//   - pengaman (mode migrasi R-MIG-06, aturan penyetujuan form D-148) tetap
//     diubah admin (A-3), supaya orang yang diawasi tidak mengatur
//     pengawasnya sendiri.
func (s *Service) Apply(ctx context.Context, actor access.Actor, in Update) (Settings, error) {
	if err := s.authorizeUpdate(ctx, actor, in); err != nil {
		return Settings{}, err
	}
	if in.FormApprovalMode != nil && *in.FormApprovalMode != ApprovalAll && *in.FormApprovalMode != ApprovalAny {
		return Settings{}, &problem.ValidationError{Problems: []problem.Problem{{
			Field: "form_approval_mode", Code: problem.InvalidFormat, Message: "Choose all approvers or any one approver.",
		}}}
	}
	if in.SubmissionFormNumber != nil {
		trimmed := strings.TrimSpace(*in.SubmissionFormNumber)
		if utf8.RuneCountInString(trimmed) > 100 {
			return Settings{}, &problem.ValidationError{Problems: []problem.Problem{{
				Field: "submission_form_number", Code: problem.TooLong, Message: "The form number can be at most 100 characters.",
			}}}
		}
		in.SubmissionFormNumber = &trimmed
	}
	var after Settings
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		before, err := q.LockSystemSettings(ctx)
		if err != nil {
			return err
		}
		after = Settings{SignDatesEnabled: before.SignDatesEnabled, FormApprovalMode: before.FormApprovalMode, QREnabled: before.QrEnabled, MigrationMode: before.MigrationMode,
			SubmissionFormNumber: before.SubmissionFormNumber}
		if in.SubmissionFormNumber != nil {
			after.SubmissionFormNumber = *in.SubmissionFormNumber
		}
		if in.MigrationMode != nil {
			after.MigrationMode = *in.MigrationMode
		}
		if in.QREnabled != nil {
			after.QREnabled = *in.QREnabled
		}
		if in.SignDatesEnabled != nil {
			after.SignDatesEnabled = *in.SignDatesEnabled
		}
		if in.FormApprovalMode != nil {
			after.FormApprovalMode = *in.FormApprovalMode
		}
		// Menyalakan mode migrasi membuka pintu untuk memasukkan dokumen
		// lama, jadi admin mengetik password-nya lagi, seperti tanda tangan
		// digital (D-255). Mematikannya tidak butuh password.
		// ASUMSI E-193: yang diketik password akun admin itu sendiri, bukan
		// password khusus mode migrasi, supaya tidak ada rahasia bersama.
		if after.MigrationMode && !before.MigrationMode {
			if err := s.confirmPassword(ctx, actor, in.Password); err != nil {
				return err
			}
		}
		details := map[string]string{}
		if after.MigrationMode != before.MigrationMode {
			if err := q.SetMigrationMode(ctx, after.MigrationMode); err != nil {
				return err
			}
			details["migration_mode"] = audit.Change(strconv.FormatBool(before.MigrationMode), strconv.FormatBool(after.MigrationMode))
		}
		if after.QREnabled != before.QrEnabled {
			if err := q.SetQREnabled(ctx, after.QREnabled); err != nil {
				return err
			}
			details["qr_enabled"] = audit.Change(strconv.FormatBool(before.QrEnabled), strconv.FormatBool(after.QREnabled))
		}
		if after.SignDatesEnabled != before.SignDatesEnabled {
			if err := q.SetSignDates(ctx, after.SignDatesEnabled); err != nil {
				return err
			}
			details["sign_dates_enabled"] = audit.Change(strconv.FormatBool(before.SignDatesEnabled), strconv.FormatBool(after.SignDatesEnabled))
		}
		if after.FormApprovalMode != before.FormApprovalMode {
			if err := q.SetFormApprovalMode(ctx, after.FormApprovalMode); err != nil {
				return err
			}
			details["form_approval_mode"] = audit.Change(before.FormApprovalMode, after.FormApprovalMode)
		}
		if after.SubmissionFormNumber != before.SubmissionFormNumber {
			if err := q.SetSubmissionFormNumber(ctx, after.SubmissionFormNumber); err != nil {
				return err
			}
			details["submission_form_number"] = audit.Change(before.SubmissionFormNumber, after.SubmissionFormNumber)
		}
		if len(details) == 0 {
			return nil // tidak ada yang berubah, jadi tidak dicatat
		}
		return audit.Record(ctx, q, actor, audit.Event{
			Action: audit.ActionSystemSettingsUpdated, TargetType: audit.TargetSystemSettings, TargetID: before.ID, Details: details,
		})
	})
	var invalid *problem.ValidationError
	if errors.As(err, &invalid) {
		return Settings{}, err
	}
	if err != nil {
		return Settings{}, fmt.Errorf("mengubah pengaturan sistem: %w", err)
	}
	return after, nil
}

// confirmPassword memeriksa password aktor sebelum mode migrasi dinyalakan
// (D-255). Password kosong ditolak tanpa diperiksa, jadi tidak dihitung
// sebagai gagal login; password salah dihitung oleh auth.Service.
func (s *Service) confirmPassword(ctx context.Context, actor access.Actor, password string) error {
	if password == "" {
		return &problem.ValidationError{Problems: []problem.Problem{{
			Field: "password", Code: problem.Required, Message: "Type your password to switch on migration mode.",
		}}}
	}
	if s.passwords == nil {
		return errors.New("pemeriksa password tidak dipasang di layanan pengaturan")
	}
	return s.passwords.ConfirmPassword(ctx, actor, password)
}

// authorizeUpdate memeriksa hak untuk setiap kelompok saklar yang dikirim.
// Permintaan tanpa saklar cukup memegang salah satu hak.
func (s *Service) authorizeUpdate(ctx context.Context, actor access.Actor, in Update) error {
	guard := in.MigrationMode != nil || in.FormApprovalMode != nil
	document := in.SignDatesEnabled != nil || in.QREnabled != nil || in.SubmissionFormNumber != nil
	if guard {
		if err := s.authz.Authorize(ctx, actor, access.ManageSettings, access.Resource{}); err != nil {
			return err
		}
	}
	if document {
		if err := s.authz.Authorize(ctx, actor, access.ManageMasterData, access.Resource{}); err != nil {
			return err
		}
	}
	if guard || document {
		return nil
	}
	if err := s.authz.Authorize(ctx, actor, access.ManageSettings, access.Resource{}); err == nil {
		return nil
	}
	return s.authz.Authorize(ctx, actor, access.ManageMasterData, access.Resource{})
}
