package shared

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Report は、自動確認の結果のファイルの内容（D-06）。
type Report struct {
	Group    string            `json:"group"`
	Kind     string            `json:"kind"`
	OS       string            `json:"os"`
	Arch     string            `json:"arch"`
	Wails    string            `json:"wails"`
	WebView  string            `json:"webview"`
	Commit   string            `json:"commit"`
	Upstream string            `json:"upstream"` // 同期元のタグ
	Finished bool              `json:"finished"` // 最後の確認まで行った
	Error    string            `json:"error"`    // 時間切れなど、確認の外の失敗
	Results  []json.RawMessage `json:"results"`  // runner.js が作る、確認ごとの結果
	Extra    json.RawMessage   `json:"extra,omitempty"`
}

func (b *Backend) startReport() {
	about := b.About()
	b.report = &Report{
		Group: b.opts.Group, Kind: b.opts.Kind, OS: osName(), Arch: osArch(), Wails: b.opts.WailsVersion,
		Commit: b.opts.Commit, Upstream: about.UpstreamVersion, Results: []json.RawMessage{},
	}
	timeout := b.opts.GroupTimeout
	if timeout == 0 {
		timeout = 120 * time.Second
	}
	// 画面が止まっても必ず終わるように、組ごとの時間の上限を Go の側で見る。
	time.AfterFunc(timeout, func() {
		b.mu.Lock()
		finished := b.report.Finished
		if !finished {
			b.report.Error = fmt.Sprintf("時間の上限（%s）を過ぎた。次に行う確認の番号: %d", timeout, b.index)
		}
		b.mu.Unlock()
		if !finished {
			b.end(1)
		}
	})
}

// addResult は、1つの確認の結果を加え、次の番号に進める。
func (b *Backend) addResult(raw json.RawMessage) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.report == nil {
		return fmt.Errorf("自動確認ではない")
	}
	b.report.Results = append(b.report.Results, append(json.RawMessage(nil), raw...))
	b.index++
	return nil
}

// finish は、結果を書いて、アプリを終える。
func (b *Backend) finish(raw json.RawMessage) error {
	var p struct {
		OK      bool            `json:"ok"`
		WebView string          `json:"webview"`
		Extra   json.RawMessage `json:"extra"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	b.mu.Lock()
	if b.report == nil || b.report.Finished {
		b.mu.Unlock()
		return fmt.Errorf("自動確認ではないか、もう終わっている")
	}
	b.report.Finished, b.report.WebView, b.report.Extra = true, p.WebView, p.Extra
	b.mu.Unlock()
	code := 0
	if !p.OK {
		code = 1
	}
	b.end(code)
	return nil
}

func (b *Backend) end(code int) {
	b.mu.Lock()
	data, err := json.MarshalIndent(b.report, "", "  ")
	b.mu.Unlock()
	if err == nil {
		err = os.WriteFile(b.opts.SelfTest, append(data, '\n'), 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "結果を書けない:", err)
		code = 1
	}
	if b.opts.Quit != nil {
		go b.opts.Quit(code)
	}
}
