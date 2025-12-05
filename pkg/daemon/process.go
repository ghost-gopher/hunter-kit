package daemon

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

var (
	ErrorRunning = errors.New("already running")
)

const (
	PidFilePermissions = 0644
)

type process struct {
	id   int
	path string
}

func (p *process) create() error {
	if _, err := os.Stat(p.path); err == nil {
		if pid := p.exists(); pid != 0 {
			return fmt.Errorf("%w: pid(%d)", ErrorRunning, pid)
		}
		_ = p.remove()
	}

	file, err := os.OpenFile(p.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, PidFilePermissions)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	_, err = file.WriteString(fmt.Sprintf("%d", p.id))
	return err
}

func (p *process) exists() int {
	pid, err := p.read()
	if err != nil {
		return 0
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return 0
	}

	if err := proc.Signal(syscall.Signal(0)); err != nil {
		if errors.Is(err, syscall.EPERM) {
			return pid
		}
		return 0
	}

	return pid
}

func (p *process) remove() error {
	return os.Remove(p.path)
}

func (p *process) read() (int, error) {
	data, err := os.ReadFile(p.path)
	if err != nil {
		return 0, err
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}

	return pid, nil
}
