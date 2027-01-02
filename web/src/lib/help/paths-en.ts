// Tiga jalur kerja halaman Help, bahasa Inggris (D-260). Bentuk dan
// penandanya dijelaskan di content.ts. Setiap perubahan di sini dibuat juga
// di paths-id.ts. Nomor dokumennya karangan (D-234).
import type { HelpPath, PathStep } from './content.ts';

// Meminta tanda tangan sama untuk dokumen baru dan revisi.
const signing: PathStep = {
	title: 'Ask for the signatures',
	who: 'PPAP Engineer or Project Leader, then the signers of the approval route',
	actions: ['Done per document: the PFD, PFMEA, and CP each on their own. The setting of the customer decides which way is used.'],
	ways: [
		{
			name: 'Digital',
			actions: [
				'In the toolbar of the document, press {wbShortSign}. Choose the signers, type your password, and press {sigSend}.',
				'Each signer opens {navGroupChanges}, then {navSignatures}, and presses {sigOpenSign}. The order follows the route.'
			]
		},
		{
			name: 'On paper',
			actions: [
				'In the toolbar of the document, press {wbShortRevisions}, then {revisionReady}.',
				'Press {wbShortPrint}, choose {printPurpose_signature}, and press {printPdf}.',
				'When the paper has every signature, the PPAP Engineer uploads the scan under {wbShortRevisions} with {scanUploadButton}.'
			]
		}
	],
	back: 'When a digital signer rejects, the draft opens again with the reason. Correct it and send it again.',
	chapters: ['signatures', 'printing']
};

const submission: PathStep = {
	title: 'Record the submission to the customer',
	who: 'PPAP Engineer, when the customer asks for it',
	actions: ['In the toolbar of the document, press {wbShortSubmission}, then {subEdit} on the revision. Fill in the date it was sent and the result.'],
	chapters: ['submission-control']
};

