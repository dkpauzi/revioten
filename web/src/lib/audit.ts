// Teks layar untuk audit log (M1.3). Kode peristiwa dan kunci rincian datang
// dari server; yang belum punya teks layar ditampilkan apa adanya.
import type { AuditEntry, AuditVerification } from './api/gen/index.ts';
import { t, type MessageKey } from './i18n/index.ts';

const actionKeys: Record<string, MessageKey> = {
	'account.login': 'auditActionLogin',
	'account.login_failed': 'auditActionLoginFailed',
	'account.logout': 'auditActionLogout',
	'account.password_changed': 'auditActionPasswordChanged',
	'account.password_change_failed': 'auditActionPasswordChangeFailed',
	'account.created': 'auditActionAccountCreated',
	'account.roles_changed': 'auditActionRolesChanged',
	'role.permissions_changed': 'auditActionRolePermissionsChanged',
	'signature.sent': 'auditActionSignatureSent',
	'document.submission_changed': 'auditActionSubmissionChanged',
	'document.submission_scan_uploaded': 'auditActionSubmissionScanUploaded',
	'customer.submission_default_changed': 'auditActionSubmissionDefaultChanged',
	'signature.signed': 'auditActionSignatureSigned',
	'signature.completed': 'auditActionSignatureCompleted',
	'signature.rejected': 'auditActionSignatureRejected',
	'signature.withdrawn': 'auditActionSignatureWithdrawn',
	'account.password_confirm_failed': 'auditActionPasswordConfirmFailed',
	'customer.signature_mode_changed': 'auditActionSignatureModeChanged',
	'role.created': 'auditActionRoleCreated',
	'role.updated': 'auditActionRoleUpdated',
	'role.deactivated': 'auditActionRoleDeactivated',
	'role.activated': 'auditActionRoleActivated',
	'service_account.created': 'auditActionServiceAccountCreated',
	'service_account.disabled': 'auditActionServiceAccountDisabled',
	'service_account.token_issued': 'auditActionServiceTokenIssued',
	'service_account.token_revoked': 'auditActionServiceTokenRevoked',
	'service_account.token_refused': 'auditActionServiceTokenRefused',
	'change.proposed': 'auditActionChangeProposed',
	'change.proposal_applied': 'auditActionChangeProposalApplied',
	'export.requested': 'auditActionExportRequested',
	'notification.event_changed': 'auditActionNotificationEventChanged',
	'notification.test_sent': 'auditActionNotificationTestSent',
	'account.email_changed': 'auditActionEmailChanged',
	'account.password_reset': 'auditActionPasswordReset',
	'account.disabled': 'auditActionAccountDisabled',
	'account.enabled': 'auditActionAccountEnabled',
	'customer.created': 'auditActionCustomerCreated',
	'customer.updated': 'auditActionCustomerUpdated',
	'customer.code_changed': 'auditActionCustomerCodeChanged',
	'project_group.created': 'auditActionProjectGroupCreated',
	'project_group.updated': 'auditActionProjectGroupUpdated',
	'model_group.created': 'auditActionModelGroupCreated',
	'model_group.updated': 'auditActionModelGroupUpdated',
	'model.created': 'auditActionModelCreated',
	'model.updated': 'auditActionModelUpdated',
	'part_number.created': 'auditActionPartNumberCreated',
	'part_number.updated': 'auditActionPartNumberUpdated',
	'process.created': 'auditActionProcessCreated',
	'process.updated': 'auditActionProcessUpdated',
	'number_settings.updated': 'auditActionNumberSettingsUpdated',
	'document_type.created': 'auditActionDocumentTypeCreated',
	'document_type.updated': 'auditActionDocumentTypeUpdated',
	'special_code.created': 'auditActionSpecialCodeCreated',
	'special_code.updated': 'auditActionSpecialCodeUpdated',
	'change_type.updated': 'auditActionChangeTypeUpdated',
	'change_source.created': 'auditActionChangeSourceCreated',
	'change_source.updated': 'auditActionChangeSourceUpdated',
	'four_m_category.updated': 'auditActionFourMCategoryUpdated',
	'position.updated': 'auditActionPositionUpdated',
	'position.holder_added': 'auditActionPositionHolderAdded',
	'position.holder_removed': 'auditActionPositionHolderRemoved',
	'approval_route.created': 'auditActionApprovalRouteCreated',
	'approval_route.updated': 'auditActionApprovalRouteUpdated',
	'customer.default_route_changed': 'auditActionCustomerRouteChanged',
	'change_type.route_changed': 'auditActionChangeTypeRouteChanged',
	'system_settings.updated': 'auditActionSystemSettingsUpdated',
	'document_number.registered': 'auditActionDocumentNumberRegistered',
	'document_number.imported': 'auditActionDocumentNumberImported',
	'document_number.voided': 'auditActionDocumentNumberVoided',
	'document_number.obsoleted': 'auditActionDocumentNumberObsoleted',
	'document_number.corrected': 'auditActionDocumentNumberCorrected',
	'format_template.created': 'auditActionFormatTemplateCreated',
	'format_template.renamed': 'auditActionFormatTemplateRenamed',
	'format_template.hidden_changed': 'auditActionFormatTemplateHiddenChanged',
	'format_template.settings_changed': 'auditActionFormatSettingsChanged',
	'format_template.field_added': 'auditActionFormatFieldAdded',
	'format_template.field_changed': 'auditActionFormatFieldChanged',
	'format_template.ratings_changed': 'auditActionFormatRatingsChanged',
	'format_template.symbols_changed': 'auditActionFormatSymbolsChanged',
	'process_template.created': 'auditActionProcessTemplateCreated',
	'process_template.subprocess_added': 'auditActionSubprocessAdded',
	'process_template.subprocess_changed': 'auditActionSubprocessChanged',
	'process_template.point_added': 'auditActionTemplatePointAdded',
	'process_template.point_changed': 'auditActionTemplatePointChanged',
	'process_template.variant_added': 'auditActionTemplateVariantAdded',
	'process_template.variant_changed': 'auditActionTemplateVariantChanged',
	// Versi terbit dan versi baru (M3.4).
	'format_template.ap_rules_changed': 'auditActionFormatApRulesChanged',
	'customer.default_form_set_changed': 'auditActionCustomerFormSetChanged',
	'form_set.created': 'auditActionFormSetCreated',
	'form_set.changed': 'auditActionFormSetChanged',
	'form_set.hidden_changed': 'auditActionFormSetHiddenChanged',
	'system_settings.logo_changed': 'auditActionCompanyLogoChanged',
	'form_set.version_created': 'auditActionFormSetVersionCreated',
	'form_set.version_published': 'auditActionFormSetVersionPublished',
	'form_set.version_approved': 'auditActionFormSetVersionApproved',
	'document.created': 'auditActionDocumentCreated',
	'document.header_changed': 'auditActionDocumentHeaderChanged',
	'document.front_sheet_changed': 'auditActionDocumentFrontSheetChanged',
	'document.row_added': 'auditActionDocumentRowAdded',
	'document.rows_pasted': 'auditActionDocumentRowsPasted',
	'document.row_count_set': 'auditActionDocumentRowCountSet',
	'document.composed': 'auditActionDocumentComposed',
	'document.copied': 'auditActionDocumentCopied',
	'change.created': 'auditActionChangeCreated',
	'change.document_added': 'auditActionChangeDocumentAdded',
	'change.document_removed': 'auditActionChangeDocumentRemoved',
	'change.attachment_added': 'auditActionChangeAttachmentAdded',
	'change.attachment_removed': 'auditActionChangeAttachmentRemoved',
	'change.accepted': 'auditActionChangeAccepted',
	'change.rejected': 'auditActionChangeRejected',
	'change.impacts_saved': 'auditActionChangeImpactsSaved',
	'change.template_applied': 'auditActionChangeTemplateApplied',
	'yokoten.created': 'auditActionYokotenCreated',
	'periodic_review.recorded': 'auditActionPeriodicReviewRecorded',
	'periodic_review.confirmed': 'auditActionPeriodicReviewConfirmed',
	'document.printed': 'auditActionDocumentPrinted',
	'document.migrated': 'auditActionDocumentMigrated',
	'document.history_changed': 'auditActionDocumentHistoryChanged',
	'document.baseline_changed': 'auditActionDocumentBaselineChanged',
	'document.rows_linked': 'auditActionDocumentRowsLinked',
	'document.migration_verified': 'auditActionDocumentMigrationVerified',
	'document.migration_ready': 'auditActionDocumentMigrationReady',
	'document.migration_returned': 'auditActionDocumentMigrationReturned',
	'document.scan_uploaded': 'auditActionDocumentScanUploaded',
	'print_layout.changed': 'auditActionPrintLayoutChanged',
	'customer.layout_changed': 'auditActionCustomerLayoutChanged',
	'yokoten.decided': 'auditActionYokotenDecided',
	'document.template_mode_changed': 'auditActionDocumentTemplateModeChanged',
	'document.draft_opened': 'auditActionDocumentDraftOpened',
	'document.released': 'auditActionDocumentReleased',
	'document.section_added': 'auditActionDocumentSectionAdded',
	'document.section_changed': 'auditActionDocumentSectionChanged',
	'document.section_removed': 'auditActionDocumentSectionRemoved',
	'document.references_filled': 'auditActionDocumentReferencesFilled',
	'referenced_document.created': 'auditActionRefDocCreated',
	'referenced_document.updated': 'auditActionRefDocUpdated',
	'referenced_document.linked': 'auditActionRefDocLinked',
	'referenced_document.unlinked': 'auditActionRefDocUnlinked',
	'document.row_detached': 'auditActionDocumentRowDetached',
	'document.pfmea_cp_checked': 'auditActionPfmeaCpChecked',
	'document.pfmea_cp_unchecked': 'auditActionPfmeaCpUnchecked',
	'document.rows_reordered': 'auditActionDocumentRowsReordered',
	'document.row_changed': 'auditActionDocumentRowChanged',
	'document.row_removed': 'auditActionDocumentRowRemoved',
	'format_template.version_approved': 'auditActionFormatVersionApproved',
	'format_template.version_published': 'auditActionFormatVersionPublished',
	'format_template.version_created': 'auditActionFormatVersionCreated',
	'process_template.version_published': 'auditActionProcessVersionPublished',
	'process_template.version_created': 'auditActionProcessVersionCreated'
};

