package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const text = `JACOB COLVIN
Lead Software Engineer; Developer Platforms
 Location: Cincinnati, Ohio        Email: me@example.com


ABOUT
I build platforms, and
I operate them.

EXPERIENCE
84.51 / The Kroger Company       Location: Remote / Cincinnati, Ohio     Employed: May 2016 – Current

Lead Engineer (Platform), 84.51 / Kroger              Date: March 2025 – Current
• Led a migration of
  the platform.
• Cut costs.

` + "\f" + `Co-op, 84.51 / Kroger              Date: May 2016 – December 2019
• Automated it.

EDUCATION
B.S. Information Technology University of Cincinnati       Date: August 2015 – April 2020
• Summa Cum Laude

PROJECTS
Analytics Panel          GitHub stars: 30          MacroPower/panel
• Featured by:
  https://example.com/a-b
• Technologies: Go
`

const want = `about: I build platforms, and I operate them.
company:
  name: 84.51 / The Kroger Company
  location: Remote / Cincinnati, Ohio
  dates: May 2016 to Current
roles:
  - title: Lead Engineer (Platform)
    start: March 2025
    end: Current
    bullets:
      - Led a migration of the platform.
      - Cut costs.
  - title: Co-op
    start: May 2016
    end: December 2019
    bullets:
      - Automated it.
education:
  degree: B.S. Information Technology
  school: University of Cincinnati
  start: August 2015
  end: April 2020
  bullets:
    - Summa Cum Laude
projects:
  - name: Analytics Panel
    stars: 30
    repo: MacroPower/panel
    bullets:
      - 'Featured by: https://example.com/a-b'
      - 'Technologies: Go'
`

func TestRun(t *testing.T) {
	t.Parallel()

	var out strings.Builder

	require.NoError(t, run(strings.NewReader(text), &out))
	assert.Equal(t, want, out.String())
}

func TestRunErrors(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		before, after string
		err           string
	}{
		"empty text": {before: text, err: "missing section ABOUT"},
		"section at the top": {
			before: "ABOUT",
			after:  "CERTIFICATIONS\n• CKA\n\nABOUT",
			err:    "line 6: unexpected line",
		},
		"text at the top": {before: "ABOUT", after: "Available now.\n\nABOUT", err: "line 6: unexpected line"},
		"no contact details": {
			before: " Location: Cincinnati, Ohio        Email: me@example.com\n",
			after:  "• CKA\n",
			err:    "line 3: unexpected line",
		},
		"renamed section":      {before: "EDUCATION", after: "SCHOOLS", err: "want section"},
		"new section":          {before: "PROJECTS", after: "SKILLS\nGo\n\nPROJECTS", err: "want section"},
		"section out of order": {before: "EXPERIENCE", after: "PROJECTS", err: "want section"},
		//nolint:gocritic // The text has the section.
		"no last section":  {before: text[strings.Index(text, "PROJECTS"):], err: "missing section PROJECTS"},
		"no about text":    {before: "I build platforms, and\nI operate them.\n", err: "missing text in ABOUT"},
		"columns in about": {before: "I operate", after: "I      operate", err: "line 8: unexpected line"},
		"second company": {
			before: "Co-op, 84.51 / Kroger",
			after:  "Co-op, Acme",
			err:    "the CV has one company",
		},
		"second company line": {
			before: "PROJECTS",
			after:  "Acme    Location: X    Employed: Y\n\nPROJECTS",
			err:    "unexpected line",
		},
		"role without a date":    {before: "Date: March 2025 – Current", err: "unexpected line"},
		"role with an odd date":  {before: "March 2025", after: "Mar 2025", err: "Lead Engineer (Platform): start"},
		"role without bullets":   {before: "• Automated it.\n", err: "missing bullets of Co-op"},
		"text without an entry":  {before: "• Summa Cum Laude", after: "Summa Cum Laude", err: "unexpected line"},
		"bullet before an entry": {before: "PROJECTS\n", after: "PROJECTS\n• One\n", err: "unexpected line"},
		"columns in a bullet":    {before: "• Cut costs.", after: "• Cut       costs.", err: "unexpected line"},
		"other school":           {before: "University of Cincinnati", after: "MIT", err: "unexpected line"},
		"project without stars":  {before: "GitHub stars: 30", err: "unexpected line"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			changed := strings.Replace(text, tc.before, tc.after, 1)
			require.NotEqual(t, text, changed)

			var out strings.Builder

			require.ErrorContains(t, run(strings.NewReader(changed), &out), tc.err)
			assert.Empty(t, out.String())
		})
	}
}
