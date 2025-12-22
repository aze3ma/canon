package loader

type Metadata struct {
	Version   int    `json:"version"`
	CreatedAt string `json:"created_at"`
	Owner     string `json:"owner"`
}
