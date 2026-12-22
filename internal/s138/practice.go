package s138

// Rules of postage and filing that changed by date. Each is here once, with its
// source, so the documents pick the wording for the date of the case.

// RegisteredPostEnded is the first day on which India Post no longer took
// Registered Post as a separate service. Speed Post took over delivery to the
// addressee only, proof of delivery and acknowledgement. A notice posted
// earlier keeps its registered-post receipts.
// Source: https://www.scconline.com/blog/post/2025/08/05/india-post-to-discontinue-registered-post-september-1/
var RegisteredPostEnded = NewDay(2025, 9, 1)

// SynopsisFrom is the date by which every High Court and District Court had to
// apply the Supreme Court's directions in Sanjabij Tari v. Kishore S. Borcar,
// 2025 INSC 1158 (25 September 2025): a synopsis at the top of a section 138
// complaint, and the accused's e-mail address and mobile or WhatsApp number
// backed by an affidavit.
// Source: https://indiankanoon.org/doc/198100584/
var SynopsisFrom = NewDay(2025, 11, 1)

const synopsisCase = "Sanjabij Tari v. Kishore S. Borcar, 2025 INSC 1158"

// synopsisHeadings are the headings the Supreme Court set out, in its order.
var synopsisHeadings = []string{
	"I. Particulars of the parties: the complainant and the accused, with the further details of a company or firm.",
	"II. Cheque details: number, date, amount, the bank and branch it is drawn on, and the account number.",
	"III. Dishonour: the dates of presentation and of the return memo, the branch, and the reason.",
	"IV. Statutory notice: its date, how it was sent, the despatch date and tracking number, proof of delivery, whether it was served and if not why, and any reply.",
	"V. Cause of action: the date it arose, the jurisdiction under section 142(2), and any other section 138 complaint pending between the same parties.",
	"VI. Relief sought: summons and trial, and whether interim compensation under section 143A is asked for.",
	"VII. Filed through: the complainant or the authorised representative.",
}

// registeredPostOpen reports whether Registered Post could still be bought when
// the notice went out, or on asOf while it has not gone out.
func registeredPostOpen(noticeSent, asOf Day) bool {
	if noticeSent.IsZero() {
		noticeSent = asOf
	}
	return noticeSent.Before(RegisteredPostEnded)
}

// needsSynopsis reports whether the complaint was filed, or would be filed on
// asOf, under the 2025 directions.
func needsSynopsis(filed, asOf Day) bool {
	if filed.IsZero() {
		filed = asOf
	}
	return !filed.Before(SynopsisFrom)
}
