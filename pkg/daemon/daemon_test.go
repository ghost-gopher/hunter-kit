package daemon

import (
	"os"
	"os/exec"
	"strconv"
	"testing"
)

var tmp = os.TempDir()

func TestProcessCreateAndRead(t *testing.T) {
	pidPath := tmp + "/test.pid"

	p := &process{
		id:   os.Getpid(),
		path: pidPath,
	}

	// create pid file
	if err := p.create(); err != nil {
		t.Fatalf("failed to create pid file: %v", err)
	}

	// check pid file exists
	if _, err := os.Stat(pidPath); err != nil {
		t.Fatalf("pid file not created: %v", err)
	}

	// read pid back
	readPID, err := p.read()
	if err != nil {
		t.Fatalf("failed to read pid file: %v", err)
	}

	if readPID != os.Getpid() {
		t.Fatalf("expected pid %d, got %d", os.Getpid(), readPID)
	}
}

func TestProcessRemove(t *testing.T) {
	pidPath := tmp + "/rm.pid"

	p := &process{
		id:   os.Getpid(),
		path: pidPath,
	}

	if err := p.create(); err != nil {
		t.Fatalf("failed to create pid file: %v", err)
	}

	if err := p.remove(); err != nil {
		t.Fatalf("failed to remove pid file: %v", err)
	}

	// expect file to be gone
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Fatalf("pid file still exists after remove()")
	}
}

func TestProcessExistsAndLiveProcess(t *testing.T) {
	pidPath := tmp + "/live.pid"

	// Запускаем "живой" процесс: sleep 2
	cmd := exec.Command("sleep", "2")
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start test process: %v", err)
	}

	p := &process{
		id:   cmd.Process.Pid,
		path: pidPath,
	}

	// записываем PID вручную
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)), 0644); err != nil {
		t.Fatalf("failed to write pid file: %v", err)
	}

	pid := p.exists()
	if pid == 0 {
		t.Fatalf("exists() returned 0, but process is alive")
	}

	_ = cmd.Process.Kill()
}

func TestProcessExistsAndDeadProcess(t *testing.T) {
	pidPath := tmp + "/dead.pid"

	// Пишем PID, которого гарантированно нет
	nonExistentPID := 999999
	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(nonExistentPID)), 0644)

	p := &process{
		id:   nonExistentPID,
		path: pidPath,
	}

	if pid := p.exists(); pid != 0 {
		t.Fatalf("expected exists() = 0 for dead process, got %d", pid)
	}
}

func TestProcessCreate_AlreadyRunning(t *testing.T) {
	pidPath := tmp + "/run.pid"

	p := &process{
		id:   os.Getpid(),
		path: pidPath,
	}

	// 1) создаём pid-файл
	if err := p.create(); err != nil {
		t.Fatalf("failed to create pid file: %v", err)
	}

	// 2) второй p.create() должен вернуть ErrorRunning
	p2 := &process{
		id:   os.Getpid(),
		path: pidPath,
	}

	if err := p2.create(); err == nil {
		t.Fatalf("expected ErrorRunning, got nil")
	}
}
