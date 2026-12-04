package storagerunreport

// RecorderInterface is the capability the worker engine uses to persist the
// outcome of a run.
type RecorderInterface interface {
	Insert(report ReportModel) error
}

// ReaderInterface is the capability the backup and tiering services use to
// read the latest report of their kind.
type ReaderInterface interface {
	GetLastByKind(runKind string) (ReportModel, bool, error)
}

type RepositoryInterface interface {
	RecorderInterface
	ReaderInterface
}
