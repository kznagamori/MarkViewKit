package sync

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	// pipeDelay は、go コマンドが終わった後に、孫が開いたままの出力を待つ上限。
	pipeDelay = 5 * time.Second
	// stopLimit と stopInterval は、止めたプロセスがすべて終わるのを待つ上限と、調べる間隔。
	stopLimit    = 30 * time.Second
	stopInterval = 10 * time.Millisecond
)

// goCommand は、go コマンドを、開発者の設定に影響されない環境で実行する（D-09）。
type goCommand struct {
	dir  string // 実行するフォルダーの絶対パス
	temp string // GOTMPDIR にするフォルダーの絶対パス
}

// run は、goos 向けの設定で go コマンドを実行し、標準出力を返す。goos が空なら、実行中の OS とする。
// ctx が取り消されたら、起動したプロセスをすべて止め、終了を待ってから ctx.Err() を返す。
func (g goCommand) run(ctx context.Context, goos string, args ...string) (stdout []byte, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var out, problem bytes.Buffer
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Env = g.dir, g.environ(cmp.Or(goos, runtime.GOOS))
	cmd.Stdout, cmd.Stderr = &out, &problem
	cmd.WaitDelay = pipeDelay

	title := "go " + strings.Join(args, " ")
	tree, err := startTree(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s を起動できません: %w", title, err)
	}
	defer tree.close()

	var waitErr error // done が閉じてから読む
	done := make(chan struct{})
	go func() {
		waitErr = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
	if err := ctx.Err(); err != nil {
		tree.stop()
		<-done
		return nil, err
	}
	// ErrWaitDelay は、go コマンドは成功し、孫が出力を開いたままであることを示す。
	if waitErr != nil && !errors.Is(waitErr, exec.ErrWaitDelay) {
		text := problem.Bytes()
		if len(bytes.TrimSpace(text)) == 0 {
			text = out.Bytes()
		}
		return nil, fmt.Errorf("%s: %w\n%s", title, waitErr, text)
	}
	return out.Bytes(), nil
}

// environ は、go コマンドの環境変数を返す。同じ名前は、後のものが使われる。
func (g goCommand) environ(goos string) []string {
	goarch := "amd64"
	if goos == "darwin" {
		goarch = "arm64"
	}
	return append(os.Environ(),
		"GOOS="+goos,
		"GOARCH="+goarch,
		"GOWORK=off",
		"CGO_ENABLED=0",
		"GOFLAGS=-mod=readonly", // 空にすると、go env -w で保存した値が使われる
		"GOTMPDIR="+g.temp,
	)
}
