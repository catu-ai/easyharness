package plan

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Document struct {
	Path          string
	Frontmatter   Frontmatter
	Title         string
	Sections      map[string]*section
	SectionOrder  []string
	Steps         []DocumentStep
	PathKind      string
	DeferredItems bool
	source        string
	bodyStart     int
}

type DocumentStep struct {
	Title          string
	Done           bool
	UsesDoneMarker bool
	Status         string
	Outcome        string
	Covers         string
	Check          string
}

type DocumentIssue struct {
	Path    string
	Message string
}

func LoadFile(path string) (*Document, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	source := string(content)
	rawFrontmatter, body, err := splitFrontmatter(source)
	if err != nil {
		return nil, err
	}

	var fm Frontmatter
	if err := yaml.Unmarshal([]byte(rawFrontmatter), &fm); err != nil {
		return nil, fmt.Errorf("parse frontmatter: %w", err)
	}

	title, sections, order := parseTopSections(body)
	ctx := &lintContext{
		frontmatter:  fm,
		title:        title,
		sections:     sections,
		sectionOrder: order,
		pathKind:     inferPathKind(path),
	}
	steps := make([]step, 0)
	if normalizeWorkflowProfile(fm.WorkflowProfile) != WorkflowProfileCoordinated {
		var issues []LintIssue
		steps, issues = parseSteps(ctx)
		if len(issues) > 0 {
			return nil, fmt.Errorf("parse steps: %s", issues[0].Message)
		}
	}

	doc := &Document{
		Path:         path,
		Frontmatter:  fm,
		Title:        title,
		Sections:     sections,
		SectionOrder: order,
		PathKind:     ctx.pathKind,
		source:       source,
		bodyStart:    len(source) - len(body),
	}

	for _, parsedStep := range steps {
		doc.Steps = append(doc.Steps, documentStep(parsedStep))
	}

	if deferredSection := doc.Sections["Deferred Items"]; deferredSection != nil {
		doc.DeferredItems = hasRealDeferredItems(strings.Join(deferredSection.lines, "\n"))
	}

	return doc, nil
}

func (d *Document) CurrentStep() *DocumentStep {
	hasDoneMarkers := false
	for i := range d.Steps {
		if d.Steps[i].UsesDoneMarker {
			hasDoneMarkers = true
			break
		}
	}
	if hasDoneMarkers {
		for i := range d.Steps {
			if !d.Steps[i].Done {
				return &d.Steps[i]
			}
		}
		return nil
	}
	for i := range d.Steps {
		if d.Steps[i].Status == "in_progress" {
			return &d.Steps[i]
		}
	}
	for i := range d.Steps {
		if !d.Steps[i].Done {
			return &d.Steps[i]
		}
	}
	return nil
}

func (d *Document) AllAcceptanceChecked() bool {
	section := d.Sections["Acceptance Criteria"]
	if section == nil {
		return false
	}
	items, err := parseCheckboxList(section.lines)
	if err != nil || len(items) == 0 {
		return false
	}
	for _, item := range items {
		if !item.Checked {
			return false
		}
	}
	return true
}

func (d *Document) AllStepsCompleted() bool {
	if len(d.Steps) == 0 {
		return false
	}
	for _, step := range d.Steps {
		if !step.Done {
			return false
		}
	}
	return true
}

func (d *Document) HasPendingArchivePlaceholders() bool {
	section := d.Sections["Closeout"]
	return section != nil && containsArchivePlaceholderToken(strings.Join(section.lines, "\n"))
}

func (d *Document) ArchiveReadinessIssues() []DocumentIssue {
	issues := make([]DocumentIssue, 0)
	if !d.AllAcceptanceChecked() {
		issues = append(issues, DocumentIssue{
			Path:    "section.Acceptance Criteria",
			Message: "all acceptance criteria must be checked before archive",
		})
	}
	if !d.UsesCoordinatedProfile() && !d.AllStepsCompleted() {
		issues = append(issues, DocumentIssue{
			Path:    "section.Work Breakdown",
			Message: "all steps must be completed before archive",
		})
	}

	if d.HasPendingArchivePlaceholders() {
		issues = append(issues, DocumentIssue{
			Path:    "section.Closeout",
			Message: "replace archive-time placeholder tokens before archive",
		})
	}

	closeout := d.SectionText("Closeout")
	for _, label := range closeoutLabels {
		if !strings.Contains(closeout, "- "+label+":") {
			issues = append(issues, DocumentIssue{
				Path:    "section.Closeout",
				Message: fmt.Sprintf("add closeout line for: %s", label),
			})
		}
	}

	if d.DeferredItems && !d.hasConcreteFollowUpIssue() {
		issues = append(issues, DocumentIssue{
			Path:    "section.Closeout.Follow-Up Issues",
			Message: "add a concrete issue URL or #number reference before archive when deferred items remain",
		})
	}

	return issues
}

func (d *Document) SectionText(name string) string {
	section := d.Sections[name]
	if section == nil {
		return ""
	}
	return strings.TrimSpace(strings.Join(section.lines, "\n"))
}

// Body returns the original Markdown after the closing frontmatter delimiter.
func (d *Document) Body() string {
	return d.source[d.bodyStart:]
}

// WithSectionText returns a copy of the plan with just the named section's
// text replaced. Keep the surrounding blank lines and the heading's line ending.
func (d *Document) WithSectionText(name, text string) (string, error) {
	s := d.Sections[name]
	if s == nil {
		return "", fmt.Errorf("missing ## %s section", name)
	}
	start, end := d.bodyStart+s.start, d.bodyStart+s.end
	newline := "\n"
	if strings.HasSuffix(d.source[:start], "\r\n") {
		newline = "\r\n"
	}
	raw := d.source[start:end]
	start = end - len(strings.TrimLeft(raw, "\r\n"))
	end = start + len(strings.Trim(raw, "\r\n"))
	text = strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\n", newline)
	if !strings.HasSuffix(d.source[:start], "\n") {
		text = newline + text
	}
	if start == end && end < len(d.source) {
		text += newline
	}
	return d.source[:start] + text + d.source[end:], nil
}

func (d *Document) hasConcreteFollowUpIssue() bool {
	section := d.Sections["Closeout"]
	if section == nil {
		return false
	}
	values, issues := parseLabeledBullets("section.Closeout", section.lines, closeoutLabels)
	if len(issues) > 0 {
		return false
	}
	return hasConcreteFollowUpIssueReference(values["Follow-Up Issues"])
}
