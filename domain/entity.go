package domain

type Container struct {
	ID      string
	Name    string
	Image   string
	Status  string
	State   string
	Created int64
}

type Image struct {
	ID       string
	RepoTags []string
	Size     int64
	Created  int64
}

type Volume struct {
	Name       string
	Driver     string
	Mountpoint string
	CreatedAt  string
}
