package dependencies

type DependencyDto struct {
	Name               string `json:"name"`
	Installed          bool   `json:"installed"`
	Version            string `json:"version"`
	Enables            string `json:"enables"`
	UnavailableWithout string `json:"unavailable_without"`
}

type Detection struct {
	IsInstalled    bool
	Version        string
	IsInconclusive bool
}
