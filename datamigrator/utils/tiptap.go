package utils

import (
	"regexp"
	"strings"

	"elogika.vsb.cz/migrator/models"
)

func ConvertToTiptap(input string) *models.TipTapContent {
	re := regexp.MustCompile(`##(.*?)##|@@(.*?)@@|\r\n|\r|\n`)

	nodes := []*models.TipTapContent{}
	lastIndex := 0

	matches := re.FindAllStringSubmatchIndex(input, -1)
	for _, m := range matches {
		start := m[0]
		end := m[1]
		innerStart := m[2]
		innerEnd := m[3]

		// plain text before the latex block
		if start > lastIndex {
			nodes = append(nodes, &models.TipTapContent{
				Type: "text",
				Text: input[lastIndex:start],
			})
		}

		if string(input[start]) == "#" {
			latex := input[innerStart:innerEnd]
			latex = strings.ReplaceAll(latex, "$in", "\\cap ")     // ∩ Průnik
			latex = strings.ReplaceAll(latex, "$un", "\\cup ")     // ∪ Sjednocení
			latex = strings.ReplaceAll(latex, "<>", "\\equiv")     // ≡ Ekvivalence
			latex = strings.ReplaceAll(latex, "<=", "\\subseteq ") // ⊆ Být podmnožinou
			latex = strings.ReplaceAll(latex, "|=", "\\models ")
			latex = strings.ReplaceAll(latex, "1", "\\exists ") // ∀ Všeobecný
			latex = strings.ReplaceAll(latex, "!", "\\forall ") // ∃ existence
			latex = strings.ReplaceAll(latex, ">", "\\supset ") // ⊃ imlikace // nebo \\implies // TODO
			latex = strings.ReplaceAll(latex, "*", "\\land ")   // ⋀ konjunkce
			latex = strings.ReplaceAll(latex, "+", "\\lor ")    // ⋁ dijunkce
			latex = strings.ReplaceAll(latex, "-", "\\neg ")    // ¬ Negace
			latex = strings.ReplaceAll(latex, "<", "\\subset ") // ⊂ Být vlastní podmnožinou
			latex = strings.ReplaceAll(latex, "^", "^")         // Horní index
			latex = strings.ReplaceAll(latex, "_", "_")         // Dolní index

			// math node
			nodes = append(nodes, &models.TipTapContent{
				Type: "inlineMath",
				Attrs: map[string]interface{}{
					"latex": latex,
				},
			})
		} else if string(input[start]) == "@" {
			// Files are not required for the migration
		} else {
			nodes = append(nodes, &models.TipTapContent{
				Type: "hardBreak",
			})
		}

		lastIndex = end
	}

	// remaining text
	if lastIndex < len(input) {
		nodes = append(nodes, &models.TipTapContent{
			Type: "text",
			Text: input[lastIndex:],
		})
	}

	// wrap in tiptap doc structure
	doc := &models.TipTapContent{
		Type: "doc",
		Content: []*models.TipTapContent{
			{
				Type:    "paragraph",
				Content: nodes,
			},
		},
	}

	return doc
}
