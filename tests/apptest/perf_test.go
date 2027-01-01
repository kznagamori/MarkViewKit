//go:build perf && windows

package apptest

import (
	"encoding/json"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// perfItem は、checks/perf.js が書く、1つの項目の測定値（ミリ秒）。
type perfItem struct {
	Name   string    `json:"name"`
	Target float64   `json:"target"`
	Values []float64 `json:"values"` // 1回目は記録だけにする
	Median float64   `json:"median"` // 2回目から6回目の中央値
}

// perfTargets は、測る項目と目標（ミリ秒。T-151 の表）。
var perfTargets = []struct {
	name   string
	target float64
}{
	{"HTML への変換", 50},
	{"描画依頼から描画完了まで", 300},
	{"大規模文書の表示", 2000},
	{"Mermaid 図の描画", 1500},
	{"PlantUML 図（Graphviz を使わない）", 100},
	{"PlantUML 図（Graphviz を使う）", 1000},
}

// machine は、測定した PC。
type machine struct {
	CPU      string  `json:"cpu"`
	Threads  int     `json:"threads"`
	MemoryGB float64 `json:"memoryGB"`
}

// T-151: 描画時間の目標を満たす。開発者の Windows 11 で、電源につなぎ、ほかのアプリを閉じて実行する。
// 確認用アプリは、常に手前に表示して、v3 と v2 を1つずつ測る。
func TestT151_RenderingTimeTargets(t *testing.T) {
	pc := readMachine(t)
	for _, app := range []string{"wailsv3", "wailsv2"} {
		t.Run(app, func(t *testing.T) {
			r := runApp(t, appRun{Path: builtApp(t, app), Group: "perf"})
			var items []perfItem
			r.verify(t, []string{"T-151"}, map[string]func(*testing.T, []partResult){
				"T-151": func(t *testing.T, parts []partResult) { items = wantPerf(t, parts) },
			}, nil)
			data, err := json.MarshalIndent(map[string]any{
				"machine": pc, "os": r.OS, "arch": r.Arch, "wails": r.Wails, "webview": r.WebView,
				"upstream": r.Upstream, "commit": r.Commit, "items": items,
			}, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			saveResult(t, append(data, '\n')) // 確認ごとの結果とは別の、測定値だけのファイル
			for _, item := range items {
				t.Logf("%s: 中央値 %.2f ms（目標 %.0f ms、1回目からの値 %v）", item.Name, item.Median, item.Target, item.Values)
			}
		})
	}
}

// wantPerf は、表のすべての項目を、表の順に、6回ずつ測り、中央値が目標を満たすことを確かめる。
func wantPerf(t *testing.T, parts []partResult) []perfItem {
	t.Helper()
	if len(parts) != len(perfTargets) {
		t.Errorf("測った項目の数: 実際の値 %d、期待する値 %d", len(parts), len(perfTargets))
	}
	var items []perfItem
	for i, want := range perfTargets {
		if i >= len(parts) {
			break
		}
		if len(parts[i].Extra) == 0 {
			t.Errorf("%s: 測定値がない", want.name)
			continue
		}
		var item perfItem
		if err := json.Unmarshal(parts[i].Extra, &item); err != nil {
			t.Fatalf("測定値を読めない: %v\n%s", err, parts[i].Extra)
		}
		items = append(items, item)
		if item.Name != want.name || item.Target != want.target || len(item.Values) != 6 {
			t.Errorf("測定の条件が違う\n実際の値: %+v\n期待する値: %s、目標 %.0f ms、6回", item, want.name, want.target)
			continue
		}
		if item.Median > want.target {
			t.Errorf("%s: 中央値 %.2f ms が、目標の %.0f ms を超えた（%v）", item.Name, item.Median, want.target, item.Values)
		}
	}
	return items
}

// memoryStatus と powerStatus は、Windows の MEMORYSTATUSEX と SYSTEM_POWER_STATUS。
type memoryStatus struct {
	length, load                    uint32
	totalPhys, availPhys            uint64
	totalPage, availPage            uint64
	totalVirtual, availVirtual, ext uint64
}

type powerStatus struct {
	acLine, batteryFlag, batteryPercent, systemStatus byte
	batteryLife, batteryFullLife                      uint32
}

// readMachine は、PC の CPU とメモリを読み、測定の条件（NF-08）を満たすことを確かめる。
func readMachine(t *testing.T) machine {
	t.Helper()
	if runtime.GOARCH != "amd64" {
		t.Fatalf("測定の対象は Windows 11（amd64）である: %s", runtime.GOARCH)
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	memory := memoryStatus{length: uint32(unsafe.Sizeof(memoryStatus{}))}
	if ok, _, err := kernel32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&memory))); ok == 0 {
		t.Fatalf("メモリの大きさを読めない: %v", err)
	}
	var power powerStatus
	if ok, _, err := kernel32.NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&power))); ok == 0 {
		t.Fatalf("電源の状態を読めない: %v", err)
	}
	out, err := exec.Command("reg", "query", `HKLM\HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "/v", "ProcessorNameString").Output()
	if err != nil {
		t.Fatalf("CPU の名前を読めない: %v", err)
	}
	_, name, found := strings.Cut(string(out), "REG_SZ")
	if name = strings.TrimSpace(name); !found || name == "" {
		t.Fatalf("CPU の名前を読めない: %s", out)
	}
	pc := machine{CPU: name, Threads: runtime.NumCPU(), MemoryGB: float64(memory.totalPhys>>20) / 1024}
	t.Logf("測定した PC: %+v", pc)
	// 8 GB の PC では、ハードウェアが使う分だけ小さい値になる。
	if pc.Threads < 4 || pc.MemoryGB < 7.5 {
		t.Fatalf("測定の条件（4コア以上、8 GB 以上）を満たさない: %+v", pc)
	}
	if power.acLine == 0 {
		t.Fatal("電源につないでから測る")
	}
	return pc
}
