package domain

// JLPTLevel represents the five JLPT proficiency levels.
type JLPTLevel string

const (
	N5 JLPTLevel = "N5"
	N4 JLPTLevel = "N4"
	N3 JLPTLevel = "N3"
	N2 JLPTLevel = "N2"
	N1 JLPTLevel = "N1"
)

// Section represents the exam content sections.
type Section string

const (
	Grammar    Section = "grammar"
	Vocabulary Section = "vocabulary"
	Reading    Section = "reading"
	Listening  Section = "listening"
)

// ID types with semantic prefixes.
type QuestionID string   // qst_ + ULID
type PassageID string    // psg_ + ULID
type AssetID string      // ast_ + ULID
type SessionID string    // ssn_ + ULID
type ResultID string    // rst_ + ULID
type TemplateID string  // tpl_ + ULID
type CertificateID string // crt_ + ULID

// AllLevels returns all JLPT levels ordered from N5 (easiest) to N1 (hardest).
func AllLevels() []JLPTLevel {
	return []JLPTLevel{N5, N4, N3, N2, N1}
}

// AllSections returns all exam sections.
func AllSections() []Section {
	return []Section{Grammar, Vocabulary, Reading, Listening}
}
