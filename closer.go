package edgerunner

import (
	"io"
	"sync"
)

type closedOnce struct {
	closer func()
	once   *sync.Once
	closed chan struct{}
}

func newClosedOnce(closer io.Closer) *closedOnce {
	closed := make(chan struct{})
	return &closedOnce{
		closer: func() { defer close(closed); closeResource(closer) },
		once:   new(sync.Once),
		closed: closed,
	}
}
func (this *closedOnce) Close() error {
	this.once.Do(this.closer)
	return nil
}
func closeResource(resource io.Closer) {
	if resource != nil {
		_ = resource.Close()
	}
}
