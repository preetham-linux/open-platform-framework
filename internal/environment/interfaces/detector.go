package interfaces

type Detector interface {
	Name() string
	Detect() (any, error)
}
