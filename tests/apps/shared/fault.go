package shared

import (
	"bytes"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Rule は、生成ライブラリの配信に加える、テスト側の扱い（D-06）。
// 生成ライブラリ自体には、テスト専用の処理を入れない。
type Rule struct {
	ID          string `json:"id"`
	Match       string `json:"match"`       // URL のパスに含まれる文字
	Action      string `json:"action"`      // hold（解くまで待つ）、notfound、replace、delay
	Body        string `json:"body"`        // replace の内容
	ContentType string `json:"contentType"` // replace の種類
	DelayMS     int    `json:"delayMs"`     // delay の長さ
}

// LibRequest は、生成ライブラリの配信に届いた1つの要求。
type LibRequest struct {
	Path   string `json:"path"`
	Query  string `json:"query"`
	Status int    `json:"status"` // 応答を始める前は 0
	Held   bool   `json:"held"`   // 保留した
}

// Fault は、/__markview/ 以下の応答を、保留する、404 にする、入れ替える、遅らせる。
type Fault struct {
	mu       sync.Mutex
	rules    []Rule
	released map[string]chan struct{}
	requests []*LibRequest
}

// NewFault は、何も加えない状態で作る。
func NewFault() *Fault { return &Fault{released: map[string]chan struct{}{}} }

// Add は、扱いを1つ加える。保留を解いた後に、ほかの扱いのうち、先に加えたものを使う。
func (f *Fault) Add(r Rule) error {
	if r.ID == "" || r.Match == "" || !slices.Contains([]string{"hold", "notfound", "replace", "delay"}, r.Action) {
		return fmt.Errorf("扱いの指定が正しくない: %+v", r)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.released[r.ID]; ok {
		return fmt.Errorf("同じ名前の扱いがある: %s", r.ID)
	}
	f.rules = append(f.rules, r)
	f.released[r.ID] = make(chan struct{})
	return nil
}

// Release は、扱いを1つ取り除き、保留していた応答を送る。
func (f *Fault) Release(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	ch, ok := f.released[id]
	if !ok {
		return fmt.Errorf("扱いがない: %s", id)
	}
	close(ch)
	delete(f.released, id)
	f.rules = slices.DeleteFunc(f.rules, func(r Rule) bool { return r.ID == id })
	return nil
}

// Clear は、すべての扱いと記録を取り除く。
func (f *Fault) Clear() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, ch := range f.released {
		close(ch)
		delete(f.released, id)
	}
	f.rules, f.requests = nil, nil
}

// Requests は、届いた要求を順に返す。
func (f *Fault) Requests() []LibRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := make([]LibRequest, 0, len(f.requests))
	for _, r := range f.requests {
		list = append(list, *r)
	}
	return list
}

// Wrap は、next（Kit の Middleware を通したもの）の外側に置く。
func (f *Fault) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/__markview/") {
			next.ServeHTTP(w, r)
			return
		}
		rec := &LibRequest{Path: r.URL.Path, Query: r.URL.RawQuery}
		f.mu.Lock()
		f.requests = append(f.requests, rec)
		var rule Rule // 保留のほかの扱い。先に加えたもの
		var holds []chan struct{}
		for _, r2 := range f.rules {
			switch {
			case !strings.Contains(r.URL.Path, r2.Match):
			case r2.Action == "hold":
				holds = append(holds, f.released[r2.ID])
				rec.Held = true
			case rule.ID == "":
				rule = r2
			}
		}
		f.mu.Unlock()

		status := func(code int) {
			f.mu.Lock()
			rec.Status = code
			f.mu.Unlock()
		}
		// 保留は、404 や差し替えと同時に指定できる。
		for _, released := range holds {
			select {
			case <-released:
			case <-r.Context().Done():
				return
			}
		}
		switch rule.Action {
		case "delay":
			select {
			case <-time.After(time.Duration(rule.DelayMS) * time.Millisecond):
			case <-r.Context().Done():
				return
			}
		case "notfound":
			status(http.StatusNotFound)
			http.Error(w, "not found", http.StatusNotFound)
			return
		case "replace":
			w.Header().Set("Content-Type", rule.ContentType)
			w.Header().Set("Cache-Control", "no-store")
			status(http.StatusOK)
			_, _ = w.Write([]byte(rule.Body))
			return
		}

		// WebView のキャッシュから読まれないように、no-store に変えて送る。
		buf := &buffered{header: http.Header{}, status: http.StatusOK}
		next.ServeHTTP(buf, r)
		for k, v := range buf.header {
			w.Header()[k] = v
		}
		w.Header().Set("Cache-Control", "no-store")
		status(buf.status)
		w.WriteHeader(buf.status)
		_, _ = w.Write(buf.body.Bytes())
	})
}

// buffered は、ヘッダーを変えてから送れるように、応答をためる。
type buffered struct {
	header http.Header
	status int
	wrote  bool
	body   bytes.Buffer
}

func (b *buffered) Header() http.Header { return b.header }

func (b *buffered) WriteHeader(code int) {
	if !b.wrote {
		b.status, b.wrote = code, true
	}
}

func (b *buffered) Write(p []byte) (int, error) {
	b.wrote = true
	return b.body.Write(p)
}
