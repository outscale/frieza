package proxy

import (
	"errors"
	"log"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/outscale/frieza/internal/common"
)

type Capture struct {
	mu          sync.Mutex
	profileName string
	snap        *common.Snapshot
}

func NewCapture(name, profileName string, config *common.Config) (*Capture, error) {
	snap, err := common.SnapshotLoad(name, config)
	switch {
	case errors.Is(err, os.ErrNotExist):
		snap = &common.Snapshot{
			Version:  common.SnapshotVersion(),
			Name:     name,
			Date:     time.Now().UTC().String(),
			Captured: true,
			Config:   config,
		}
	case err != nil:
		return nil, err
	case !snap.Captured:
		return nil, errors.New("capture name already used by a snapshot")
	}
	return &Capture{profileName: profileName, snap: snap}, nil
}

func (c *Capture) Add(provider string, typ common.ObjectType, id common.Object) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.snap.Data {
		data := &c.snap.Data[i]
		if data.Profile != c.profileName || data.Provider != provider {
			continue
		}
		if data.Objects == nil {
			data.Objects = make(common.Objects)
		}
		if slices.Contains(data.Objects[typ], id) {
			return
		}
		data.Objects[typ] = append(data.Objects[typ], id)
		c.write()
		return
	}
	c.snap.Data = append(c.snap.Data, common.SnapshotData{
		Profile:  c.profileName,
		Provider: provider,
		Objects:  common.Objects{typ: {id}},
	})
	c.write()
}

func (c *Capture) write() {
	if err := c.snap.Write(); err != nil {
		log.Printf("frieza proxy: cannot write capture %s: %v", c.snap.Name, err)
	}
}
