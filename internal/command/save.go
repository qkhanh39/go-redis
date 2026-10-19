package command

import (
	"os"
	"path/filepath"

	"github.com/qkhanh39/redis-clone/internal/protocol"
	"github.com/qkhanh39/redis-clone/internal/rdb"
)

func (d *dispatcher) HandleSave(args []protocol.Value) protocol.Value {
	if len(args) != 1 {
		return wrongNumArgs("SAVE")
	}
	if err := d.saveRDB(); err != nil {
		return protocol.Value{Type: protocol.ErrorType, Bulk: "ERR " + err.Error()}
	}
	return protocol.Value{Type: protocol.SimpleStringType, Bulk: "OK"}
}

func (d *dispatcher) HandleBgsave(args []protocol.Value) protocol.Value {
	if len(args) != 1 {
		return wrongNumArgs("BGSAVE")
	}
	go func() { _ = d.saveRDB() }()
	return protocol.Value{Type: protocol.SimpleStringType, Bulk: "Background saving started"}
}

func (d *dispatcher) saveRDB() error {
	if err := os.MkdirAll(d.cfg.Dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(d.cfg.Dir, d.cfg.DBFilename)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := rdb.Save(file, d.store); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