const detailKeys: Record<string, MessageKey> = {
	failed_logins: 'auditDetailFailedLogins',
	locked_until: 'auditDetailLockedUntil',
	disabled: 'auditDetailDisabled',
	before: 'auditDetailBefore',
	after: 'auditDetailAfter',
	login: 'auditDetailLogin',
	kind: 'auditDetailKind',
	roles: 'auditDetailRoles',
	via: 'auditDetailVia',
	code: 'auditDetailCode',
	name: 'auditDetailName',
	active: 'auditDetailActive',
	customer: 'auditDetailCustomer',
	project_group: 'auditDetailProjectGroup',
	model_group: 'auditDetailModelGroup',
	model: 'auditDetailModel',
	number: 'auditDetailNumber',
	freed: 'auditDetailFreed',
	aliases: 'auditDetailAliases',
	factory_code: 'auditDetailFactoryCode',
	letter: 'auditDetailLetter',
	person: 'auditDetailPerson',
	slots: 'auditDetailSlots',
	default_route: 'auditDetailDefaultRoute',
	approval_route: 'auditDetailApprovalRoute',
	sign_dates_enabled: 'auditDetailSignDates',
	pattern: 'auditDetailPattern',
	revision_digits: 'auditDetailRevisionDigits',
	status: 'auditDetailStatus',
	initial_revision: 'auditDetailInitialRevision',
	reason: 'auditDetailReason',
	version: 'auditDetailVersion',
	process: 'auditDetailProcess',
	subprocess: 'auditDetailSubprocess',
	document_type: 'auditDetailDocumentType',
	point: 'auditDetailPoint',
	text: 'auditDetailText',
	position: 'auditDetailOrder',
	hidden: 'auditDetailHidden',
	scope: 'auditDetailScope',
	copied_from: 'auditDetailCopiedFrom',
	changed_combinations: 'auditDetailChangedCombinations',
	form_set: 'auditDetailFormSet',
	pending: 'auditDetailPending',
	form_approval_mode: 'auditDetailFormApprovalMode',
	route_reason: 'auditDetailRouteReason',
	document_number: 'auditDetailDocumentNumber',
	fields: 'auditDetailFields',
	operation_number: 'auditDetailOperationNumber',
	count: 'auditDetailRowCount',
	from_position: 'auditDetailFromPosition',
	to_position: 'auditDetailToPosition',
	added: 'auditDetailRowsAdded',
	removed: 'auditDetailRowsRemoved',
	excluded: 'auditDetailPointsExcluded',
	content: 'auditDetailPointContent',
	renumbered: 'auditDetailRenumbered',
	rows: 'auditDetailRowCount',
	source: 'auditDetailCopySource',
	pfmea: 'auditDetailPfmea',
	cp: 'auditDetailCp',
	section: 'auditDetailSection',
	part_numbers: 'auditDetailPartNumbers',
	documents: 'auditDetailDocuments',
	document: 'auditDetailDocument'
};

