-- Opened recently di Home (K-9, D-240): lima dokumen terakhir per akun.

-- name: GetDocumentCustomer :one
-- GetDocumentCustomer memberi customer satu dokumen dan revisi terbitnya,
-- untuk memeriksa hak sebelum dokumen itu dicatat.
SELECT customer_id, released_revision FROM documents WHERE id = $1;

-- name: RememberDocument :exec
INSERT INTO recent_documents (account_id, document_id, view)
VALUES (sqlc.arg(account_id), sqlc.arg(document_id), sqlc.arg(view))
ON CONFLICT (account_id, document_id) DO UPDATE SET view = EXCLUDED.view, opened_at = now();

-- name: ForgetOlderDocuments :exec
-- ForgetOlderDocuments menghapus yang lebih lama dari keep dokumen terakhir.
DELETE FROM recent_documents r
WHERE r.account_id = sqlc.arg(account_id)
  AND r.document_id NOT IN (
      SELECT x.document_id FROM recent_documents x
      WHERE x.account_id = sqlc.arg(account_id)
      ORDER BY x.opened_at DESC, x.document_id
      LIMIT sqlc.arg(keep));

-- name: RecentDocuments :many
-- RecentDocuments memberi dokumen yang terakhir dibuka satu akun, dengan nomor,
-- revisi, dan status saat ini.
SELECT r.document_id, r.view, d.customer_id, n.number, d.revision, d.status, d.released_revision,
       (SELECT coalesce(array_agg(m.name ORDER BY m.name), '{}')::text[]
        FROM document_models dm JOIN models m ON m.id = dm.model_id WHERE dm.document_id = d.id) AS model_names
FROM recent_documents r
JOIN documents d ON d.id = r.document_id
JOIN document_numbers n ON n.id = d.document_number_id
WHERE r.account_id = $1
ORDER BY r.opened_at DESC, r.document_id;
