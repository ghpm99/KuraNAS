package storagepaths

type ServiceInterface interface {
	CheckPath(candidatePath string, kind string) error
}
