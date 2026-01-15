package config

type Flag struct {
	MirrorFlag bool
	FilterFlag bool
	RotateFlag bool
	CropFlag   bool
}

type CommandArgs struct {
	Positional []string
}
