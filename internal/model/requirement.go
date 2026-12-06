package model

// Requirement описывает одно требование анализируемой единицы.
type Requirement struct {
	// Name — имя требуемого пакета или идентификатор библиотеки.
	Name string
	// VersionConstraint — исходное ограничение версии; пусто, если источник его не задаёт.
	VersionConstraint string
	// Kind — смысловой вид требования.
	Kind RequirementKind
	// ProviderID — идентификатор единицы-поставщика; пусто, если поставщик ещё не найден.
	ProviderID UnitID
}

// RequirementKind задаёт смысловой вид требования.
type RequirementKind string

const (
	// DeclaredPackage — объявленное требование к пакету.
	DeclaredPackage RequirementKind = "declared-package"
	// RuntimeLibrary — требование к библиотеке во время загрузки или запуска.
	RuntimeLibrary RequirementKind = "runtime-library"
)
