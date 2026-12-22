package s138

import (
	"encoding/json"
	"strings"
	"testing"
)

// lateCase is the worked example moved so that the notice goes out on sent.
func lateCase(t *testing.T, sent string) Case {
	t.Helper()
	c := testCase(t)
	c.NoticeMode = ""
	c.Facts = Facts{
		ChequeDate:     mustDay(t, "2025-08-01"),
		MemoDate:       mustDay(t, "2025-08-20"),
		NoticeSentDate: mustDay(t, sent),
	}
	return c
}

func TestPostalServiceFollowsTheDateOfTheNotice(t *testing.T) {
	const newHeading = "BY SPEED POST WITH PROOF OF DELIVERY AND ACKNOWLEDGEMENT"
	const oldHeading = "BY REGISTERED POST WITH ACKNOWLEDGEMENT DUE"
	asOf := mustDay(t, "2026-12-22")
	tests := []struct{ sent, want, not, receipt string }{
		{"2025-08-31", oldHeading, newHeading, "receipts for the registered post and the speed post"},
		{"2025-09-01", newHeading, oldHeading, "the Speed Post receipt"},
	}
	for _, tt := range tests {
		t.Run(tt.sent, func(t *testing.T) {
			c := lateCase(t, tt.sent)
			cas := c.Cascade(DefaultPeriods(), asOf)
			notice := DemandNotice(testOffice(), c, cas, asOf)
			if !has(notice, tt.want) || has(notice, tt.not) {
				t.Errorf("notice posted on %s should say %q\n%s", tt.sent, tt.want, notice)
			}
			if list := AnnexureChecklist(testOffice(), c, cas, asOf); !has(list, tt.receipt) {
				t.Errorf("checklist for a notice of %s does not ask for %q", tt.sent, tt.receipt)
			}
		})
	}
}

func TestANoticeNotYetPostedFollowsTheDateOfTheDocket(t *testing.T) {
	for _, tt := range []struct{ asOf, want string }{
		{"2025-08-31", "by registered post with acknowledgement due"},
		{"2025-09-01", "by Speed Post with proof of delivery"},
	} {
		c := lateCase(t, "")
		step, ok := c.Cascade(DefaultPeriods(), mustDay(t, tt.asOf)).Step("notice")
		if !ok || !strings.Contains(step.Action, tt.want) {
			t.Errorf("on %s the action is %q, want it to say %q", tt.asOf, step.Action, tt.want)
		}
	}
}

func TestSynopsisFollowsTheDateOfFiling(t *testing.T) {
	asOf := mustDay(t, "2026-12-22")
	for _, tt := range []struct {
		filed string
		want  bool
	}{{"2025-10-31", false}, {"2025-11-01", true}, {"", true}} {
		c := lateCase(t, "2025-09-05")
		c.ComplaintFiledDate = mustDay(t, tt.filed)
		cas := c.Cascade(DefaultPeriods(), asOf)
		for name, out := range map[string]string{
			"checklist":   AnnexureChecklist(testOffice(), c, cas, asOf),
			"particulars": ComplaintParticulars(testOffice(), c, cas, asOf),
		} {
			if has(out, "synopsis of the complaint") != tt.want || has(out, "2025 INSC 1158") != tt.want {
				t.Errorf("%s of a complaint filed %q: synopsis asked for = %v, want %v", name, tt.filed, !tt.want, tt.want)
			}
			for _, line := range strings.Split(out, "\n") {
				if !fitsPage(line) {
					t.Errorf("%s: line too long: %q", name, line)
				}
			}
		}
	}
}

func TestComplaintParticularsCarryTheAccusedsContacts(t *testing.T) {
	asOf := mustDay(t, "2026-12-22")
	c := lateCase(t, "2025-09-05")
	c.DrawerEmail, c.DrawerPhone = "accounts@veda.example.invalid", "00000 00000"
	c.NoticeMode = "Registered post with A/D"
	out := ComplaintParticulars(testOffice(), c, c.Cascade(DefaultPeriods(), asOf), asOf)
	for _, want := range []string{"accounts@veda.example.invalid", "00000 00000", "affidavit that they belong to the accused",
		"VII. Filed through", "CHECK THE MODE"} {
		if !has(out, want) {
			t.Errorf("the particulars do not contain %q", want)
		}
	}
	// The recorded mode was right for a notice posted before the change.
	c.NoticeSentDate = mustDay(t, "2025-08-31")
	if has(ComplaintParticulars(testOffice(), c, c.Cascade(DefaultPeriods(), asOf), asOf), "CHECK THE MODE") {
		t.Error("registered post is questioned for a notice of 31 August 2025")
	}
}

func TestACaseSavedBeforeTheContactFieldsStillOpens(t *testing.T) {
	var c Case
	if err := json.Unmarshal([]byte(`{"id":"1","ref":"A","drawerName":"V","chequeNo":"1","amount":100,
		"noticeMode":"registered post with A/D","memoDate":"2024-01-02","noticeSentDate":"2024-01-10"}`), &c); err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil || c.DrawerEmail != "" || c.NoticeMode != "registered post with A/D" {
		t.Fatalf("old case opened as %+v, %v", c, err)
	}
}

