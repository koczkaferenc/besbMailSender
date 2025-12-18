package types

// A szerver globális konfigurációs struktúrája
type Config struct {
	Files struct {
		Rootdir string `yaml:"rootdir"`
	} `yaml:"files"`

	Db struct {
		Server string `yaml:"server"`
		Port   int    `yaml:"port"`
		Db     string `yaml:"db"`
		User   string `yaml:"user"`
		Pass   string `yaml:"pass"`
	} `yaml:"db"`

	Mail struct {
		Server string `yaml:"server"`
	} `yaml:"mail"`
}
