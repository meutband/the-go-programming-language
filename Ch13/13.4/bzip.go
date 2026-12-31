// Package bzip provides a writer that uses bzip2 compression (bzip.org).
package bzip

import (
	"io"
	"os/exec"
	"strings"
)

type writer struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
}

func getPath() string {
	pathCMD := exec.Command("which", "bzip2")
	var err error
	out, err := pathCMD.Output()
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(out), "\r\n")
}

func NewWriter(out io.Writer) (io.WriteCloser, error) {
	cmd := exec.Command(getPath())
	cmd.Stdout = out
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	err = cmd.Start()
	return &writer{cmd, stdin}, nil
}

func (w *writer) Write(data []byte) (int, error) {
	return w.stdin.Write(data)
}

func (w *writer) Close() error {
	err := w.stdin.Close()
	if err != nil {
		return err
	}
	err = w.cmd.Wait()
	if err != nil {
		return err
	}
	return nil
}
