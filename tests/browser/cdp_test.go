package browser

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"strings"
	"sync"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/network"
	cdppage "github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

// netEntry は、CDP の通信の記録の1件。
type netEntry struct {
	URL      string `json:"url"`
	Status   int64  `json:"status"`   // 応答を受け取っていなければ 0
	Received bool   `json:"received"` // 応答を受け取った
	Blocked  string `json:"blocked"`  // CSP などで止められた理由
}

// recorder は、画面の通信、コンソール、ダイアログを記録する。
type recorder struct {
	mu      sync.Mutex
	order   []network.RequestID
	entries map[network.RequestID]*netEntry
	console []string
	dialogs []string
}

func newRecorder(ctx context.Context) (*recorder, error) {
	r := &recorder{entries: map[network.RequestID]*netEntry{}}
	err := chromedp.Listen(ctx, func(ev any) {
		r.mu.Lock()
		defer r.mu.Unlock()
		switch e := ev.(type) {
		case *network.EventRequestWillBeSent:
			// 転送では、同じ ID で次の要求が始まる。前の応答も1件として残す。
			if e.RedirectResponse != nil {
				if old := r.entries[e.RequestID]; old != nil {
					old.Status, old.Received = e.RedirectResponse.Status, true
					id := network.RequestID(fmt.Sprintf("%s#%d", e.RequestID, len(r.order)))
					for i := range r.order {
						if r.order[i] == e.RequestID {
							r.order[i] = id
						}
					}
					r.entries[id] = old
				}
			}
			r.order = append(r.order, e.RequestID)
			r.entries[e.RequestID] = &netEntry{URL: e.Request.URL}
		case *network.EventResponseReceived:
			if n := r.entries[e.RequestID]; n != nil {
				n.Status, n.Received = e.Response.Status, true
			}
		case *network.EventLoadingFailed:
			if n := r.entries[e.RequestID]; n != nil {
				n.Blocked = string(e.BlockedReason)
			}
		case *runtime.EventConsoleAPICalled:
			var parts []string
			for _, a := range e.Args {
				text := a.Description
				if text == "" {
					text = string(a.Value)
				}
				parts = append(parts, text)
			}
			r.console = append(r.console, string(e.Type)+": "+strings.Join(parts, " "))
		case *runtime.EventExceptionThrown:
			text := e.ExceptionDetails.Text
			if e.ExceptionDetails.Exception != nil {
				text += " " + e.ExceptionDetails.Exception.Description
			}
			r.console = append(r.console, "exception: "+text)
		case *cdppage.EventJavascriptDialogOpening:
			r.dialogs = append(r.dialogs, e.Message)
			go func() {
				_, _ = chromedp.Call(ctx, cdppage.HandleJavaScriptDialog, cdppage.HandleJavaScriptDialogParams{Accept: false})
			}()
		}
	})
	return r, err
}

func (r *recorder) consoleLines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string{}, r.console...)
}

// cdpParams は、画面の t.cdp(action, params) の引数。位置は、画面の左上からの px。
type cdpParams struct {
	Action    string                   `json:"action"`
	X         float64                  `json:"x"`
	Y         float64                  `json:"y"`
	Button    string                   `json:"button"`    // left（既定）、middle、right
	Modifiers int64                    `json:"modifiers"` // 1: Alt、2: Ctrl、4: Meta、8: Shift
	DeltaY    float64                  `json:"deltaY"`
	Key       string                   `json:"key"`  // "s"、"ArrowDown"、"Enter"、"Tab" など
	Code      string                   `json:"code"` // "KeyS" など
	KeyCode   int64                    `json:"keyCode"`
	Text      string                   `json:"text"` // 文字が入るキーだけに指定する
	Path      string                   `json:"path"` // drop するファイル（base/ か outside/ で始まる）
	Points    []struct{ X, Y float64 } `json:"points"`
}

