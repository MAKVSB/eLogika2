package helpers

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
)

func PrintTermJoined(
	joinedStudents []*models.UserTerm,
	workDir string,
	outputDir string,
) (string, error) {
	latexCode := `
\documentclass{article}
\usepackage[utf8]{inputenc}
\usepackage{xltabular} % Kombinuje longtable a tabularx
\usepackage{array}
\usepackage{geometry} % Jen pro ukázku, aby se toho vešlo víc na stránku
\geometry{margin=2cm}

\DeclareUnicodeCharacter{200B}{{\kern 0pt}}
\setlength{\parindent}{0pt} 
\setlength{\parskip}{1em} 
\begin{document}
{`

	latexCode += "{\\Large \\noindent \\textbf{Výpis přihlášených studentů} \\\\}"
	latexCode += "\\textbf{Předmět: } " + joinedStudents[0].Term.Course.Name + "\\\\"
	latexCode += "\\textbf{Název a typ aktivity: } " + joinedStudents[0].Term.CourseItem.Name
	switch joinedStudents[0].Term.CourseItem.Type {
	case enums.CourseItemTypeActivity:
		latexCode += " [aktivita] \\\\"
	case enums.CourseItemTypeGroup:
		latexCode += " [skupina] \\\\"
	case enums.CourseItemTypeTest:
		latexCode += " [test] \\\\"
	default:
		latexCode += " [neznámé] \\\\"
	}
	latexCode += "\\textbf{Název termínu: } " + joinedStudents[0].Term.Name + "\\\\"
	latexCode += "\\textbf{Čas zahájení: } " + joinedStudents[0].Term.ActiveFrom.Local().Format("02.01.2006 15:04") + "\\\\"
	latexCode += "\\textbf{Čas ukončení: } " + joinedStudents[0].Term.ActiveTo.Local().Format("02.01.2006 15:04") + "\\\\"

	latexCode += `
    \setlength{\tabcolsep}{8pt} 
    \renewcommand{\arraystretch}{1.5} 

    \begin{xltabular}{\textwidth}{ 
            | >{\hsize=0.2\hsize}X 
			| >{\hsize=1.0\hsize}X 
            | >{\hsize=1.3\hsize}X 
            | >{\hsize=1.3\hsize}X 
            | >{\hsize=0.4\hsize}X | }

        \hline
        & \textbf{Login} & \textbf{Příjmení} & \textbf{Jméno} & \textbf{} \\
        \hline
        \endfirsthead

        % --- DEFINICE HLAVIČKY PRO DALŠÍ STRÁNKY (opakování) ---
        \hline
        & \textbf{Login} & \textbf{Příjmení} & \textbf{Jméno} & \textbf{} \\
        \hline
        \endhead

        % --- TĚLO TABULKY (Data) ---
        % Generuji hodně řádků, aby bylo vidět zalomení stránky
	`

	for i, joinedStudent := range joinedStudents {
		latexCode += fmt.Sprintf(
			"%d & %s & %s & %s & \\\\ \\hline \n", // Note the extra backslashes for LaTeX
			i+1,
			joinedStudent.User.Username,
			joinedStudent.User.FamilyName,
			joinedStudent.User.FirstName,
		)
	}

	latexCode += `	
    \end{xltabular}
}

\end{document}
	`

	// Write LaTeX code to file
	texFile := outputDir + "/output.tex"
	var err error
	err = os.WriteFile(texFile, []byte(latexCode), 0644)
	if err != nil {
		return "", err
	}

	// Run pdflatex
	cmd := exec.Command("pdflatex", "-interaction=nonstopmode", "-output-directory="+outputDir+"/", texFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		return "", err
	}
	return filepath.Join(outputDir, "output.pdf"), nil
}
