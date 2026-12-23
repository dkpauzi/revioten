-- Daftar "Waiting for you" di Home (D-202). Query memberi calon tugas semua
-- customer; internal/inbox menyaringnya menurut hak orang yang login.

-- name: InboxChangesToVerify :many
-- InboxChangesToVerify memberi permintaan perubahan yang menunggu verifikasi.
SELECT c.id, c.seq, c.customer_id, cu.code AS customer_code, c.reason, c.created_at, c.requested_by_person_id,
       coalesce(p.name, sa.name, '')::text AS requested_by
FROM changes c
JOIN customers cu ON cu.id = c.customer_id
LEFT JOIN people p ON p.id = c.requested_by_person_id
LEFT JOIN service_accounts sa ON sa.id = c.requested_by_service_account_id
WHERE c.status = 'submitted'
ORDER BY c.created_at
LIMIT 50;

-- name: InboxScansReady :many
-- InboxScansReady memberi draft yang scan bertanda tangannya sudah diunggah
-- dan menunggu rilis dicatat. Tanpa draft yang ikut disusun orang itu, karena
-- ia tidak boleh mencatat rilisnya (R-SEC-11), dan tanpa dokumen lama yang
-- belum diverifikasi, karena terbitnya lewat verifikasi (R-MIG-06).
SELECT d.id AS document_id, d.customer_id, n.number, r.revision, r.scan_uploaded_at, r.created_by_person_id
FROM document_revisions r
JOIN documents d ON d.id = r.document_id
JOIN document_numbers n ON n.id = d.document_number_id
LEFT JOIN document_baselines b ON b.document_id = d.id
WHERE r.status = 'draft' AND r.scan_uploaded_at IS NOT NULL
  AND (b.document_id IS NULL OR b.verified_at IS NOT NULL)
  AND NOT draft_prepared_by(d.id, sqlc.arg(person_id)::uuid)
ORDER BY r.scan_uploaded_at
LIMIT 50;

-- name: InboxYokotenPending :many
-- InboxYokotenPending memberi yokoten yang masih punya target belum
-- diputuskan, per customer target.
SELECT y.id, y.seq, y.reason, t.customer_id,
       count(*)::int AS targets,
       (count(*) FILTER (WHERE t.decision <> 'pending'))::int AS decided
FROM yokotens y
JOIN yokoten_targets t ON t.yokoten_id = y.id
GROUP BY y.id, y.seq, y.reason, t.customer_id
HAVING count(*) FILTER (WHERE t.decision = 'pending') > 0
ORDER BY y.seq
LIMIT 50;

-- name: InboxSignaturesWaiting :many
-- InboxSignaturesWaiting memberi permintaan tanda tangan yang menunggu orang
-- ini sekarang (D-198): slotnya adalah slot belum bertanda tangan pertama.
SELECT sr.id, sr.document_id, n.number, sr.revision, c.code AS customer_code, sr.sent_at, sl.print_title
FROM signature_requests sr
JOIN signature_slots sl ON sl.request_id = sr.id
JOIN documents d ON d.id = sr.document_id
JOIN document_numbers n ON n.id = d.document_number_id
JOIN customers c ON c.id = sr.customer_id
WHERE sr.status = 'waiting' AND sl.person_id = sqlc.arg(person_id)
  AND sl.slot_order = (SELECT min(x.slot_order) FROM signature_slots x
                       WHERE x.request_id = sr.id
                         AND NOT EXISTS (SELECT 1 FROM signatures g WHERE g.request_id = x.request_id AND g.slot_order = x.slot_order))
ORDER BY sr.sent_at;

-- name: InboxSignaturesCompleted :many
-- InboxSignaturesCompleted memberi draft yang sudah lengkap ditandatangani
-- digital dan menunggu rilis dicatat, tanpa draft yang ikut disusun orang itu.
SELECT sr.document_id, n.number, sr.revision, sr.customer_id, sr.closed_at
FROM signature_requests sr
JOIN document_revisions r ON r.id = sr.revision_id
JOIN documents d ON d.id = sr.document_id
JOIN document_numbers n ON n.id = d.document_number_id
WHERE sr.status = 'completed' AND r.status = 'draft'
  AND NOT draft_prepared_by(d.id, sqlc.arg(person_id)::uuid)
ORDER BY sr.closed_at;

-- name: InboxLegacyReady :many
-- InboxLegacyReady memberi dokumen lama yang tandanya Ready for check masih
-- berlaku dan belum diverifikasi (D-232, D-233), tanpa dokumen yang ikut
-- disusun orang itu: ia tidak memeriksanya sendiri (R-SEC-11).
SELECT d.id AS document_id, d.customer_id, cu.code AS customer_code, n.number, d.revision,
       p.name AS marked_by, c.created_at AS marked_at
FROM documents d
JOIN document_numbers n ON n.id = d.document_number_id
JOIN customers cu ON cu.id = d.customer_id
JOIN document_baselines b ON b.document_id = d.id
JOIN baseline_latest_checks c ON c.document_id = d.id AND c.kind = 'ready' AND c.content_at = d.updated_at
JOIN people p ON p.id = c.person_id
WHERE b.verified_at IS NULL
  AND NOT draft_prepared_by(d.id, sqlc.arg(person_id)::uuid)
