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
	ID           UnitID
}

// UnitID идентифицирует единицу в графе.
type UnitID string

// Graph хранит единицы, связанные их требованиями.
type Graph struct {
	// Units содержит единицы, индексированные по идентификаторам.
	Units map[UnitID]Unit
}
