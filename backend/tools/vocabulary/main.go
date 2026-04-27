package main

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"elogika.vsb.cz/backend/models"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type Migration struct {
	ID            uint      `gorm:"primaryKey"`
	MigrationName string    `gorm:"not null"`
	RanAt         time.Time `gorm:"not null"`
}

var tableRegistry = map[string]string{
	`*.ID`:          `Primární klíč entity.`,
	`*.CreatedAt`:   `Čas vytvoření.`,
	`*.UpdatedAt`:   `Čas poslední úpravy.`,
	`*.CreatedByID`: `Autor, který záznam vytvořil.`,
	`*.UpdatedByID`: `Autor poslední úpravy.`,
	`*.DeletedAt`:   `Čas smazání položky`,
	`*.Version`:     `Identifikátor verze proti souběhům`,

	`*.QuestionType`:       `Typ otázky ("EXAM", "PRACTISE")`,
	`*.QuestionFormat`:     `Formát otázky ("ABCD", "OPEN")`,
	`*.IncludeAnswerSpace`: `Rezervovat místo pro textovou odpověď, nebo výpočet?`,
	`*.ManagedBy`:          `Role, která entitu vytvořila`,
	`*.CourseID`:           `ID kurzu`,
	`*.CourseItemID`:       `ID studijní povinnosti`,
	`*.TermID`:             `ID termínu`,
	`*.UserID`:             `ID uživatele`,
	`*.ClassID`:            `ID třídy.`,

	`Question.Active`:          `Je otázka aktivní?`,
	`Question.Title`:           `Název otázky`,
	`Question.Content`:         `Znění otázky`,
	`Question.TimeToRead`:      `Čas na přečtení a pochopení otázky`,
	`Question.TimeToProcess`:   `Čas na vypracování otevřené otázky`,
	`Question.QuestionGroupID`: `Identifikátor kopií napříč kurzy`,
	`Question.AnswerCount`:     `Počet dostupných odpovědí (optimizační hodnota)`,

	`Answer.Content`:     `Znění odpovědi`,
	`Answer.Explanation`: `Vysvětlení odpovědi`,
	`Answer.TimeToSolve`: `Čas na ověření odpovědi`,
	`Answer.Correct`:     `Správnost odpovědi`,

	`QuestionCheck.CreatedAt`:  `Čas kontroly`,
	`QuestionCheck.QuestionID`: `ID kontrolované otázky`,
	`QuestionCheck.UserID`:     `ID uživatele, který otázku zkontroloval`,

	`CourseQuestion.CourseID`:   `ID kurzu, ke kterému otázka patří`,
	`CourseQuestion.QuestionID`: `ID otázky`,
	`CourseQuestion.ChapterID`:  `ID kapitoly do které patří v rámci kurzu`,
	`CourseQuestion.CategoryID`: `ID kategorie do které patří v rámci kurzu`,
	`CourseQuestion.Difficulty`: `Algoritmicky vypočítaná obtížnost otázky`,

	`QuestionAnswer.QuestionID`: `ID otázky`,
	`QuestionAnswer.AnswerID`:   `ID odpovědi`,

	`User.DegreeBefore`:       `Titul před jménem`,
	`User.FirstName`:          `Jméno`,
	`User.FamilyName`:         `Příjmení`,
	`User.DegreeAfter`:        `Titul za jménem`,
	`User.Username`:           `Uživatelské jméno (v případě VŠB jde o login)`,
	`User.Password`:           `Hash hesla`,
	`User.Email`:              `nikátní e-mailová adresa uživatele.`,
	`User.Notification`:       `JSON objekt s nastavením notifikací`,
	`User.Type`:               `Typ uživatele ("NORMAL", "ADMIN")`,
	`User.IdentityProvider`:   `Poskytovatel uživatelských dat a přihlášení`,
	`User.IdentityProviderID`: `Primární index u poskytovatele dat`,

	`Course.Name`:           `Název kurzu`,
	`Course.Content`:        `Obsah kurzu`,
	`Course.Shortname`:      `Zkratka kurzu`,
	`Course.Public`:         `Je kurz veřejný (studenti se mohou přihlásit)`,
	`Course.Year`:           `Rok začátku akademického roku`,
	`Course.Semester`:       `Semestr v rámci akademického roku ("WINDER","SUMMER")`,
	`Course.ChapterID`:      `Kořen stromu kapitol`,
	`Course.PointsMin`:      `Požadované body pro splnění požadavků kurzu`,
	`*.PointsMax`:           `Maximální počet bodů`,
	`Course.ImportOptions`:  `Metadata pro import dat z externích služeb`,
	`Course.AutoBonusOrder`: `Seznam CourseItem položek do kterých se rozdělují bonusové body`,

	`CourseUser.CourseID`:  `ID kurzu, kterého je uživatel součástí`,
	`CourseUser.UserID`:    `ID uživatele`,
	`CourseUser.Roles`:     `Seznam rolí uživatele v rámci kurzu`,
	`CourseUser.StudyForm`: `Studijní forma ("FULLTIME", "COMBINED"), null pokud nemá roli student`,

	`AuthToken.TokenID`:    `UUID tokenu`,
	`AuthToken.UserID`:     `ID uživatele`,
	`AuthToken.IssuedAt`:   `Čas vystavené`,
	`AuthToken.RevokedAt`:  `Čas odvolání`,
	`AuthToken.RevokedFor`: `Typ odvolání ("USER", "TOKEN")`,
	`AuthToken.ExpiresAt`:  `Čas expirace`,
	`AuthToken.TokenType`:  `Typ tokenu ("ACCESS", "REFRESH", "API")`,
	`AuthToken.Name`:       `Název API tokenu`,

	`File.UserID`:       `ID uživatele, který soubor nahrál`,
	`File.OriginalName`: `Název nahraného souboru`,
	`File.StoredName`:   `Vygenerovaný název souboru na úložišti`,
	`File.MIMEType`:     `Typ souboru`,
	`File.SizeBytes`:    `Velikost souboru`,
	`File.UploadedAt`:   `Čas nahrání`,

	`Step.CategoryID`: `Id kategorie do které krok patří`,
	`Step.Name`:       `Název kroku`,
	`Step.Difficulty`: `Relativní složitost kroku`,

	`Chapter.Name`:     `Název kapitoly`,
	`Chapter.ParentID`: `ID nadřazené kapitoly`,
	`Chapter.Content`:  `Obsah kapitoly`,
	`Chapter.Visible`:  `Viditelné studentům?`,
	`Chapter.Order`:    `Pořadí kapitoly`,

	`Category.ChapterID`: `ID kapitoly`,
	`Category.Name`:      `Název kategorie`,

	`CourseItemGroup.Choice`:    `Je nějaká povinnost výběru`,
	`CourseItemGroup.ChooseMin`: `Minimální počet volitelných požadavků, které musí student splnit`,
	`CourseItemGroup.ChooseMax`: `Maximální počet, který si student může vybrat`,

	`CourseItemActivity.Description`:    `Popis aktivity`,
	`CourseItemActivity.ExpectedResult`: `Ukázka akceptovatelného výsledku`,

	`CourseItemTest.TestType`:        `Typ otázek do testu ("EXAM", "PRACTISE")`,
	`CourseItemTest.TestTemplateID`:  `ID šablony pro generování testů`,
	`CourseItemTest.TimeLimit`:       `Časový limit pro test`,
	`CourseItemTest.ShowTest`:        `Zobrazit test po dokončení ?`,
	`CourseItemTest.ShowCorrectness`: `Zobrazit správné odpovědi ?`,
	`CourseItemTest.AllowOffline`:    `Povolit vypracování bez internetu a pozdější odevzdání`,
	`CourseItemTest.IsPaper`:         `Jedná se o tištěný test ?`,
	`CourseItemTest.IPRanges`:        `Rozmezí povolených IP adres`,
	`CourseItemTest.RRWeb`:           `Nahrávat pokus o vypracování funkcí RRWeb?`,

	`CourseItem.Name`:              `Jméno studijní povinnost`,
	`CourseItem.Type`:              `Typ studijní povinnosti`,
	`CourseItem.AllowNegative`:     `Povolit negativní body ? (false -> body menší než 0 se počítají jako 0)`,
	`CourseItem.StudyForm`:         `Studijní forma pro kterou je studijní povinnost určena`,
	`CourseItem.ParentID`:          `ID skupiny ve které je položka zařazena`,
	`CourseItem.MaxAttempts`:       `Maximální počet povolených pokusů`,
	`CourseItem.IncludeInResults`:  `Započítávat do souhrných výsledků skupiny?`,
	`CourseItem.EvaluateByAttempt`: `Který pokus se má počítat? ("LAST","BEST")`,
	`*.CreatedByRole`:              `Role se kterou uživatel položku vytvořil`,
	`CourseItem.PointsMin`:         `Minimální počet bodů pro splnění studijní povinnosti`,
	`CourseItem.Mandatory`:         `Je položka povinná?`,
	`CourseItem.ActivityDetailID`:  `Nastavení aktivity`,
	`CourseItem.GroupDetailID`:     `Nastavení skupiny`,
	`CourseItem.TestDetailID`:      `Nastavení testu`,

	`TemplateBlockSegment.TemplateBlockID`: `Blok šablony, do které segment patří`,
	`TemplateBlockSegment.ChapterID`:       `ID kapitoly podle které se filtrují otázky`,
	`TemplateBlockSegment.CategoryID`:      `ID kategorie podle které se filtrují otázky`,
	`TemplateBlockSegment.QuestionCount`:   `Počet otázek`,
	`TemplateBlockSegment.FilterBy`:        `Mód filtrování (krok, otázka, vše)`,
	`TemplateBlockSegment.StepsMode`:       `Mód filtrování podle kroků`,

	`TemplateBlock.Title`:                 `Nadpis bloku`,
	`TemplateBlock.ShowName`:              `Zobrazit název bloku v tištěném testu?`,
	`TemplateBlock.DifficultyFrom`:        `Obtížnost otázek (od)`,
	`TemplateBlock.DifficultyTo`:          `Obtížnost otázek (do)`,
	`TemplateBlock.Weight`:                `Váha bloku`,
	`TemplateBlock.QuestionCount`:         `Počet otázek v bloku`,
	`TemplateBlock.AnswerCount`:           `Počet odpovědí pro každou otázku v bloku`,
	`TemplateBlock.AnswerDistribution`:    `Režim distribuce odpovědí`,
	`TemplateBlock.WrongAnswerPercentage`: `Penalizace za špatnou odpověď`,
	`TemplateBlock.AllowEmptyAnswers`:     `Povolit studentům neodpovědět?`,
	`TemplateBlock.MixInsideBlock`:        `Míchat otázky uvnitř bloku?`,
	`TemplateBlock.TemplateID`:            `ID šablony testu`,

	`Template.Title`:         `Název šablony`,
	`Template.Description`:   `Popis šablony`,
	`Template.MixBlocks`:     `Míchat pořadí bloků?`,
	`Template.MixEverything`: `Míchat otázky i mezi bloky?`,

	`Term.Name`:            `Název termínu.`,
	`Term.CourseItemID`:    `ID studijního požadavku`,
	`Term.ActiveFrom`:      `Začátek platnosti termínu.`,
	`Term.ActiveTo`:        `Konec platnosti termínu.`,
	`Term.RequiresSign`:    `Příznak, zda je nutné se na termín přihlásit.`,
	`Term.SignInFrom`:      `Začátek období přihlašování.`,
	`Term.SignInTo`:        `Konec období přihlašování.`,
	`Term.SignOutFrom`:     `Začátek období odhlašování.`,
	`Term.SignOutTo`:       `Konec období odhlašování.`,
	`Term.Classroom`:       `Místnosti, kde test probíhá.`,
	`Term.StudentsMax`:     `Maximální kapacita studentů.`,
	`Term.OfflineTo`:       `Posunutý termínp ro odevzdání offline vypracování.`,
	`Term.PerClass`:        `Příznak, zda je kapacita vázána na každou třídu zvlášť.`,
	`Term.Tries`:           `Povolený počet pokusů pro daný termín.`,
	`UserTerm.DeletedByID`: `ID uživatele, který odhlásil studenta z termínu.`,

	`Test.Name`:                         `Jméno testu`,
	`Test.Group`:                        `Označení skupiny testu (např. varianta A).`,
	`Test.Blocks`:                       `Kopie definice bloků otázek v testu.`,
	`TestQuestion.BlockId`:              `ID bloku otázek.`,
	`TestQuestion.QuestionIPoints`:      `Maximální počet bodů za otázku.`,
	`TestQuestion.Order`:                `Pořadí otázky.`,
	`TestQuestion.TestID`:               `ID testu`,
	`TestQuestion.BlockID`:              `ID bloku`,
	`TestQuestion.QuestionID`:           `ID otázky`,
	`TestQuestionAnswer.TestQuestionID`: `ID testové otázky`,
	`TestQuestionAnswer.AnswerID`:       `Id odpovědi`,
	`TestQuestionAnswer.Order`:          `Pořadí odpovědi`,

	`TestInstance.Form`:             `Forma vypracování testu (např. online/prezenčně).`,
	`TestInstance.StartedAt`:        `Čas zahájení pokusu.`,
	`TestInstance.EndedAt`:          `Skutečný čas odevzdání.`,
	`TestInstance.SessionTokens`:    `Historie relačních tokenů prohlížeče.`,
	`TestInstance.State`:            `Stav testu`,
	`TestInstance.EndsAt`:           `Čas automatického ukončení`,
	`TestInstance.TestID`:           `ID testu`,
	`*.ParticipantID`:               `Id studenta`,
	`TestInstance.LastSessionToken`: `Poslední session token online testu`,

	`TestInstanceQuestion.TextAnswer`:    `Textová odpověď zadaná studentem (pro otevřené otázky).`,
	`TestInstanceQuestion.EarnedIPoints`: `Počet získaných bodů za danou otázku.`,

	`TestInstanceQuestion.TestInstanceID`:         `ID instance testu`,
	`TestInstanceQuestion.TestQuestionID`:         `ID otázky v testu`,
	`TestInstanceQuestion.TextAnswerReviewedByID`: `ID vyučujícího, který zkontroloval otevřenou odpověď`,
	`TestInstanceQuestion.TextAnswerPercentage`:   `Procentuální správnost odpovědi`,
	`TestInstanceQuestionAnswer.Selected`:         `Zda student označil odpověd jakosprávnou`,

	`CourseItemResult.PointsTotal`:        `Dosažený počet bodů včetně obou druhů bonusových.`,
	`CourseItemResult.Points`:             `Počet získaných bodů za aktivitu/test.`,
	`CourseItemResult.BonusPoints`:        `Ručně přidělené bonusové body.`,
	`CourseItemResult.BonusPointsReason`:  `Oduvodnění ručně přidělených bonusových bodů.`,
	`CourseItemResult.Final`:              `Příznak, zda je výsledek považován za konečný.`,
	`CourseItemResult.StudentID`:          `ID studenta.`,
	`CourseItemResult.TestInstanceID`:     `ID testu, kterému body patří`,
	`CourseItemResult.ActivityInstanceID`: `ID aktivity, které body patří.`,
	`CourseItemResult.AutoBonusPoints`:    `Automaticky přidělené bonusové body.`,
	`CourseItemResult.Selected`:           `Příznak, zda je výsledek vybrán jako nejlepší/poslední.`,
	`CourseItemResult.TargetTime`:         `Čas uznání výsledku.`,

	`Class.Name`:          `Název třídy.`,
	`Class.StudyForm`:     `Studijní forma třídy`,
	`Class.StudentLimit`:  `Limit studentů ve třídě.`,
	`Class.ImportOptions`: `Metadata pro import třídy a studentů.`,
	`Class.Room`:          `Učebna přiřazená třídě.`,
	`Class.Type`:          `Typ výuky (např. C - cvičení, P - přednáška).`,
	`Class.Day`:           `Den v týdnu, kdy výuka probíhá.`,
	`Class.WeekParity`:    `Parita týdne (sudý, lichý, každý).`,
	`Class.TimeFrom`:      `Čas začátku výuky.`,
	`Class.TimeTo`:        `Čas konce výuky.`,

	`ActivityInstance.Content`: `Vypracování aktivity`,

	`TestInstanceEvent.TestInstanceID`: `ID instance testu`,
	`TestInstanceEvent.OccuredAt`:      `Čas odehrání eventu`,
	`TestInstanceEvent.ReceivedAt`:     `Čas přijetí na serveru`,
	`TestInstanceEvent.EventSource`:    `Zdroj eventu`,
	`TestInstanceEvent.EventType`:      `Typ eventu`,
	`TestInstanceEvent.EventData`:      `Dodatečná data eventu v JSON formátu`,
	`TestInstanceEvent.PageID`:         `Session token prohlížeče`,

	`EmailRecipient.MessageID`:       `ID emailové zprávy`,
	`EmailRecipient.RecipientID`:     `ID příjemce`,
	`EmailRecipient.EmailAddress`:    `Emailová adresa příjmence`,
	`EmailRecipient.Status`:          `Stav odeslíná`,
	`EmailRecipient.LastSendAttempt`: `čas posledního pokusu o odeslání`,
	`EmailRecipient.RetryCount`:      `Počet pokusů o odeslání`,
	`EmailRecipient.EventLog`:        `Historie chyb`,

	`EmailMessage.SenderID`:     `ID odesílatele`,
	`EmailMessage.ReplyTo`:      `Email pro odpověď`,
	`EmailMessage.Subject`:      `Předmět`,
	`EmailMessage.Body`:         `Obsah`,
	`EmailMessage.ScheduledFor`: `Čas plánovaného odeslání`,

	`RecognizerFile.FileID`:         `ID souboru`,
	`RecognizerFile.TestInstanceID`: `ID instance testu`,
	`RecognizerFile.UniqueIdent`:    `Unikátní identifikátor použitého QR kódu`,

	`LogAccess.UUID`:        `UUID požadavku`,
	`LogAccess.URL`:         `Navštívená url`,
	`LogAccess.Method`:      `Metoda požadavku`,
	`LogAccess.Time`:        `Čas požadavku`,
	`LogAccess.IPAddress`:   `IP adresa klienta`,
	`LogAccess.TokenID`:     `Využitý token`,
	`LogAccess.RequestBody`: `Tělo požadavku`,
	`LogAccess.HTTPStatus`:  `Status odpovědi`,
	`LogAccess.Response`:    `Odpověď`,
	`LogAccess.Duration`:    `Délka zpracování požadavku`,
	`LogAccess.SourceURL`:   `Url zavolání požadavku`,

	`LogError.RequestUUID`: `UUID požadavku`,
	`LogError.Time`:        `Čas chyby`,
	`LogError.RequestBody`: `Tělo požadavku`,
	`LogError.Trace`:       `Tracelog chyby`,

	`SupportTicket.DeletedByID`: `Smazáno uživatelem`,
	`SupportTicket.Name`:        `Nadpis problému`,
	`SupportTicket.Content`:     `Popis problému`,
	`SupportTicket.URL`:         `URL adresa chyby`,
	`SupportTicket.Solved`:      `Vyřešeno`,

	`SupportTicketComment.SupportTicketID`: `ID hlášení chyby`,
	`SupportTicketComment.Content`:         `Obsah komentáře`,

	`Announcement.Title`:   `Nadpis upozornění`,
	`Announcement.Content`: `Obsah upozornění`,
	`Announcement.Color`:   `Barva upozornění`,
	`Announcement.Active`:  `Aktivní?`,

	`AutoBonusAssignment.Points`:       `Počet bodů k rozdělení`,
	`AutoBonusAssignment.StudentID`:    `ID studenta`,
	`AutoBonusAssignment.AssignedAt`:   `Čas poslední úpravy`,
	`AutoBonusAssignment.AssignedByID`: `Autor poslední úpravy`,

	`Migration.MigrationName`: `Identifikátor migrace`,
	`Migration.RanAt`:         `Čas spuštění`,

	`TestInstanceRRWEB.TestInstanceID`: `ID instance testu`,
	`TestInstanceRRWEB.Data`:           `Komprimovaná data událostí`,
	`TestInstanceRRWEB.PageToken`:      `Session token prohlížeče`,

	`Notification.Type`:   `Typ notifikace`,
	`Notification.Data`:   `Data notifikace v JSON formátu`,
	`Notification.ReadAt`: `Čas přečtení`,
	`Notification.State`:  `Stav distribuce notifikace`,

	//

	//

	//

	//

	//

	//

	//

	//

	//

	//

	//

	`ApiKey.Type`: `Typ tokenu (například INBUS).`,
	`ApiKey.Key`:  `Samotný přístupový řetězec (token).`,
}