// cdp は、本物の入力と、通信の記録を扱う。
//
//	click    x, y, button, modifiers   押して離す
//	move     x, y                      マウスを動かす
//	wheel    x, y, deltaY              ホイールを回す
//	key      key, code, keyCode, text, modifiers   キーを押して離す
//	pixels   points                    画面の画像の色を、#rrggbb の配列で返す
//	network                            通信の記録を返す
//	console / dialogs                  コンソールの行、開いたダイアログの文を返す
//	targets                            開いている画面の URL を返す（ほかのテストのものは除く）
//	closeOthers                        この画面のほかの、開いた画面を閉じる
//	eval     text                      画面で式を実行し、JSON にできる値を返す
//	drop     x, y, path                ファイルをドラッグして落とす
//	motion   text                      OS の「動きを減らす」設定を、reduce か no-preference にする
func (p *page) cdp(raw json.RawMessage) (any, error) {
	var a cdpParams
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	switch a.Action {
	case "click":
		button, buttons := input.MouseButtonLeft, int64(1)
		switch a.Button {
		case "middle":
			button, buttons = input.MouseButtonMiddle, 4
		case "right":
			button, buttons = input.MouseButtonRight, 2
		}
		return nil, p.mouse(
			input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseMoved, X: a.X, Y: a.Y, Modifiers: a.Modifiers},
			input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMousePressed, X: a.X, Y: a.Y, Modifiers: a.Modifiers, Button: button, Buttons: buttons, ClickCount: 1},
			input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseReleased, X: a.X, Y: a.Y, Modifiers: a.Modifiers, Button: button, ClickCount: 1},
		)
	case "move":
		return nil, p.mouse(input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseMoved, X: a.X, Y: a.Y})
	case "wheel":
		return nil, p.mouse(input.DispatchMouseEventParams{Type: input.DispatchMouseEventTypeMouseWheel, X: a.X, Y: a.Y, DeltaY: a.DeltaY})
	case "key":
		down := input.DispatchKeyEventTypeRawKeyDown
		if a.Text != "" {
			down = input.DispatchKeyEventTypeKeyDown
		}
		key := input.DispatchKeyEventParams{
			Type: down, Key: a.Key, Code: a.Code, Modifiers: a.Modifiers, Text: a.Text,
			WindowsVirtualKeyCode: a.KeyCode, NativeVirtualKeyCode: a.KeyCode,
		}
		if _, err := chromedp.Call(p.ctx, input.DispatchKeyEvent, key); err != nil {
			return nil, err
		}
		key.Type, key.Text = input.DispatchKeyEventTypeKeyUp, ""
		_, err := chromedp.Call(p.ctx, input.DispatchKeyEvent, key)
		return nil, err
	case "pixels":
		shot, err := chromedp.Run(p.ctx, chromedp.CaptureScreenshot())
		if err != nil {
			return nil, err
		}
		img, _, err := image.Decode(bytes.NewReader(shot))
		if err != nil {
			return nil, err
		}
		colors := []string{}
		for _, pt := range a.Points {
			if !image.Pt(int(pt.X), int(pt.Y)).In(img.Bounds()) {
				return nil, fmt.Errorf("画面の外の位置: %v（画面は %v）", pt, img.Bounds())
			}
			r, g, b, _ := img.At(int(pt.X), int(pt.Y)).RGBA()
			colors = append(colors, fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8))
		}
		return colors, nil
	case "screenshot":
		shot, err := chromedp.Run(p.ctx, chromedp.CaptureScreenshot())
		return base64.StdEncoding.EncodeToString(shot), err
	case "eval":
		r, err := chromedp.Call(p.ctx, runtime.Evaluate, runtime.EvaluateParams{Expression: "JSON.stringify(" + a.Text + ") ?? 'null'"})
		if err != nil {
			return nil, err
		}
		if r.ExceptionDetails != nil {
			return nil, fmt.Errorf("式の実行で例外が起きた: %s", r.ExceptionDetails.Text)
		}
		var value string
		if err := json.Unmarshal([]byte(r.Result.Value), &value); err != nil {
			return nil, err
		}
		return json.RawMessage(value), nil
	case "network":
		p.rec.mu.Lock()
		defer p.rec.mu.Unlock()
		list := []netEntry{}
		for _, id := range p.rec.order {
			list = append(list, *p.rec.entries[id])
		}
		return list, nil
	case "console":
		return p.rec.consoleLines(), nil
	case "dialogs":
		p.rec.mu.Lock()
		defer p.rec.mu.Unlock()
		return append([]string{}, p.rec.dialogs...), nil
	case "motion":
		return nil, func() error {
			_, err := chromedp.Call(p.ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
				Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: a.Text}},
			})
			return err
		}()
	case "targets", "closeOthers":
		return p.targets(a.Action == "closeOthers")
	case "drop":
		file, err := p.backend.Files.Path(a.Path)
		if err != nil {
			return nil, err
		}
		data := &input.DragData{Items: []*input.DragDataItem{}, Files: []string{file}, DragOperationsMask: 1}
		for _, typ := range []input.DispatchDragEventType{
			input.DispatchDragEventTypeDragEnter, input.DispatchDragEventTypeDragOver, input.DispatchDragEventTypeDrop,
		} {
			if _, err := chromedp.Call(p.ctx, input.DispatchDragEvent, input.DispatchDragEventParams{Type: typ, X: a.X, Y: a.Y, Data: data}); err != nil {
				return nil, err
			}
		}
		return nil, nil
	}
	return nil, fmt.Errorf("知らない操作: %q", a.Action)
}

// mouse は、マウスの操作を順に行う。
func (p *page) mouse(steps ...input.DispatchMouseEventParams) error {
	for _, s := range steps {
		if _, err := chromedp.Call(p.ctx, input.DispatchMouseEvent, s); err != nil {
			return err
		}
	}
	return nil
}

// targets は、同じブラウザコンテキストの画面の URL を返す。closeOthers なら、この画面のほかを閉じる。
func (p *page) targets(closeOthers bool) ([]string, error) {
	infos, err := chromedp.Targets(p.ctx)
	if err != nil {
		return nil, err
	}
	self := chromedp.FromContext(p.ctx).Target.TargetID
	var mine *target.Info
	for _, i := range infos {
		if i.TargetID == self {
			mine = i
		}
	}
	if mine == nil {
		return nil, fmt.Errorf("この画面が見つからない")
	}
	urls := []string{}
	for _, i := range infos {
		if i.Type != "page" || i.BrowserContextID != mine.BrowserContextID {
			continue
		}
		urls = append(urls, i.URL)
		if closeOthers && i.TargetID != self {
			if _, err := chromedp.CallBrowser(p.ctx, target.CloseTarget, target.CloseTargetParams{TargetID: i.TargetID}); err != nil {
				return nil, err
			}
		}
	}
	return urls, nil
}