const reasonKeys: Record<string, MessageKey> = {
	sequence_gap: 'auditReasonSequenceGap',
	link_mismatch: 'auditReasonLinkMismatch',
	hash_mismatch: 'auditReasonHashMismatch'
};

// actionLabel memberi nama tampilan sebuah peristiwa.
export function actionLabel(action: string): string {
	const key = actionKeys[action];
	return key ? t(key) : action;
}

// actorLabel menyebut siapa pelakunya: akun beserta orang pemegangnya (D-74),
// perintah di komputer server, atau orang yang belum login.
export function actorLabel(entry: AuditEntry): string {
	switch (entry.actor.type) {
		case 'human':
			return t('auditActorHuman', {
				name: entry.actor.person_name ?? '',
				login: entry.actor.login ?? ''
			});
		case 'system':
			return t('auditActorSystem');
		default:
			return t('auditActorAnonymous');
	}
}

// targetLabel memberi nama tampilan sasaran entri, atau ID-nya bila tidak ada.
export function targetLabel(entry: AuditEntry): string {
	return entry.target?.label ?? entry.target?.id ?? '';
}

// detailsText menulis rincian sebagai "Nama: nilai; ...", urut menurut kunci.
export function detailsText(details: Record<string, string>): string {
	return Object.keys(details)
		.sort()
		.map((key) => `${detailKeys[key] ? t(detailKeys[key]) : key}: ${details[key]}`)
		.join('; ');
}

// verificationText menjelaskan hasil pemeriksaan rantai hash.
export function verificationText(v: AuditVerification): string {
	if (!v.valid) {
		const key = v.reason ? reasonKeys[v.reason] : undefined;
		return t('auditChainBroken', {
			seq: String(v.broken_seq ?? ''),
			reason: key ? t(key) : (v.reason ?? '')
		});
	}
	if (v.entries === 0) {
		return t('auditChainEmpty');
	}
	return t('auditChainValid', { entries: String(v.entries), hash: v.last_hash ?? '' });
}
