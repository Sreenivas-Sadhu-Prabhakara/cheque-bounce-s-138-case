package s138

// Rules of postage and filing that changed by date. Each is here once, with its
// source, so the documents pick the wording for the date of the case.

// RegisteredPostEnded is the first day on which India Post no longer took
// Registered Post as a separate service. Speed Post took over delivery to the
// addressee only, proof of delivery and acknowledgement. A notice posted
// earlier keeps its registered-post receipts.
// Source: https://www.scconline.com/blog/post/2025/08/05/india-post-to-discontinue-registered-post-september-1/
var RegisteredPostEnded = NewDay(2025, 9, 1)

// RegistrationFrom is the day section 27 of the General Clauses Act, 1897
// stopped speaking of "registered post" and began to speak of "speed post with
// registration": the presumption of service now attaches to that service, not to
// plain Speed Post. The amending Act has no separate start date, so it runs from
// the President's assent, and its section 4 leaves earlier postings alone.
// Source: the Repealing and Amending Act, 2025 (37 of 2025), Second Schedule,
// Gazette of India, 21 December 2025.
var RegistrationFrom = NewDay(2025, 12, 20)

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

// needsRegistration reports whether the presumption of service for this notice,
// or for one posted on asOf, asks for Speed Post with Registration.
func needsRegistration(noticeSent, asOf Day) bool {
	if noticeSent.IsZero() {
		noticeSent = asOf
	}
	return !noticeSent.Before(RegistrationFrom)
}

// presumptionOfService states what section 27 of the General Clauses Act gives
// a notice posted on sent, because the service it names changed.
// Allahabad: https://www.livelaw.in/high-court/allahabad-high-court/notice-us-148-282-income-tax-act-must-be-deliver-to-addressee-personally-by-registered-post-speed-post-to-complete-service-us-27-allahabad-high-court-305208
func presumptionOfService(sent Day) string {
	switch {
	case sent.Before(RegisteredPostEnded):
		return "Section 27 of the General Clauses Act, 1897 raises a presumption of service where the notice was properly addressed, prepaid and posted by registered post; the drawer may rebut it."
	case sent.Before(RegistrationFrom):
		return "Do not count on a presumption of service: on this date section 27 of the General Clauses Act, 1897 still spoke of registered post, which had ended, and the Allahabad High Court refused the presumption for Speed Post in Mahesh Gautam v. Commissioner of Income Tax, Income Tax Appeal No. 436 of 2012. Get the proof of delivery, and ask your advocate."
	default:
		return "Section 27 of the General Clauses Act, 1897, as amended from " + RegistrationFrom.Pretty() + ", raises a presumption of service where the notice was properly addressed, prepaid and posted by speed post with registration; the drawer may rebut it. Check that the receipt shows Registration. Plain Speed Post, a courier or an email is outside that section, and its delivery has to be proved."
	}
}

// needsSynopsis reports whether the complaint was filed, or would be filed on
// asOf, under the 2025 directions.
func needsSynopsis(filed, asOf Day) bool {
	if filed.IsZero() {
		filed = asOf
	}
	return !filed.Before(SynopsisFrom)
}
