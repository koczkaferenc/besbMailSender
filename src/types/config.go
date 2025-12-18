package types

// A szerver globális konfigurációs struktúrája
type Config struct {
	Log struct {
		Logfile string `yaml:"logfile"`
		Loglevel int `yaml:"loglevel"`
	} `yaml:"log"`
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
		Maxtries int `yaml:"maxtries"`
	} `yaml:"mail"`
}