export const pathsEn: HelpPath[] = [
	{
		id: 'path-new',
		name: 'Make a new document',
		when: 'The model has no PFD, PFMEA, and CP yet',
		intro: 'From the number to the release of revision 0, for one set of PFD, PFMEA, and CP.',
		before: [
			'The customer, the model, and its part numbers are in {navGroupMaster}.',
			'The holders of the positions and the approval route of the customer are recorded in {navGroupMaster}.',
			'The form set of the customer is published. A PPAP Engineer Supervisor publishes it.',
			'The processes are in {navGroupTemplates}. Process templates can come later, but you fill in the steps without a template yourself.'
		],
		beforeChapters: ['customers', 'positions', 'form-sets', 'processes', 'process-templates'],
		steps: [
			{
				title: 'Register the numbers',
				who: 'PPAP Engineer or Project Leader',
				actions: ['Open {navGroupDocuments}, then {navNumbers}, and choose the customer.', 'Leave the set box ticked and press {numberRegister}.'],
				result: 'Three numbers with the same running number, for example SH-AB-030, SF-AB-030, and SC-AB-030.',
				status: 'numberStatusReserved',
				chapters: ['numbers']
			},
			{
				title: 'Make the three documents',
				who: 'PPAP Engineer or Project Leader',
				actions: [
					'Open {navGroupDocuments}, then {navDocuments}, and choose the customer.',
					'Under {documentCreateTitle}, choose the PFD number, the formats, the models, and the part numbers, then press {documentCreate}.',
					'Do the same for the PFMEA and CP numbers. Their format follows the first document.'
				],
				result: 'Three documents at revision 0.',
				status: 'versionStatusDraft',
				chapters: ['format-choice', 'documents']
			},
			{
				title: 'Fill in the PFD first',
				who: 'PPAP Engineer or Project Leader',
				actions: [
					'Fill in one row per step: the step number, the process, the Flow Symbol, and where NG goes.',
					'Press {wbShortDiagram} in the toolbar to check the flow while you fill it in.'
				],
				result: 'The process flow is complete. The PFMEA and the CP are composed from it.',
				chapters: ['documents']
			},
			{
				title: 'Compose the PFMEA and the CP from the PFD',
				who: 'PPAP Engineer or Project Leader',
				actions: [
					'Open the PFMEA or the CP with its tab at the bottom of the screen, then press {wbShortPfd} in the toolbar.',
					'Tick the steps and press {pfdApply}.',
					'Complete the cells that are still empty or hold [[--]].'
				],
				result: 'The rows of the PFMEA and the CP follow the step numbers and the order of the PFD.',
				chapters: ['documents']
			},
			{
				title: 'Check the PFMEA against the CP, then look at the print',
				who: 'PPAP Engineer',
				actions: [
					'In the {checkTab} tab, compare the two one process at a time and press {checkMark}.',
					'Press {wbShortPreview} to see the pages as they print.'
				],
				result: 'Every process records who checked it and when.',
				chapters: ['documents']
			},
			signing,
			{
				title: 'Record the release',
				who: 'Another PPAP Engineer, not the one who prepared the draft',
				other: true,
				actions: ['Open the document, press {wbShortRevisions}, then [[Record release of revision 0]].'],
				result: 'Revision 0 is in force and appears under Released documents. Its content can no longer be changed.',
				status: 'documentStatusReleased',
				chapters: ['printing']
			},
			submission
		],
		done: 'The three documents are {documentStatusReleased}. Later changes go through the path Revise a document.'
	},
	{
		id: 'path-revision',
		name: 'Revise a document',
		when: 'The document is released and its content must change',
		intro: 'A released document cannot be changed directly. Every revision starts from a change request that is accepted.',
		before: [
			'The document is {documentStatusReleased} or {documentStatusReleasedMigrated}.',
			'There is a supporting document, for example an ECR, an 8D report, or a photo of the NG.',
			'The person who verifies is recorded under {navPositions}: the Project Leader or Project Engineer of the customer’s project group, or the APQP/PPAP Controller.'
		],
		beforeChapters: ['released-documents', 'positions'],
		steps: [
			{
				title: 'Request the change',
				who: 'Change requester, PPAP Engineer, or Project Leader',
				actions: [
					'Open {navReleasedDocuments}, choose the customer, open the document, and press {requestNew}.',
					'Fill in the trigger, the type of change, and the reason. Tick every document it affects.',
					'Attach the supporting document and press {requestSend}.'
				],
				result: 'A request with a number, for example CHG-0012. The requester follows it on the page of that request.',
				status: 'stageSubmitted',
				chapters: ['requests']
			},
			{
				title: 'Verify the request',
				who: 'The Project Leader or Project Engineer of that customer, or the APQP/PPAP Controller. Not the requester',
				other: true,
				actions: [
					'Open {navHome}. The request appears under Waiting for you; press {homeOpen}.',
					'Read the attachments, write the {changeVerifyNote}, and press {changeAccept} or {changeReject}.'
				],
				result: 'Every affected document gets a draft of its next revision. The old revision stays in force.',
				status: 'stageDraft',
				back: 'When it is rejected, the path stops here. The requester reads the note and can send a new request.',
				chapters: ['changes']
			},
			{
				title: 'Change the draft',
				who: 'PPAP Engineer or Project Leader',
				actions: [
					'Open the document from the page of that request and change the cells that need it.',
					'On the request, fill in the {impactTitle} for the PFD, PFMEA, CP, WI, and inspection standard, then press {impactSave}.'
				],
				result: 'The new content is in the draft and not in force yet.',
				chapters: ['changes', 'documents']
			},
			{
				title: 'Check the difference',
				who: 'PPAP Engineer',
				actions: [
					'Press {wbShortRevisions} and look at {diffTitle}: the released revision against the draft, per row and per cell.',
					'In the {checkTab} tab, press {checkMark} again for the processes that changed.',
					'Press {wbShortPreview} and make sure there is a red triangle in every cell that changed.'
				],
				result: 'Only the part that was requested has changed.',
				chapters: ['changes', 'documents', 'printing']
			},
			signing,
			{
				title: 'Record the release',
				who: 'Another PPAP Engineer, not the one who prepared the draft',
				other: true,
				actions: ['Open the document, press {wbShortRevisions}, then [[Record release of revision 1]], with the number of your revision.'],
				result: 'The new revision replaces the old one, and the requester sees it on the request.',
				status: 'documentStatusReleased',
				chapters: ['printing']
			},
			submission,
			{
				title: 'Spread it to other models',
				who: 'PPAP Engineer or Project Leader, when the improvement also applies there',
				actions: ['Open the accepted request and press {yokotenSpread}.'],
				result: 'Every target model gets its own request and follows this path from step 2.',
				chapters: ['yokoten']
			}
		],
		done: 'The new revision is {documentStatusReleased}, and its request is at the stage {stageReleased} too.'
	},
	{
		id: 'path-legacy',
		name: 'Enter a legacy document',
		when: 'The document already exists and is signed on paper',
		intro: 'The document enters at its current revision, with the same content as the hard copy. Improvements come later, through the path for revisions.',
		before: [
			'The admin turns on {settingsMigration} under {navGroupAdmin}, then {navSettings}, with the password of the own account.',
			'You have the signed hard copy at hand.',
			'There are two people: one enters, one checks.'
		],
		beforeChapters: ['migration', 'form-sets', 'customers', 'processes'],
		steps: [
			{
				title: 'Check that everything is ready',
				who: 'PPAP Engineer',
				actions: ['Open {navGroupDocuments}, then {navLegacy}, and choose the customer.', 'Under {legacyReadyTitle}, finish the open steps through their links.'],
				result: 'Migration mode, the form set, the models, and the processes are ready.',
				chapters: ['migration']
			},
			{
				title: 'Enter the set',
				who: 'PPAP Engineer',
				actions: [
					'One set: under {legacySetTitle}, type the number with its revision, for example SH-AB-026-02. Fill in the effective date, the names on the hard copy, and the models, then press {legacySetSubmit}.',
					'Many sets at once: press {legacyImportLink}.'
				],
				result: 'The documents are in, without their content.',
				status: 'legacyStateEmpty',
				back: 'A typing mistake in a number, revision, date, name, or model? Press {legacyCorrect} on the status board. This is possible until the document is verified.',
				chapters: ['migration', 'legacy-correct']
			},
			{
				title: 'Fill in the documents',
				who: 'PPAP Engineer',
				actions: [
					'Type or compose the content until it equals the hard copy. The PFD first, so that the PFMEA and the CP can be composed from it.',
					'Do not improve the old content here.'
				],
				result: 'The content on the screen equals the hard copy.',
				status: 'legacyStateDraft',
				chapters: ['documents']
			},
			{
				title: 'Complete it, then mark it ready for check',
				who: 'PPAP Engineer',
				actions: [
					'In the toolbar of the document, press {wbShortBaseline} and follow its order: the data on the hard copy, the old revision history, the preview, and the scan if you want to keep one.',
					'Press {legacyMarkButton}.'
				],
				result: 'The person who checks gets a task on Home and an email.',
				status: 'legacyStateToVerify',
				chapters: ['migration']
			},
			{
				title: 'Compare it with the hard copy',
				who: 'Another person: PPAP Engineer, PPAP Engineer Supervisor, or the Project Leader and Project Engineer of that customer',
				other: true,
				actions: [
					'Open {navHome} and press {homeOpen} under Waiting for you.',
					'Compare the content, the header, and the history. When they are the same, press {migrationVerify}.'
				],
				result: 'The document is in force at its current revision.',
				status: 'documentStatusReleasedMigrated',
				back: 'When something differs, write down what and press {legacyReturnButton}. The document goes back to step 3.',
				chapters: ['legacy-check']
			}
		],
		done: 'Every document of the customer is {documentStatusReleasedMigrated}. When all customers are done, the admin turns {settingsMigration} off. Later changes go through the path Revise a document.'
	}
];