ORDER BY c.created_at
LIMIT 50;

-- name: InboxLegacyReturned :many
-- InboxLegacyReturned memberi dokumen lama yang dikembalikan pemeriksa dan
-- belum ditandai lagi, untuk orang yang terakhir menandainya siap (D-233).
SELECT d.id AS document_id, d.customer_id, cu.code AS customer_code, n.number, d.revision,
       p.name AS returned_by, c.note, c.created_at AS returned_at
FROM documents d
JOIN document_numbers n ON n.id = d.document_number_id
JOIN customers cu ON cu.id = d.customer_id
JOIN document_baselines b ON b.document_id = d.id
JOIN baseline_latest_checks c ON c.document_id = d.id AND c.kind = 'returned'
JOIN people p ON p.id = c.person_id
WHERE b.verified_at IS NULL
  AND (SELECT r.person_id FROM baseline_checks r WHERE r.document_id = d.id AND r.kind = 'ready'
       ORDER BY r.created_at DESC, r.id DESC LIMIT 1) = sqlc.arg(person_id)::uuid
ORDER BY c.created_at
LIMIT 50;

-- Waiting for others (D-240): kebalikan daftar di atas, yaitu pekerjaan yang
-- dikirim satu orang dan sekarang menunggu orang lain.

-- name: OthersSignatures :many
-- OthersSignatures memberi permintaan tanda tangan yang dikirim orang ini dan
-- menunggu orang lain, beserta nama penanda tangan yang sekarang gilirannya.
SELECT sr.document_id, sr.customer_id, c.code AS customer_code, n.number, sr.revision, sr.sent_at, slot.person_name AS waits_for
FROM signature_requests sr
JOIN documents d ON d.id = sr.document_id
JOIN document_numbers n ON n.id = d.document_number_id
JOIN customers c ON c.id = sr.customer_id
JOIN signature_slots slot ON slot.request_id = sr.id
WHERE sr.status = 'waiting' AND sr.sent_by_person_id = sqlc.arg(person_id)
  AND slot.person_id <> sqlc.arg(person_id)
  AND slot.slot_order = (SELECT min(x.slot_order) FROM signature_slots x
                         WHERE x.request_id = sr.id
                           AND NOT EXISTS (SELECT 1 FROM signatures g WHERE g.request_id = x.request_id AND g.slot_order = x.slot_order))
ORDER BY sr.sent_at
LIMIT 50;

-- name: OthersChanges :many
-- OthersChanges memberi permintaan perubahan orang ini yang belum diverifikasi.
SELECT c.id, c.seq, c.customer_id, cu.code AS customer_code, c.reason, c.created_at
FROM changes c
JOIN customers cu ON cu.id = c.customer_id
WHERE c.status = 'submitted' AND c.requested_by_person_id = sqlc.arg(person_id)::uuid
ORDER BY c.created_at
LIMIT 50;

-- name: OthersReviews :many
-- OthersReviews memberi catatan review tanpa perubahan dari orang ini yang
-- belum dikonfirmasi.
SELECT pr.customer_id, pr.customer_code, pr.sequence, pr.recorded_at
FROM periodic_reviews pr
WHERE pr.status = 'submitted' AND pr.recorded_by_person_id = sqlc.arg(person_id)
ORDER BY pr.recorded_at
LIMIT 50;

-- name: OthersReleases :many
-- OthersReleases memberi draft yang ikut disusun orang ini, sudah lengkap
-- ditandatangani (scan atau digital), dan menunggu orang lain mencatat rilisnya.
SELECT d.id AS document_id, d.customer_id, c.code AS customer_code, n.number, r.revision,
       coalesce(sr.closed_at, r.scan_uploaded_at) AS signed_at
FROM document_revisions r
JOIN documents d ON d.id = r.document_id
JOIN document_numbers n ON n.id = d.document_number_id
JOIN customers c ON c.id = d.customer_id
LEFT JOIN document_baselines b ON b.document_id = d.id
LEFT JOIN signature_requests sr ON sr.revision_id = r.id AND sr.status = 'completed'
WHERE r.status = 'draft' AND (r.scan_uploaded_at IS NOT NULL OR sr.id IS NOT NULL)
  AND (b.document_id IS NULL OR b.verified_at IS NOT NULL)
  AND draft_prepared_by(d.id, sqlc.arg(person_id)::uuid)
ORDER BY signed_at
LIMIT 50;

-- name: OthersLegacyReady :many
-- OthersLegacyReady memberi dokumen lama yang ditandai orang ini Ready for
-- check dan belum diperiksa (D-232).
SELECT d.id AS document_id, d.customer_id, cu.code AS customer_code, n.number, d.revision, c.created_at AS marked_at
FROM documents d
JOIN document_numbers n ON n.id = d.document_number_id
JOIN customers cu ON cu.id = d.customer_id
JOIN document_baselines b ON b.document_id = d.id
JOIN baseline_latest_checks c ON c.document_id = d.id AND c.kind = 'ready' AND c.content_at = d.updated_at
WHERE b.verified_at IS NULL AND c.person_id = sqlc.arg(person_id)
ORDER BY c.created_at
LIMIT 50;
