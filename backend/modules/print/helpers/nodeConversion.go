package helpers

import (
	"fmt"
	"strconv"
	"strings"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/utils"
)

type NodeConvertor struct {
	WorkDir  string
	AssetDir string
}

func (qp NodeConvertor) concatContent(content []*models.TipTapContent) (string, error) {
	result := ""
	for _, c := range content {
		if res, err := qp.ConvertNodeToLaTeX(c); err != nil {
			return "", err
		} else {
			result += res
		}
	}
	return result, nil
}

func (tp NodeConvertor) ConvertNodeToLaTeX(node *models.TipTapContent) (string, error) {
	switch node.Type {
	case "heading":
		level := int(node.Attrs["level"].(float64))
		prefix := "\\LARGE"
		if level == 2 {
			prefix = "\\Large"
		}
		if level == 3 {
			prefix = "\\large"
		}
		inner, err := tp.concatContent(node.Content)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("{%s %s}\n\n", prefix, inner), nil

	case "paragraph":
		if res, err := tp.concatContent(node.Content); err != nil {
			return "", err
		} else {
			if res == "" {
				return "\\vspace{\\baselineskip}", nil
			} else {
				return res + "\n\n", nil
			}
		}

	case "hardBreak":
		return "\\vspace{\\baselineskip}", nil

	case "text":
		text := node.Text
		marks := node.Marks
		for _, m := range marks {
			mark := m.Type
			switch mark {
			case "bold":
				text = "\\textbf{" + text + "}"
			case "italic":
				text = "\\textit{" + text + "}"
			case "underline":
				text = "\\underline{" + text + "}"
			case "strike":
				text = "\\sout{" + text + "}"
			case "highlight":
				text = "\\hl{\\mbox{" + text + "}}"
			case "link":
				attrs := m.Attrs
				href := attrs["href"].(string)
				text = "\\href{" + href + "}{\\mbox{" + text + "}}"
			case "subscript":
				text = "\\textsubscript{" + text + "}"
			case "superscript":
				text = "\\textsuperscript{" + text + "}"
			}
		}
		return text, nil

	case "inlineMath":
		latex := node.Attrs["latex"].(string)
		return "$" + latex + "$", nil

	case "blockMath":
		latex := node.Attrs["latex"].(string)
		return `\begin{equation*}` + latex + `\end{equation*}` + "\n\n\n", nil

	case "bulletList":
		items := ""
		for _, c := range node.Content {
			if res, err := tp.ConvertNodeToLaTeX(c); err != nil {
				return "", err
			} else {
				items += "\\item " + res
			}
		}
		return "\\begin{itemize}[nosep,align=left,leftmargin=*]\n" + items + "\\end{itemize}\n", nil

	case "orderedList":
		items := ""
		for _, c := range node.Content {
			if res, err := tp.ConvertNodeToLaTeX(c); err != nil {
				return "", err
			} else {
				items += "\\item " + res
			}
		}
		return "\\begin{enumerate}[nosep,align=left,leftmargin=*]\n" + items + "\\end{enumerate}\n", nil

	case "custom-image":
		src := node.Attrs["src"].(string)
		width := node.Attrs["width"].(float64)
		mode := node.Attrs["mode"].(string)
		if mode == "storage" {
			err := utils.LinkFile(initializers.GlobalAppConfig.UPLOADS_DESTINATION+"/"+src, tp.AssetDir+"/"+src)
			if err != nil {
				return "", err
			}
			src = strings.ReplaceAll(tp.AssetDir+"/"+src, "\\", "/")
		} else {
			src2, err := utils.DownloadFile(src, tp.AssetDir)
			if err != nil {
				return "", err
			} else {
				src = src2
			}
		}

		width = min(width/2, 500)

		return fmt.Sprintf("\\vspace{10pt}  \\includegraphics[width=%fpt, keepaspectratio]{%s}\n\n  \\vspace{10pt}", width, src), nil

	case "table":
		type TableCell struct {
			Rowspan int
			Colspan int
			Content []*models.TipTapContent

			ShouldSkip bool // If should be skipped during rendering (colspan, rowspan)
			ClineSkip  bool // If sshould skip drawing clind (line under table node)
		}

		tableCols := getTableColsCount(node)
		tableRows := len(node.Content)

		matrix := make([][]TableCell, tableRows)
		for i := range matrix {
			matrix[i] = make([]TableCell, tableCols)
		}

		widthMatrix := make([]int, tableCols)

		destRowIndex := 0
		// Transfer relative data to matrix
		for _, rowData := range node.Content {
			destColIndex := 0
			for _, cellData := range rowData.Content {
				for matrix[destRowIndex][destColIndex].ShouldSkip {
					destColIndex += 1
				}

				var colWidths []int
				if rawWidths, ok := cellData.Attrs["colwidth"].([]any); ok {
					for _, w := range rawWidths {
						if val, ok := w.(float64); ok {
							colWidths = append(colWidths, int(val))
						}
					}
				}

				for k, w := range colWidths {
					if w != 0 {
						widthMatrix[destColIndex+k] = w
					}
				}

				colspan := int(cellData.Attrs["colspan"].(float64))
				rowspan := int(cellData.Attrs["rowspan"].(float64))

				// Now we are in first free cell of the row
				matrix[destRowIndex][destColIndex].Colspan = colspan
				matrix[destRowIndex][destColIndex].Rowspan = rowspan
				matrix[destRowIndex][destColIndex].Content = cellData.Content

				for i := 0; i < int(rowspan); i++ {
					for j := 0; j < int(colspan); j++ {
						targetCell := &matrix[destRowIndex+i][destColIndex+j]

						targetCell.Colspan = colspan - j // Multirow needs to know thi value on next rows

						// Every cell except the most top-left must have ShouldSkip = true
						if i+j != 0 {
							targetCell.ShouldSkip = true
						}

						// If we are not in last row of rowspan, do not draw cline
						if i < rowspan-1 {
							targetCell.ClineSkip = true
						} else {
							targetCell.ClineSkip = false
						}
					}
				}

				destColIndex += 1
			}
			destRowIndex += 1
		}

		// Calculate total table width:
		totalWidth := 0

		for _, w := range widthMatrix {
			if w == 0 {
				totalWidth = 0
				break
			} else {
				totalWidth += (w / 2) + 13
			}
		}

		// Define column format:
		colDef := "|"

		for _, w := range widthMatrix {
			if w == 0 {
				colDef += "X|"
			} else {
				ratio := float64(1)
				if totalWidth != 0 {
					ratio = 500 / float64(totalWidth)
				}
				if ratio < 1 {
					totalWidth = int(float64(totalWidth) * ratio)
				}
				colDef += `P{` + strconv.Itoa(int((float64(w)/2)*ratio)) + `pt}|`
			}
		}

		text_rows := make([]string, 0)

		for _, matrix_row := range matrix {
			row_cells_text := make([]string, 0)
			row_cells_clines := ""
			for c_j, matrixCell := range matrix_row {
				if matrixCell.ShouldSkip {
					if matrixCell.Colspan != 1 {
						row_cells_text = append(row_cells_text, `\multicolumn{`+strconv.Itoa(int(matrixCell.Colspan))+`}{|X|}{}`)
					}
				} else {
					res, err := tp.concatContent(matrixCell.Content)
					if err != nil {
						return "", err
					}

					cell_text := res
					if matrixCell.Rowspan != 1 {
						totalWidth := 0
						for g := 0; g < matrixCell.Rowspan; g++ {
							totalWidth += widthMatrix[c_j+g]
						}
						cell_text = `\multirow{` + strconv.Itoa(int(matrixCell.Rowspan)) + `}{\linewidth}{` + cell_text + `}`
					}
					if matrixCell.Colspan != 1 {
						cell_text = `\multicolumn{` + strconv.Itoa(int(matrixCell.Colspan)) + `}{|X|}{` + cell_text + `}`
					}
					row_cells_text = append(row_cells_text, cell_text)
				}

				if !matrixCell.ClineSkip {
					row_cells_clines += " \\cline{" + strconv.Itoa(c_j+1) + "-" + strconv.Itoa(c_j+1) + "} "
				}
			}

			text_rows = append(text_rows, strings.Join(row_cells_text, " & ")+"\\\\"+row_cells_clines)

		}

		tableWidth := `\linewidth`
		if totalWidth != 0 {
			tableWidth = strconv.Itoa(totalWidth) + "pt"
		}

		return `
				\begin{tabularx}{` + tableWidth + `}{` + colDef + `}
					\cline{1-` + strconv.Itoa(tableCols) + `}
					` + strings.Join(text_rows, "") + `
				\end{tabularx}` + "\n\n", nil
	case "listItem":
		return tp.concatContent(node.Content)
	case "tableHeader":
		return tp.concatContent(node.Content)
	case "doc":
		return tp.concatContent(node.Content)
	default:
		return tp.concatContent(node.Content)
	}
}

func getTableColsCount(node *models.TipTapContent) int {
	cols := float64(0)

	firstRowData := node.Content[0]
	for _, firstRowCell := range firstRowData.Content {
		cols += firstRowCell.Attrs["colspan"].(float64)
	}

	return int(cols)
}
