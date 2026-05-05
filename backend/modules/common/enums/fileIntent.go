package enums

type FileIntentEnum string

const (
	FileIntentCourse         FileIntentEnum = "COURSE"         // Course description
	FileIntentQuestion       FileIntentEnum = "QUESTION"       // Question content
	FileIntentActivity       FileIntentEnum = "ACTIVITY"       // Activity assignment
	FileIntentActivityExpect FileIntentEnum = "ACTIVITYEXPECT" // Activity expected result
	FileIntentActivityResult FileIntentEnum = "ACTIVITYRESULT" // Activity result uploaded by student (allowed student upload)
	FileIntentChapter        FileIntentEnum = "CHAPTER"        // Chapter content
	FileIntentAnnouncement   FileIntentEnum = "ANNOUNCEMENT"   // Announcement content
	FileIntentAnswer         FileIntentEnum = "ANSWER"         // Answer content
	FileIntentQuestionAnswer FileIntentEnum = "QUESTIONANSWER" // Student answer to open question (allowed student upload)
	FileIntentSupport        FileIntentEnum = "SUPPORT"        // Support ticket (allowed student upload)
)

var FileIntentEnumAll = []FileIntentEnum{
	FileIntentCourse,
	FileIntentQuestion,
	FileIntentActivity,
	FileIntentActivityExpect,
	FileIntentActivityResult,
	FileIntentChapter,
	FileIntentAnnouncement,
	FileIntentAnswer,
	FileIntentQuestionAnswer,
	FileIntentSupport,
}

func (w FileIntentEnum) TSName() string {
	switch w {
	case FileIntentCourse:
		return "COURSE"
	case FileIntentQuestion:
		return "QUESTION"
	case FileIntentActivity:
		return "ACTIVITY"
	case FileIntentActivityExpect:
		return "ACTIVITYEXPECT"
	case FileIntentActivityResult:
		return "ACTIVITYRESULT"
	case FileIntentChapter:
		return "CHAPTER"
	case FileIntentAnnouncement:
		return "ANNOUNCEMENT"
	case FileIntentAnswer:
		return "ANSWER"
	case FileIntentQuestionAnswer:
		return "QUESTIONANSWER"
	case FileIntentSupport:
		return "SUPPORT" // Support ticket (allowed student upload)
	default:
		return "???"
	}
}
