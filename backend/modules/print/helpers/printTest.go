package helpers

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/google/uuid"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"gorm.io/gorm"
)

type PrintPart struct {
	StudentID   uint
	TermID      uint
	JoinTime    time.Time
	CreatedAt   time.Time
	StudentName string
	Variant     string
	Paths       []string
}

func PrintTests(testsData []*models.Test, courseItem *models.CourseItem, printAnswerSheet bool, separateAnswerPage bool, workDir string, tmpFolder string, sortType enums.PrintOrderingEnum) (string, *common.ErrorResponse) {
	var (
		joiner []*PrintPart
		mu     sync.Mutex
		wg     sync.WaitGroup
		sem    = make(chan struct{}, 20) // limit to 10 concurrent generations
	)

	for _, testData := range testsData {
		wg.Add(1)

		// acquire semaphore
		sem <- struct{}{}

		go func(testData *models.Test) {
			testData.CourseItem = courseItem
			defer wg.Done()
			defer func() { <-sem }() // release semaphore

			testOutputDir, err := utils.CreateFolder(
				filepath.Join(tmpFolder, strconv.Itoa(int(testData.ID))),
			)
			if err != nil {
				panic(err)
			}

			assetDir, err := utils.CreateFolder(filepath.Join(tmpFolder, "assets"))
			if err != nil {
				panic(err)
			}

			finalTest_P, finalTest_C, err := GenerateTestContent(testData, workDir, assetDir, testOutputDir)
			if err != nil {
				panic(err)
			}

			var printParts []*PrintPart

			if printAnswerSheet {
				if len(testData.Instances) == 0 {
					answerSheetDir, err := utils.CreateFolder(filepath.Join(testOutputDir, "instances"))
					if err != nil {
						panic(err)
					}
					answerSheetPrinter := AnswerSheetPrinter{
						WorkDir:    workDir,
						OutputDir:  answerSheetDir,
						OutputName: "common" + uuid.NewString() + ".pdf",
					}
					answerSheet_P, answerSheet_C := answerSheetPrinter.GenerateAnswerSheets(testData, nil, separateAnswerPage)

					pageCount := answerSheet_C + finalTest_C
					paths := []string{answerSheet_P, finalTest_P}
					if (pageCount % 2) != 0 {
						paths = append(paths, workDir+"/assets/blank.pdf")
					}

					printParts = append(printParts, &PrintPart{
						CreatedAt:   testData.CreatedAt,
						TermID:      testData.TermID,
						StudentName: "",
						Variant:     testData.Group,
						Paths:       paths,
					})

				} else {
					for _, instance := range testData.Instances {
						answerSheetDir, err := utils.CreateFolder(filepath.Join(testOutputDir, "instances"))
						if err != nil {
							panic(err)
						}
						answerSheetPrinter := AnswerSheetPrinter{
							WorkDir:    workDir,
							OutputDir:  answerSheetDir,
							OutputName: strconv.Itoa(int(instance.ID)) + ".pdf",
						}
						answerSheet_P, answerSheet_C := answerSheetPrinter.GenerateAnswerSheets(testData, &instance, separateAnswerPage)

						pageCount := answerSheet_C + finalTest_C
						paths := []string{answerSheet_P, finalTest_P}
						if (pageCount % 2) != 0 {
							paths = append(paths, workDir+"/assets/blank.pdf")
						}

						printParts = append(printParts, &PrintPart{
							CreatedAt:   testData.CreatedAt,
							StudentID:   instance.Participant.ID,
							TermID:      testData.TermID,
							StudentName: instance.Participant.FamilyName + instance.Participant.FirstName,
							Variant:     testData.Group,
							Paths:       paths,
						})
					}
				}
			} else {
				pageCount := finalTest_C
				paths := []string{finalTest_P}
				if (pageCount % 2) != 0 {
					paths = append(paths, workDir+"/assets/blank.pdf")
				}

				printParts = append(printParts, &PrintPart{
					CreatedAt: testData.CreatedAt,
					Variant:   testData.Group,
					Paths:     paths,
				})
			}

			// append to shared slice safely
			mu.Lock()
			joiner = append(joiner, printParts...)
			mu.Unlock()

		}(testData)
	}
	wg.Wait()

	SortPrintables(initializers.DB, joiner, sortType)

	finalOrder := []string{}

	for _, j := range joiner {
		finalOrder = append(finalOrder, j.Paths...)
	}

	mergeDir, err := utils.CreateFolder(
		filepath.Join(tmpFolder, "merging"),
	)
	if err != nil {
		return "", &common.ErrorResponse{
			Code:    0,
			Message: "Failed to generate files",
			Details: err.Error(),
		}
	}

	return MergeFiles(finalOrder, mergeDir)
}

func SortPrintables(dbRef *gorm.DB, instances []*PrintPart, sortType enums.PrintOrderingEnum) {
	switch sortType {
	case enums.PrintOrderingAlphabet:
		slices.SortFunc(instances, func(a, b *PrintPart) int {
			// 1. RULE: Student name
			// if both have name set
			if a.StudentName != "" && b.StudentName != "" {
				if cmp := strings.Compare(a.StudentName, b.StudentName); cmp != 0 {
					return cmp
				}
			}
			// Only one has name = priority
			if a.StudentName != "" && b.StudentName == "" {
				return -1
			}
			if a.StudentName == "" && b.StudentName != "" {
				return 1
			}

			// 2. RULE: creation time
			return a.CreatedAt.Compare(b.CreatedAt)
		})
	case enums.PrintOrderingJoinedtime:
		for _, instance := range instances {
			joinTime := time.Now()
			err := dbRef.
				Model(&models.UserTerm{}).
				Where("user_id = ?", instance.StudentID).
				Where("term_id = ?", instance.TermID).
				Pluck("created_at = ?", &joinTime)
			if err != nil {
				instance.JoinTime = joinTime
			}
		}
		slices.SortFunc(instances, func(a, b *PrintPart) int {
			return a.JoinTime.Compare(b.JoinTime)
		})
	default:
		panic(fmt.Sprintf("unexpected enums.PrintOrderingEnum: %#v", sortType))
	}
}

func MergeFiles(filesToJoin []string, tmpPath string) (string, *common.ErrorResponse) {
	if len(filesToJoin) == 0 {
		return "", &common.ErrorResponse{
			Code:    500,
			Message: "There is nothing to print",
			Details: "Generated file has 0 pages",
		}
	}

	finalMergeFile := filepath.Join(tmpPath, "merged_final.pdf")

	// 1. Start by copying the first file to our destination
	// This gives us a base to append to.
	err := api.MergeCreateFile([]string{filesToJoin[0]}, finalMergeFile, false, nil)
	if err != nil {
		return "", &common.ErrorResponse{
			Code:    500,
			Message: "Failed to create base PDF",
			Details: "Generated file has 0 pages",
		}
	}

	// 2. Append the rest of the files one by one
	// pdfcpu handles one-at-a-time appends much better than
	// bulk merges with duplicate filenames.
	for i := 1; i < len(filesToJoin); i++ {
		err := api.MergeAppendFile([]string{filesToJoin[i]}, finalMergeFile, false, nil)
		if err != nil {
			return "", &common.ErrorResponse{
				Code:    500,
				Message: "Failed to create base PDF",
				Details: "Generated file has 0 pages",
			}
		}
	}

	return finalMergeFile, nil
}
