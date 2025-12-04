package zaplog

type Options struct {
	Dir        string
	Level      string
	FileFormat string
	EnableFile bool
}

type Option func(*Options)

func WithDir(dir string) Option {
	return func(o *Options) {
		o.Dir = dir
	}
}

func WithLevel(level string) Option {
	return func(o *Options) {
		o.Level = level
	}
}

func WithFileFormat(format string) Option {
	return func(o *Options) {
		o.FileFormat = format
	}
}

func WithEnableFile(enable bool) Option {
	return func(o *Options) {
		o.EnableFile = enable
	}
}

// newOptions default
func newOptions() *Options {
	return &Options{
		Level:      "debug",
		FileFormat: "2006-01-02.log",
	}
}
