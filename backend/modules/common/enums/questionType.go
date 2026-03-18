package enums

type QuestionTypeEnum string

const (
	QuestionTypeExam     QuestionTypeEnum = "EXAM"
	QuestionTypePractise QuestionTypeEnum = "PRACTISE"
)

var QuestionTypeEnumAll = []QuestionTypeEnum{
	QuestionTypeExam,
	QuestionTypePractise,
}

func (w QuestionTypeEnum) TSName() string {
	switch w {
	case QuestionTypeExam:
		return "EXAM"
	case QuestionTypePractise:
		return "PRACTISE"
	default:
		return "???"
	}
}