// Section 27 of the General Clauses Act names a different service by date.
func TestThePresumptionOfServiceFollowsTheDateOfPosting(t *testing.T) {
	for _, tt := range []struct{ sent, heading, presumption, receipt string }{
		{"2025-08-31", "BY REGISTERED POST WITH ACKNOWLEDGEMENT DUE", "prepaid and posted by registered post", "for the registered post and the speed post"},
		{"2025-09-01", "BY SPEED POST WITH PROOF OF DELIVERY", "Do not count on a presumption of service", "the Speed Post receipt, with"},
		{"2025-12-19", "BY SPEED POST WITH PROOF OF DELIVERY", "Do not count on a presumption of service", "the Speed Post receipt, with"},
		{"2025-12-20", "BY SPEED POST WITH REGISTRATION", "posted by speed post with registration", "receipt showing the Registration service"},
	} {
		c := lateCase(t, tt.sent)
		asOf := mustDay(t, tt.sent)
		cas := c.Cascade(DefaultPeriods(), asOf)
		if out := DemandNotice(testOffice(), c, cas, asOf); !has(out, tt.heading) {
			t.Errorf("notice of %s is not headed %q", tt.sent, tt.heading)
		}
		out := ComplaintParticulars(testOffice(), c, cas, asOf)
		for _, want := range []string{tt.presumption, tt.receipt} {
			if !has(out, want) {
				t.Errorf("particulars for a notice of %s do not say %q", tt.sent, want)
			}
		}
		for _, line := range strings.Split(out, "\n") {
			if !fitsPage(line) {
				t.Errorf("line too long: %q", line)
			}
		}
	}
	c := lateCase(t, "")
	c.MemoDate = mustDay(t, "2026-12-01")
	asOf := mustDay(t, "2026-12-22")
	cas := c.Cascade(DefaultPeriods(), asOf)
	if step, _ := cas.Step("notice"); !strings.Contains(step.Action, "with the Registration service") {
		t.Errorf("a notice still to be posted: %q", step.Action)
	}
	if !has(DemandNotice(testOffice(), c, cas, asOf), "WITH THE REGISTRATION SERVICE") {
		t.Error("the checklist before posting does not ask for Registration")
	}
}

func TestSpeedPostWithRegistrationIsNotTakenForRegisteredPost(t *testing.T) {
	asOf := mustDay(t, "2026-12-22")
	c := lateCase(t, "2026-01-05")
	for mode, flagged := range map[string]bool{"Speed Post with Registration": false, "Registered post with A/D": true} {
		c.NoticeMode = mode
		cas := c.Cascade(DefaultPeriods(), asOf)
		if got := has(ComplaintParticulars(testOffice(), c, cas, asOf), "CHECK THE MODE"); got != flagged {
			t.Errorf("mode %q questioned = %v, want %v", mode, got, flagged)
		}
		if has(AnnexureChecklist(testOffice(), c, cas, asOf), "additional mode") {
			t.Errorf("mode %q is called an additional mode", mode)
		}
	}
}

func TestACopyOfAPostedNoticeKeepsItsDate(t *testing.T) {
	asOf := mustDay(t, "2026-12-22")
	c := lateCase(t, "2025-08-31")
	out := DemandNotice(testOffice(), c, c.Cascade(DefaultPeriods(), asOf), asOf)
	if !has(out, "Date: 31 August 2025") || has(out, "Date: 22 December 2026") {
		t.Error("a notice posted on 31 August 2025 is printed with another date")
	}
}

func TestANoticeAfterTheThirtyDaysSaysSo(t *testing.T) {
	c := lateCase(t, "")
	c.MemoDate = mustDay(t, "2026-11-21")
	for _, tt := range []struct {
		asOf string
		late bool
	}{{"2026-12-21", false}, {"2026-12-22", true}} {
		asOf := mustDay(t, tt.asOf)
		out := DemandNotice(testOffice(), c, c.Cascade(DefaultPeriods(), asOf), asOf)
		if has(out, "DO NOT RELY ON THIS NOTICE") != tt.late {
			t.Errorf("on %s: warned = %v, want %v", tt.asOf, !tt.late, tt.late)
		}
	}
}

func TestTheComplaintStepAsksForTheSynopsis(t *testing.T) {
	for filed, want := range map[string]bool{"2025-10-31": false, "2025-11-01": true, "": true} {
		c := lateCase(t, "2025-09-05")
		c.ComplaintFiledDate = mustDay(t, filed)
		step, _ := c.Cascade(DefaultPeriods(), mustDay(t, "2026-12-22")).Step("complaint")
		if strings.Contains(step.Action, "synopsis") != want {
			t.Errorf("filed %q: %q", filed, step.Action)
		}
	}
}
