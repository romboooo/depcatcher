package model

// Unit описывает анализируемую единицу и её прямые требования.
type Unit struct {
	// Name — имя единицы, если оно указано в источнике.
	Name string
	// Version — версия единицы, если она указана в источнике.
	Version string
	// SourcePath — путь к файлу, из которого получены сведения об единице.
	SourcePath string
	// Requirements — прямые требования, объявленные или обнаруженные в источнике.
	Requirements []Requirement
}