func latexEscape(s string) string {
	return strings.ReplaceAll(s, "_", "\\_")
}

func printHeader() {
	fmt.Println("\\documentclass[12pt,a4paper]{article}")
	fmt.Println("\\usepackage[utf8]{inputenc}")
	fmt.Println("\\usepackage[czech]{babel}")
	fmt.Println("\\usepackage[margin=2cm]{geometry}") // Mírně zmenšený okraj pro více místa
	fmt.Println("\\usepackage{array}")
	fmt.Println("\\usepackage{tabularx}") // Potřebné pro tabularx
	fmt.Println("\\usepackage{caption}")
	fmt.Println("\\newcolumntype{L}{>{\\raggedright\\arraybackslash}X}")
	fmt.Println("\\begin{document}")
	fmt.Println("\\section*{Příloha: Datový slovník systému eLogika 2.0}")
	fmt.Println("% --- START GENERATED CONTENT ---")
}

func printFooter() {
	fmt.Println("% --- END GENERATED CONTENT ---")
	fmt.Println("\\end{document}")
}

func generateLatexTable(db *gorm.DB, model interface{}) {
	stmt := &gorm.Statement{DB: db}
	stmt.Parse(model)

	typeName := reflect.TypeOf(model).Elem().Name()
	tableName := stmt.Schema.Table

	fmt.Printf("%% --- Tabulka pro relaci %s ---\n", typeName)
	fmt.Printf("\\begin{table}[ht]\n")
	fmt.Printf("\\centering\n")
	fmt.Printf("\\caption{Relace %s (Tabulka: %s)}\n", latexEscape(typeName), latexEscape(tableName))

	// Použití tabularx: šířka textu (\textwidth)
	// Sloupce l (zarovnání vlevo dle obsahu), poslední sloupec X (automatické zalomení a výplň)
	fmt.Printf("\\begin{tabularx}{\\textwidth}{|l|l|l|l|l|L|}\n")
	fmt.Printf("\\hline\n")
	fmt.Printf("\\textbf{Atribut} & \\textbf{Dat. typ} & \\textbf{Délka} & \\textbf{Klíč} & \\textbf{NULL} & \\textbf{Popis} \\\\ \\hline\n")

	for _, field := range stmt.Schema.Fields {
		lookupKey := fmt.Sprintf("%s.%s", typeName, field.Name)
		description := tableRegistry[lookupKey]

		// 2. Hromadný popis: "*.Id" (pokud specifický neexistuje)
		if description == "" {
			genericKey := fmt.Sprintf("*.%s", field.Name)
			description = tableRegistry[genericKey]
		}

		// 4. Pokud stále nic, dáme pomlčku
		if description == "" {
			description = ""
		}

		keyType := "-"
		if field.PrimaryKey {
			keyType = "Primární"
		} else {
			for _, rel := range stmt.Schema.Relationships.Relations {
				for _, ref := range rel.References {
					if ref.ForeignKey.DBName == field.DBName {
						keyType = "Cizí"
						break
					}
				}
			}
		}

		nullable := "Ano"
		if field.DBName == "id" || field.NotNull {
			nullable = "Ne"
		}

		size := "-"
		if field.Size > 0 && field.Size < 4000 {
			size = fmt.Sprintf("%d", field.Size)
		} else if string(field.DataType) == "string" {
			size = "max"
		}

		if field.DBName == "" {
			continue
		}

		fmt.Printf("%s & %s & %s & %s & %s & %s \\\\ \\hline\n",
			latexEscape(field.DBName),
			latexEscape(string(field.DataType)),
			size,
			keyType,
			nullable,
			latexEscape(description),
		)
	}

	fmt.Printf("\\end{tabularx}\n") // Ukončení tabularx
	fmt.Printf("\\end{table}\n\n")
}
func main() {
	db, _ := gorm.Open(sqlserver.New(sqlserver.Config{}), &gorm.Config{DryRun: true})

	myModels := []interface{}{
		&models.ActivityInstance{},
		&models.Announcement{},
		&models.Answer{},
		&models.AutoBonusAssignment{},
		&models.Category{},
		&models.Chapter{},
		&models.Class{},
		&models.ClassStudent{},
		&models.ClassTutor{},
		&models.Course{},
		&models.CourseItem{},
		&models.CourseItemActivity{},
		&models.CourseItemGroup{},
		&models.CourseItemResult{},
		&models.CourseItemTest{},
		&models.CourseQuestion{},
		&models.CourseUser{},
		&models.EmailMessage{},
		&models.EmailRecipient{},
		&models.File{},
		&models.LogAccess{},
		&models.LogError{},
		&models.Notification{},
		&models.PushToken{},
		&models.Question{},
		&models.QuestionAnswer{},
		&models.QuestionCheck{},
		&models.QuestionGroup{},
		&models.RecognizerFile{},
		&models.Step{},
		&models.SupportTicket{},
		&models.SupportTicketComment{},
		&models.Template{},
		&models.TemplateBlock{},
		&models.TemplateBlockSegment{},
		&models.Term{},
		&models.Test{},
		&models.TestInstance{},
		&models.TestInstanceEvent{},
		&models.TestInstanceQuestion{},
		&models.TestInstanceQuestionAnswer{},
		&models.TestInstanceRRWEB{},
		&models.TestQuestion{},
		&models.TestQuestionAnswer{},
		&models.AuthToken{},
		&models.User{},
		&models.UserTerm{},
		&Migration{},
	}

	printHeader()
	for _, m := range myModels {
		generateLatexTable(db, m)
	}
	printFooter()
}
